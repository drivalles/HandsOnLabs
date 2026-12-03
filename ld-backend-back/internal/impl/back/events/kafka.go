package ldevents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"ld-backend/internal/spec"
	"log/slog"
	"net"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	// callsTopic has the call events, keyed by the location of the call.
	callsTopic = "ld-calls"
	// sessionsTopic has the dialer session events, keyed by the location of
	// the session.
	sessionsTopic = "ld-dialer-sessions"
	// eventTypeHeader is the record header with the kind of the event.
	eventTypeHeader = "event-type"

	callCreated          = "call-created"
	callUpdated          = "call-updated"
	callFinished         = "call-finished"
	dialerSessionUpdated = "dialer-session-updated"
)

var _ ldspec.EventsService = (*eventsKafkaImpl)(nil)

// eventsKafkaImpl sends the events to kafka and delivers the events read from
// kafka to the listeners, so the listeners of every node get the events of
// all the nodes. Each node reads all the partitions, without a consumer
// group, from the end of the topics when it starts: the events sent before
// it are not delivered. Within a location the events keep their order in
// kafka, but each is delivered in its own goroutine, as in memory.
type eventsKafkaImpl struct {
	running           atomic.Bool
	client            *kgo.Client
	callsListeners    sync.Map
	sessionsListeners sync.Map
	pollCtx           context.Context
	cancel            context.CancelFunc
	done              chan struct{}
}

// defaultKafkaPort is the port of a broker address without one.
const defaultKafkaPort = "9092"

// NewEventsKafkaProvider creates the events service for the kafka brokers of
// the configuration, the addresses separated by commas, with the port 9092
// when they have none. It does not connect yet: VerifyHealth checks the
// brokers, Start starts reading the events and Stop ends the service, which
// cannot be started again.
func NewEventsKafkaProvider(cfg ldspec.EventsConfig) (ldspec.EventsService, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokerAddrs(cfg)...),
		kgo.ConsumeTopics(callsTopic, sessionsTopic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtEnd()),
		kgo.AllowAutoTopicCreation(),
		kgo.ProducerLinger(5*time.Millisecond),
	)
	if err != nil {
		return nil, fmt.Errorf("could not create the kafka client for %s: %w", cfg.KafkaIpAddr, err)
	}
	pollCtx, pollCancel := context.WithCancel(context.Background())
	s := &eventsKafkaImpl{client: client, pollCtx: pollCtx, cancel: pollCancel, done: make(chan struct{})}
	return s, nil
}

// VerifyHealth pings the brokers, failing when none answers in 10 seconds.
func (s *eventsKafkaImpl) VerifyHealth() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.client.Ping(ctx)
}

// Start reads the events from kafka and delivers them to the listeners. It
// fails when the service is running or was stopped, as Stop closes the kafka
// client.
func (s *eventsKafkaImpl) Start() error {
	if s.pollCtx.Err() != nil {
		return errors.New("the events service was stopped and cannot be started again")
	}
	if !s.running.CompareAndSwap(false, true) {
		return errors.New("the events service is already running")
	}
	slog.Info("starting the events service", "module", "impl/back/events")
	go s.poll(s.pollCtx)
	return nil
}

// Stop stops reading the events, waits for the events being sent and
// disconnects from kafka. It fails when the service is not running.
func (s *eventsKafkaImpl) Stop() error {
	if !s.running.CompareAndSwap(true, false) {
		return errors.New("the events service is not running")
	}

	slog.Info("stopping the events service", "module", "impl/back/events")
	s.cancel()
	<-s.done

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := s.client.Flush(ctx)
	s.client.Close()
	slog.Info("events service stopped", "module", "impl/back/events")
	return err
}

func (s *eventsKafkaImpl) RegisterCallsListener(id string, listener ldspec.CallsEventsListener) {
	s.callsListeners.Store(id, listener)
}

func (s *eventsKafkaImpl) UnregisterCallsListener(id string) {
	s.callsListeners.Delete(id)
}

func (s *eventsKafkaImpl) RegisterSessionsListener(id string, listener ldspec.SessionsEventsListener) {
	s.sessionsListeners.Store(id, listener)
}

func (s *eventsKafkaImpl) UnregisterSessionsListener(id string) {
	s.sessionsListeners.Delete(id)
}

func (s *eventsKafkaImpl) CallCreated(ev *ldspec.DialerCallEvent) {
	s.send(callsTopic, callCreated, ev.LocationId, ev)
}

