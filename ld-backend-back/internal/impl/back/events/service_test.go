package ldevents_test

import (
	"encoding/json"
	"ld-backend/internal/impl/back/events"
	"ld-backend/internal/spec"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEventsService runs all the cases with each events provider.
func TestEventsService(t *testing.T) {
	for _, p := range ldevents.TestProviders() {
		t.Run(p.Name, func(t *testing.T) {
			p.Check(t)

			t.Run("CallEvents", func(t *testing.T) {
				testCallEvents(t, p)
			})

			t.Run("SessionEvents", func(t *testing.T) {
				testSessionEvents(t, p)
			})

			t.Run("CallsListeners", func(t *testing.T) {
				testCallsListeners(t, p)
			})

			t.Run("SessionsListeners", func(t *testing.T) {
				testSessionsListeners(t, p)
			})

			t.Run("ListenerPanics", func(t *testing.T) {
				testListenerPanics(t, p)
			})

			t.Run("OtherNodes", func(t *testing.T) {
				testOtherNodes(t, p)
			})
		})
	}
}

func testCallEvents(t *testing.T, p ldevents.TestProvider) {
	s := p.NewService(t)
	locationId := ldevents.TestLocationId()
	listener := newCallsListener(locationId)
	s.RegisterCallsListener("listener", listener)

	for _, kind := range []string{"created", "updated", "finished"} {
		t.Run("delivers the call "+kind+" events", func(t *testing.T) {
			ev := callEvent(locationId, "dialer-"+kind)
			sendCallEvent(s, kind, ev)
			listener.expect(t, p, kind, ev)
		})
	}

	t.Run("delivers the company, user and call of the event", func(t *testing.T) {
		ev := callEvent(locationId, "dialer-1")
		s.CallFinished(ev)
		got := listener.expect(t, p, "finished", ev)
		assert.Equal(t, "company-1", got.CompanyId)
		assert.Equal(t, "user-1", got.UserId)
		assert.Equal(t, "User 1", got.UserName)
		require.NotNil(t, got.CallId)
		assert.Equal(t, uint(7), *got.CallId)
	})

	t.Run("delivers an event without a call", func(t *testing.T) {
		ev := callEvent(locationId, "dialer-1")
		ev.CallId = nil
		s.CallUpdated(ev)
		got := listener.expect(t, p, "updated", ev)
		assert.Nil(t, got.CallId)
	})

	t.Run("does not deliver them to the sessions listeners", func(t *testing.T) {
		sessions := newSessionsListener(locationId)
		s.RegisterSessionsListener("sessions", sessions)
		defer s.UnregisterSessionsListener("sessions")

		ev := callEvent(locationId, "dialer-1")
		s.CallCreated(ev)
		listener.expect(t, p, "created", ev)
		sessions.expectNone(t, p)
	})
}

func testSessionEvents(t *testing.T, p ldevents.TestProvider) {
	s := p.NewService(t)
	locationId := ldevents.TestLocationId()
	listener := newSessionsListener(locationId)
	s.RegisterSessionsListener("listener", listener)

	t.Run("delivers the session events", func(t *testing.T) {
		ev := sessionEvent(locationId, "dialer-1")
		s.DialerSessionUpdated(ev)
		got := listener.expect(t, p, ev)
		assert.Equal(t, "dialer-1", got.DialerId)
		assert.Equal(t, "company-1", got.CompanyId)
		assert.Equal(t, "user-1", got.UserId)
		assert.Equal(t, "User 1", got.UserName)
		require.NotNil(t, got.Time)
		assert.WithinDuration(t, *ev.Time, *got.Time, time.Millisecond)
	})

	t.Run("delivers an event without a time", func(t *testing.T) {
		ev := sessionEvent(locationId, "dialer-1")
		ev.Time = nil
		s.DialerSessionUpdated(ev)
		got := listener.expect(t, p, ev)
		assert.Nil(t, got.Time)
	})

	t.Run("does not deliver them to the calls listeners", func(t *testing.T) {
		calls := newCallsListener(locationId)
		s.RegisterCallsListener("calls", calls)
		defer s.UnregisterCallsListener("calls")

		ev := sessionEvent(locationId, "dialer-1")
		s.DialerSessionUpdated(ev)
		listener.expect(t, p, ev)
		calls.expectNone(t, p)
	})
}

func testCallsListeners(t *testing.T, p ldevents.TestProvider) {
	t.Run("delivers the events to all the listeners", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		first := newCallsListener(locationId)
		second := newCallsListener(locationId)
		s.RegisterCallsListener("first", first)
		s.RegisterCallsListener("second", second)

		ev := callEvent(locationId, "dialer-1")
		s.CallCreated(ev)
		first.expect(t, p, "created", ev)
		second.expect(t, p, "created", ev)
	})

	t.Run("an unregistered listener gets no events", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		kept := newCallsListener(locationId)
		removed := newCallsListener(locationId)
		s.RegisterCallsListener("kept", kept)
		s.RegisterCallsListener("removed", removed)
		s.UnregisterCallsListener("removed")

		ev := callEvent(locationId, "dialer-1")
		s.CallCreated(ev)
		kept.expect(t, p, "created", ev)
		removed.expectNone(t, p)
	})

	t.Run("a listener with the same id replaces the other", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		old := newCallsListener(locationId)
		replacement := newCallsListener(locationId)
		s.RegisterCallsListener("listener", old)
		s.RegisterCallsListener("listener", replacement)

		ev := callEvent(locationId, "dialer-1")
		s.CallUpdated(ev)
		replacement.expect(t, p, "updated", ev)
		old.expectNone(t, p)
	})

	t.Run("unregistering an unknown listener is ignored", func(t *testing.T) {
		s := p.NewService(t)
		s.UnregisterCallsListener("unknown")
	})
}

