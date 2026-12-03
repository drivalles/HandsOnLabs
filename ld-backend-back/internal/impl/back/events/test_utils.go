package ldevents

import (
	"context"
	ldcfg "ld-backend/internal/impl/core/cfg"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

var cfgServ = ldcfg.NewConfigService()

// TestProvider is an implementation of the events service the tests run
// against.
type TestProvider struct {
	Name string
	// Distributed tells if the events reach the services of the other nodes,
	// as through kafka.
	Distributed bool
	// Timeout is how long an event may take to be delivered.
	Timeout time.Duration
	// Quiet is how long the tests wait to tell an event was not delivered.
	Quiet time.Duration
	// Cfg is the kafka configuration; empty for the memory provider.
	Cfg        ldspec.EventsConfig
	newService func(t *testing.T, p TestProvider) ldspec.EventsService
}

// TestProviders are all the implementations of the events service.
func TestProviders() []TestProvider {
	return []TestProvider{
		{
			Name:    "memory",
			Timeout: time.Second,
			Quiet:   200 * time.Millisecond,
			newService: func(t *testing.T, _ TestProvider) ldspec.EventsService {
				return NewEventsMemoryProvider()
			},
		},
		{
			Name:        "kafka",
			Distributed: true,
			Timeout:     10 * time.Second,
			Quiet:       2 * time.Second,
			Cfg:         cfgServ.EventsTestConfig(ldspec.TestNetworkInternal).ToEventsConfig(),
			newService:  newTestKafkaService,
		},
	}
}

// Check skips the provider when its server is not up.
func (p TestProvider) Check(t *testing.T) {
	t.Helper()
	if p.Cfg.KafkaIpAddr == "" {
		return
	}
	for _, broker := range brokerAddrs(p.Cfg) {
		if conn, err := net.DialTimeout("tcp", broker, time.Second); err == nil {
			_ = conn.Close()
			return
		}
	}
	t.Skipf("%s server is not reachable at %s", p.Name, p.Cfg.KafkaIpAddr)
}

// NewService creates an events service of the provider, as of another node
// each time, started and ready to receive the events; it is stopped when the
// test ends.
func (p TestProvider) NewService(t *testing.T) ldspec.EventsService {
	t.Helper()
	return p.newService(t, p)
}

// NewTestKafkaProvider creates a kafka events service with the
// configuration, not started, for the tests of its errors and lifecycle.
func NewTestKafkaProvider(cfg ldspec.EventsConfig) (ldspec.EventsService, error) {
	return NewEventsKafkaProvider(cfg)
}

// TestLocationId is a location id of the test's own, so its listeners skip
// the events of other tests reaching them through kafka.
func TestLocationId() string {
	return "loc-" + strings.ToLower(ldutils.GenerateRandomString(10))
}

// SendRawKafkaEvent sends a record of the event type with the value to the
// calls topic as another node would, for the tests of the records that
// cannot be read.
func SendRawKafkaEvent(t *testing.T, cfg ldspec.EventsConfig, eventType string, value []byte) {
	t.Helper()
	client, err := kgo.NewClient(kgo.SeedBrokers(brokerAddrs(cfg)...), kgo.AllowAutoTopicCreation())
	require.NoError(t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	record := &kgo.Record{
		Topic:   callsTopic,
		Value:   value,
		Headers: []kgo.RecordHeader{{Key: eventTypeHeader, Value: []byte(eventType)}},
	}
	require.NoError(t, client.ProduceSync(ctx, record).FirstErr())
}

// newTestKafkaService connects a kafka events service and waits until it
// receives the events, as it only reads those sent after it found the end of
// the topics.
func newTestKafkaService(t *testing.T, p TestProvider) ldspec.EventsService {
	t.Helper()
	service, err := NewEventsKafkaProvider(p.Cfg)
	require.NoError(t, err)
	require.NoError(t, service.Start())
	t.Cleanup(func() {
		_ = service.Stop()
	})

	probe := &probeListener{locationId: TestLocationId()}
	service.RegisterSessionsListener(probe.locationId, probe)
	defer service.UnregisterSessionsListener(probe.locationId)
	deadline := time.Now().Add(p.Timeout)
	for !probe.received.Load() {
		require.True(t, time.Now().Before(deadline), "the kafka events service did not receive its probe events")
		service.DialerSessionUpdated(&ldspec.DialerSessionEvent{DialerId: "probe", LocationId: probe.locationId})
		time.Sleep(200 * time.Millisecond)
	}
	return service
}

// probeListener tells when a session event of its location arrives.
type probeListener struct {
	locationId string
	received   atomic.Bool
}

func (l *probeListener) DialerSessionUpdated(event *ldspec.DialerSessionEvent) {
	if event.LocationId == l.locationId {
		l.received.Store(true)
	}
}
