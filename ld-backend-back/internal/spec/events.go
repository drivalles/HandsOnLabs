package ldspec

import "time"

// DialerCallEvent is a change of a call made by a dialer.
type DialerCallEvent struct {
	// CompanyId is the GHL company of the location.
	CompanyId string `json:"companyId"`
	// LocationId is the GHL location of the dialer.
	LocationId string `json:"locationId"`
	// DialerId is the id of the dialer session that made the call, the same
	// as LDInfoDialerSession.Id.
	DialerId string `json:"dialerId"`
	// UserId is the GHL id of the caller of the dialer.
	UserId string `json:"userId"`
	// UserName is the name of the caller of the dialer.
	UserName string `json:"userName"`
	// CallId is the id of the call, the same as LDInfoCall.Id; it may be nil.
	CallId *uint `json:"callId"`
}

// DialerSessionEvent is a change of a dialer session, as its caller status,
// calling params or current call.
type DialerSessionEvent struct {
	// Time is when the change happened.
	Time *time.Time `json:"time"`
	// DialerId is the id of the dialer session, the same as
	// LDInfoDialerSession.Id.
	DialerId string `json:"dialerId"`
	// UserId is the GHL id of the caller of the dialer.
	UserId string `json:"userId"`
	// UserName is the name of the caller of the dialer.
	UserName string `json:"userName"`
	// LocationId is the GHL location of the dialer.
	LocationId string `json:"locationId"`
	// CompanyId is the GHL company of the location.
	CompanyId string `json:"companyId"`
}

// EventsService tells the registered listeners about the calls and dialer
// sessions. Each event is delivered in its own goroutine, so the methods do
// not wait for the listeners and the events may arrive out of order. Every
// listener gets the events of all the locations and filters them. A panic in
// a listener is recovered and skips the remaining listeners of that event.
type EventsService interface {
	LDProcess
	VerifyHealth() error
	// RegisterCallsListener adds the listener under the id; an existing
	// listener with the id is replaced.
	RegisterCallsListener(id string, listener CallsEventsListener)
	// UnregisterCallsListener removes the calls listener with the id.
	UnregisterCallsListener(id string)
	// CallCreated tells the calls listeners a call started.
	CallCreated(call *DialerCallEvent)
	// CallUpdated tells the calls listeners a call changed, as when it is
	// answered.
	CallUpdated(call *DialerCallEvent)
	// CallFinished tells the calls listeners a call ended.
	CallFinished(call *DialerCallEvent)
	// RegisterSessionsListener adds the listener under the id; an existing
	// listener with the id is replaced.
	RegisterSessionsListener(id string, listener SessionsEventsListener)
	// UnregisterSessionsListener removes the sessions listener with the id.
	UnregisterSessionsListener(id string)
	// DialerSessionUpdated tells the sessions listeners a dialer session
	// changed.
	DialerSessionUpdated(event *DialerSessionEvent)
}

// CallsEventsListener receives the call events of an EventsService. The
// methods are called from other goroutines, so they must be safe for
// concurrent use.
type CallsEventsListener interface {
	// CallCreated is called when a call starts.
	CallCreated(call *DialerCallEvent)
	// CallUpdated is called when a call changes.
	CallUpdated(call *DialerCallEvent)
	// CallFinished is called when a call ends.
	CallFinished(call *DialerCallEvent)
}

// SessionsEventsListener receives the dialer session events of an
// EventsService. The method is called from other goroutines, so it must be
// safe for concurrent use.
type SessionsEventsListener interface {
	// DialerSessionUpdated is called when a dialer session changes.
	DialerSessionUpdated(event *DialerSessionEvent)
}
