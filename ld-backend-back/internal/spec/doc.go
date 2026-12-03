// Package ldspec holds the configuration types of the LeadDial server and of
// its services: the web server, the WebRTC and SIP calls, the databases, the
// GHL marketplace app, the events, Telnyx and Stripe.
//
// Each service has a production configuration, as DBConfig, and a test
// configuration, as DBTestConfig, which points at the simulators and test
// servers and converts to the production one with its To*Config method. The
// test configurations are built by a TestConfigService for a TestNetwork.
package ldspec

import "errors"

var (
	// ErrInvalidCredentials is returned when the client id or secret of a
	// service account is wrong, or the account is inactive.
	ErrInvalidCredentials = errors.New("invalid client credentials")
	// ErrInvalidToken is returned when the token of a service account is
	// missing, invalid or expired, or its account is no longer active.
	ErrInvalidToken = errors.New("invalid token")
	// ErrServiceAccountForbidden is returned when the location of a service
	// account token is not installed.
	ErrServiceAccountForbidden = errors.New("service account not allowed for the location")
	// ErrCompanyNotFound is returned when the app is not installed in the
	// company.
	ErrCompanyNotFound = errors.New("company not found")
	// ErrDidGroupExists is returned when another DID group has the name,
	// ignoring case.
	ErrDidGroupExists = errors.New("a did group with the name already exists")
)