func testSessionsListeners(t *testing.T, p ldevents.TestProvider) {
	t.Run("delivers the events to all the listeners", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		first := newSessionsListener(locationId)
		second := newSessionsListener(locationId)
		s.RegisterSessionsListener("first", first)
		s.RegisterSessionsListener("second", second)

		ev := sessionEvent(locationId, "dialer-1")
		s.DialerSessionUpdated(ev)
		first.expect(t, p, ev)
		second.expect(t, p, ev)
	})

	t.Run("an unregistered listener gets no events", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		kept := newSessionsListener(locationId)
		removed := newSessionsListener(locationId)
		s.RegisterSessionsListener("kept", kept)
		s.RegisterSessionsListener("removed", removed)
		s.UnregisterSessionsListener("removed")

		ev := sessionEvent(locationId, "dialer-1")
		s.DialerSessionUpdated(ev)
		kept.expect(t, p, ev)
		removed.expectNone(t, p)
	})

	t.Run("a listener with the same id replaces the other", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		old := newSessionsListener(locationId)
		replacement := newSessionsListener(locationId)
		s.RegisterSessionsListener("listener", old)
		s.RegisterSessionsListener("listener", replacement)

		ev := sessionEvent(locationId, "dialer-1")
		s.DialerSessionUpdated(ev)
		replacement.expect(t, p, ev)
		old.expectNone(t, p)
	})

	t.Run("unregistering an unknown listener is ignored", func(t *testing.T) {
		s := p.NewService(t)
		s.UnregisterSessionsListener("unknown")
	})
}

func testListenerPanics(t *testing.T, p ldevents.TestProvider) {
	t.Run("a panic of a calls listener does not stop the service", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		listener := newCallsListener(locationId)
		s.RegisterCallsListener("panics", panicListener{})

		s.CallCreated(callEvent(locationId, "dialer-1"))
		time.Sleep(p.Quiet)
		s.UnregisterCallsListener("panics")
		s.RegisterCallsListener("listener", listener)

		ev := callEvent(locationId, "dialer-2")
		s.CallUpdated(ev)
		listener.expect(t, p, "updated", ev)
	})

	t.Run("a panic of a sessions listener does not stop the service", func(t *testing.T) {
		s := p.NewService(t)
		locationId := ldevents.TestLocationId()
		listener := newSessionsListener(locationId)
		s.RegisterSessionsListener("panics", panicListener{})

		s.DialerSessionUpdated(sessionEvent(locationId, "dialer-1"))
		time.Sleep(p.Quiet)
		s.UnregisterSessionsListener("panics")
		s.RegisterSessionsListener("listener", listener)

		ev := sessionEvent(locationId, "dialer-2")
		s.DialerSessionUpdated(ev)
		listener.expect(t, p, ev)
	})
}

