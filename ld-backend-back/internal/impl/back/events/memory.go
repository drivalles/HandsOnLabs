package ldevents

import (
	"fmt"
	"ld-backend/internal/spec"
	"log/slog"
	"runtime/debug"
	"sync"
)

// eventsMemoryImpl delivers the events to the listeners of its own node,
// each event in its own goroutine. Start and Stop do nothing, as it holds no
// connection.
type eventsMemoryImpl struct {
	callsListeners    sync.Map
	sessionsListeners sync.Map
}

// NewEventsMemoryProvider creates an events service that keeps the events in
// the node, for a single node and the tests.
func NewEventsMemoryProvider() ldspec.EventsService {
	return &eventsMemoryImpl{
		callsListeners:    sync.Map{},
		sessionsListeners: sync.Map{},
	}
}

func (s *eventsMemoryImpl) VerifyHealth() error {
	return nil
}

func (s *eventsMemoryImpl) Start() error {
	return nil
}

func (s *eventsMemoryImpl) Stop() error {
	return nil
}

func (s *eventsMemoryImpl) RegisterCallsListener(id string, listener ldspec.CallsEventsListener) {
	s.callsListeners.Store(id, listener)
}

func (s *eventsMemoryImpl) UnregisterCallsListener(id string) {
	s.callsListeners.Delete(id)
}

func (s *eventsMemoryImpl) RegisterSessionsListener(id string, listener ldspec.SessionsEventsListener) {
	s.sessionsListeners.Store(id, listener)
}

func (s *eventsMemoryImpl) UnregisterSessionsListener(id string) {
	s.sessionsListeners.Delete(id)
}

func (s *eventsMemoryImpl) CallCreated(ev *ldspec.DialerCallEvent) {
	go s.doCallCreated(ev)
}

func (s *eventsMemoryImpl) CallUpdated(ev *ldspec.DialerCallEvent) {
	go s.doCallUpdated(ev)
}

func (s *eventsMemoryImpl) CallFinished(ev *ldspec.DialerCallEvent) {
	go s.doCallFinished(ev)
}

func (s *eventsMemoryImpl) DialerSessionUpdated(event *ldspec.DialerSessionEvent) {
	go s.doDialerSessionUpdated(event)
}

func (s *eventsMemoryImpl) doCallCreated(ev *ldspec.DialerCallEvent) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error(fmt.Sprintf("recovered from panic in eventsMemoryImpl.doCallCreated: %v", r), "module", "impl/back/events")
			debug.PrintStack()
		}
	}()

	listeners := make([]ldspec.CallsEventsListener, 0)
	s.callsListeners.Range(func(key, value interface{}) bool {
		listener := value.(ldspec.CallsEventsListener)
		listeners = append(listeners, listener)
		return true
	})
	for _, listener := range listeners {
		if listener == nil {
			continue
		}
		listener.CallCreated(ev)
	}
}

func (s *eventsMemoryImpl) doCallUpdated(ev *ldspec.DialerCallEvent) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error(fmt.Sprintf("recovered from panic in eventsMemoryImpl.doCallUpdated: %v", r), "module", "impl/back/events")
			debug.PrintStack()
		}
	}()

	listeners := make([]ldspec.CallsEventsListener, 0)
	s.callsListeners.Range(func(key, value interface{}) bool {
		listener := value.(ldspec.CallsEventsListener)
		listeners = append(listeners, listener)
		return true
	})
	for _, listener := range listeners {
		listener.CallUpdated(ev)
	}
}

func (s *eventsMemoryImpl) doCallFinished(ev *ldspec.DialerCallEvent) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error(fmt.Sprintf("recovered from panic in eventsMemoryImpl.doCallFinished: %v", r), "module", "impl/back/events")
			debug.PrintStack()
		}
	}()

	listeners := make([]ldspec.CallsEventsListener, 0)
	s.callsListeners.Range(func(key, value interface{}) bool {
		listener := value.(ldspec.CallsEventsListener)
		listeners = append(listeners, listener)
		return true
	})
	for _, listener := range listeners {
		listener.CallFinished(ev)
	}
}

func (s *eventsMemoryImpl) doDialerSessionUpdated(event *ldspec.DialerSessionEvent) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error(fmt.Sprintf("recovered from panic in eventsMemoryImpl.doDialerSessionUpdated: %v", r), "module", "impl/back/events")
			debug.PrintStack()
		}
	}()

	listeners := make([]ldspec.SessionsEventsListener, 0)
	s.sessionsListeners.Range(func(key, value interface{}) bool {
		listener := value.(ldspec.SessionsEventsListener)
		listeners = append(listeners, listener)
		return true
	})
	for _, listener := range listeners {
		listener.DialerSessionUpdated(event)
	}
}