func (s *eventsKafkaImpl) CallUpdated(ev *ldspec.DialerCallEvent) {
	s.send(callsTopic, callUpdated, ev.LocationId, ev)
}

func (s *eventsKafkaImpl) CallFinished(ev *ldspec.DialerCallEvent) {
	s.send(callsTopic, callFinished, ev.LocationId, ev)
}

func (s *eventsKafkaImpl) DialerSessionUpdated(event *ldspec.DialerSessionEvent) {
	s.send(sessionsTopic, dialerSessionUpdated, event.LocationId, event)
}

// send produces the event without waiting for kafka; a failure is logged, as
// the methods of the service do not return errors.
func (s *eventsKafkaImpl) send(topic string, eventType string, key string, event any) {
	value, err := json.Marshal(event)
	if err != nil {
		slog.Error(fmt.Sprintf("could not encode the %s event: %v", eventType, err), "module", "impl/back/events")
		return
	}
	record := &kgo.Record{
		Topic:   topic,
		Key:     []byte(key),
		Value:   value,
		Headers: []kgo.RecordHeader{{Key: eventTypeHeader, Value: []byte(eventType)}},
	}
	s.client.Produce(context.Background(), record, func(_ *kgo.Record, err error) {
		if err != nil {
			slog.Error(fmt.Sprintf("could not send the %s event to kafka: %v", eventType, err), "module", "impl/back/events")
		}
	})
}

// poll reads the events from kafka and delivers them to the listeners until
// the context is cancelled.
func (s *eventsKafkaImpl) poll(ctx context.Context) {
	defer close(s.done)
	for {
		fetches := s.client.PollFetches(ctx)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			return
		}
		fetches.EachError(func(topic string, partition int32, err error) {
			if !errors.Is(err, context.Canceled) {
				slog.Error(fmt.Sprintf("could not read the events of %s/%d from kafka: %v", topic, partition, err), "module", "impl/back/events")
			}
		})
		fetches.EachRecord(func(record *kgo.Record) {
			go s.deliver(record)
		})
	}
}

// deliver decodes the event of the record and calls the listeners of its
// kind.
func (s *eventsKafkaImpl) deliver(record *kgo.Record) {
	eventType := recordEventType(record)
	defer func() {
		if r := recover(); r != nil {
			slog.Error(fmt.Sprintf("recovered from panic delivering the %s event: %v", eventType, r), "module", "impl/back/events")
			debug.PrintStack()
		}
	}()

	if eventType == dialerSessionUpdated {
		var event ldspec.DialerSessionEvent
		if err := json.Unmarshal(record.Value, &event); err != nil {
			slog.Error(fmt.Sprintf("could not decode the %s event: %v", eventType, err), "module", "impl/back/events")
			return
		}
		s.sessionsListeners.Range(func(_, value any) bool {
			value.(ldspec.SessionsEventsListener).DialerSessionUpdated(&event)
			return true
		})
		return
	}

	var deliver func(listener ldspec.CallsEventsListener, ev *ldspec.DialerCallEvent)
	switch eventType {
	case callCreated:
		deliver = ldspec.CallsEventsListener.CallCreated
	case callUpdated:
		deliver = ldspec.CallsEventsListener.CallUpdated
	case callFinished:
		deliver = ldspec.CallsEventsListener.CallFinished
	default:
		slog.Warn(fmt.Sprintf("skipping the event of unknown type %q from %s", eventType, record.Topic), "module", "impl/back/events")
		return
	}
	var ev ldspec.DialerCallEvent
	if err := json.Unmarshal(record.Value, &ev); err != nil {
		slog.Error(fmt.Sprintf("could not decode the %s event: %v", eventType, err), "module", "impl/back/events")
		return
	}
	s.callsListeners.Range(func(_, value any) bool {
		deliver(value.(ldspec.CallsEventsListener), &ev)
		return true
	})
}

func recordEventType(record *kgo.Record) string {
	for _, header := range record.Headers {
		if header.Key == eventTypeHeader {
			return string(header.Value)
		}
	}
	return ""
}

// brokerAddrs are the addresses of the kafka brokers of the configuration,
// with the default port when they have none.
func brokerAddrs(cfg ldspec.EventsConfig) []string {
	brokers := strings.Split(cfg.KafkaIpAddr, ",")
	for i, broker := range brokers {
		broker = strings.TrimSpace(broker)
		if _, _, err := net.SplitHostPort(broker); err != nil {
			broker = net.JoinHostPort(broker, defaultKafkaPort)
		}
		brokers[i] = broker
	}
	return brokers
}