// testOtherNodes sends the events from the service of a node and receives
// them in the service of another one.
func testOtherNodes(t *testing.T, p ldevents.TestProvider) {
	if !p.Distributed {
		t.Skip("the events stay in the node")
	}
	sender := p.NewService(t)
	receiver := p.NewService(t)
	locationId := ldevents.TestLocationId()
	calls := newCallsListener(locationId)
	sessions := newSessionsListener(locationId)
	receiver.RegisterCallsListener("calls", calls)
	receiver.RegisterSessionsListener("sessions", sessions)
	local := newCallsListener(locationId)
	sender.RegisterCallsListener("local", local)

	t.Run("delivers the call events to the other nodes and the sender", func(t *testing.T) {
		ev := callEvent(locationId, "dialer-1")
		sender.CallCreated(ev)
		calls.expect(t, p, "created", ev)
		local.expect(t, p, "created", ev)
	})

	t.Run("delivers the session events to the other nodes", func(t *testing.T) {
		ev := sessionEvent(locationId, "dialer-1")
		sender.DialerSessionUpdated(ev)
		sessions.expect(t, p, ev)
	})

	t.Run("skips the records it cannot read", func(t *testing.T) {
		ldevents.SendRawKafkaEvent(t, p.Cfg, "call-created", []byte("not json"))
		ldevents.SendRawKafkaEvent(t, p.Cfg, "unknown-type", []byte("{}"))

		ev := callEvent(locationId, "dialer-2")
		sender.CallUpdated(ev)
		calls.expect(t, p, "updated", ev)
	})
}

func TestKafkaProvider(t *testing.T) {
	t.Run("server not reachable", func(t *testing.T) {
		s, err := ldevents.NewTestKafkaProvider(ldspec.EventsConfig{KafkaIpAddr: unusedAddr(t)})
		require.NoError(t, err, "the service connects when it is used")
		assert.Error(t, s.VerifyHealth())
	})

	t.Run("verifies the health of the server", func(t *testing.T) {
		p := kafkaProvider(t)
		p.Check(t)
		s, err := ldevents.NewTestKafkaProvider(p.Cfg)
		require.NoError(t, err)
		require.NoError(t, s.Start())
		defer func() { _ = s.Stop() }()
		assert.NoError(t, s.VerifyHealth())
	})

	t.Run("stops and flushes the events being sent", func(t *testing.T) {
		p := kafkaProvider(t)
		p.Check(t)
		s, err := ldevents.NewTestKafkaProvider(p.Cfg)
		require.NoError(t, err)
		require.NoError(t, s.Start())
		s.CallCreated(callEvent(ldevents.TestLocationId(), "dialer-1"))
		assert.NoError(t, s.Stop())
	})

	t.Run("start and stop fail out of order", func(t *testing.T) {
		p := kafkaProvider(t)
		p.Check(t)
		s, err := ldevents.NewTestKafkaProvider(p.Cfg)
		require.NoError(t, err)
		assert.Error(t, s.Stop(), "stop before start")
		require.NoError(t, s.Start())
		assert.Error(t, s.Start(), "start while running")
		require.NoError(t, s.Stop())
		assert.Error(t, s.Stop(), "stop while stopped")
		assert.Error(t, s.Start(), "start after stop")
	})
}

func kafkaProvider(t *testing.T) ldevents.TestProvider {
	t.Helper()
	for _, p := range ldevents.TestProviders() {
		if p.Distributed {
			return p
		}
	}
	t.Fatal("no kafka provider")
	return ldevents.TestProvider{}
}

// unusedAddr is a local address with nothing listening on it.
func unusedAddr(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := listener.Addr().String()
	require.NoError(t, listener.Close())
	return addr
}

func callEvent(locationId string, dialerId string) *ldspec.DialerCallEvent {
	callId := uint(7)
	return &ldspec.DialerCallEvent{
		CompanyId:  "company-1",
		LocationId: locationId,
		DialerId:   dialerId,
		UserId:     "user-1",
		UserName:   "User 1",
		CallId:     &callId,
	}
}

func sessionEvent(locationId string, dialerId string) *ldspec.DialerSessionEvent {
	now := time.Now()
	return &ldspec.DialerSessionEvent{
		Time:       &now,
		DialerId:   dialerId,
		UserId:     "user-1",
		UserName:   "User 1",
		LocationId: locationId,
		CompanyId:  "company-1",
	}
}

func sendCallEvent(s ldspec.EventsService, kind string, ev *ldspec.DialerCallEvent) {
	switch kind {
	case "created":
		s.CallCreated(ev)
	case "updated":
		s.CallUpdated(ev)
	case "finished":
		s.CallFinished(ev)
	}
}

// assertSameEvent compares the events by their JSON, as kafka delivers a copy
// of the event sent.
func assertSameEvent(t *testing.T, want any, got any) {
	t.Helper()
	wantJson, err := json.Marshal(want)
	require.NoError(t, err)
	gotJson, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, string(wantJson), string(gotJson))
}

type receivedCall struct {
	kind string
	ev   *ldspec.DialerCallEvent
}

// callsListener receives the call events of its location, skipping those of
// the other tests.
type callsListener struct {
	locationId string
	events     chan receivedCall
}

func newCallsListener(locationId string) *callsListener {
	return &callsListener{locationId: locationId, events: make(chan receivedCall, 100)}
}

func (l *callsListener) receive(kind string, ev *ldspec.DialerCallEvent) {
	if ev.LocationId == l.locationId {
		l.events <- receivedCall{kind: kind, ev: ev}
	}
}

func (l *callsListener) CallCreated(ev *ldspec.DialerCallEvent)  { l.receive("created", ev) }
func (l *callsListener) CallUpdated(ev *ldspec.DialerCallEvent)  { l.receive("updated", ev) }
func (l *callsListener) CallFinished(ev *ldspec.DialerCallEvent) { l.receive("finished", ev) }

// expect waits for the next event, which must be the one of the kind.
func (l *callsListener) expect(t *testing.T, p ldevents.TestProvider, kind string, want *ldspec.DialerCallEvent) *ldspec.DialerCallEvent {
	t.Helper()
	select {
	case got := <-l.events:
		assert.Equal(t, kind, got.kind)
		assertSameEvent(t, want, got.ev)
		return got.ev
	case <-time.After(p.Timeout):
		require.Fail(t, "the call event was not delivered", "%s %s", kind, want.DialerId)
		return nil
	}
}

func (l *callsListener) expectNone(t *testing.T, p ldevents.TestProvider) {
	t.Helper()
	select {
	case got := <-l.events:
		assert.Fail(t, "unexpected call event", "%s %s", got.kind, got.ev.DialerId)
	case <-time.After(p.Quiet):
	}
}

// sessionsListener receives the session events of its location, skipping
// those of the other tests.
type sessionsListener struct {
	locationId string
	events     chan *ldspec.DialerSessionEvent
}

func newSessionsListener(locationId string) *sessionsListener {
	return &sessionsListener{locationId: locationId, events: make(chan *ldspec.DialerSessionEvent, 100)}
}

func (l *sessionsListener) DialerSessionUpdated(ev *ldspec.DialerSessionEvent) {
	if ev.LocationId == l.locationId {
		l.events <- ev
	}
}

// expect waits for the next event, which must be the one given.
func (l *sessionsListener) expect(t *testing.T, p ldevents.TestProvider, want *ldspec.DialerSessionEvent) *ldspec.DialerSessionEvent {
	t.Helper()
	select {
	case got := <-l.events:
		assertSameEvent(t, want, got)
		return got
	case <-time.After(p.Timeout):
		require.Fail(t, "the session event was not delivered", want.DialerId)
		return nil
	}
}

func (l *sessionsListener) expectNone(t *testing.T, p ldevents.TestProvider) {
	t.Helper()
	select {
	case got := <-l.events:
		assert.Fail(t, "unexpected session event", got.DialerId)
	case <-time.After(p.Quiet):
	}
}

// panicListener panics on every event.
type panicListener struct{}

func (panicListener) CallCreated(*ldspec.DialerCallEvent)  { panic("calls listener panic") }
func (panicListener) CallUpdated(*ldspec.DialerCallEvent)  { panic("calls listener panic") }
func (panicListener) CallFinished(*ldspec.DialerCallEvent) { panic("calls listener panic") }
func (panicListener) DialerSessionUpdated(*ldspec.DialerSessionEvent) {
	panic("sessions listener panic")
}
