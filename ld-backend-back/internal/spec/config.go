package ldspec

// LDAppConfig is the configuration of the LeadDial server: the web server,
// the calls and the data of the GHL locations.
type LDAppConfig struct {
	// EnvName is the name of the environment, as local or prod; it selects
	// the color and the title of the user interface.
	EnvName string
	// WebConfig is the configuration of the web server.
	Web WebConfig
	// CallsConfig is the configuration of the WebRTC and SIP calls.
	Calls CallsConfig
	// InfoConfig is the configuration of the databases and of GHL.
	Info InfoConfig
}

// LDAppTestConfig is the configuration of the server for the tests, with
// the GHL simulator and the databases they run with.
type LDAppTestConfig struct {
	EnvName string
	Web     WebConfig
	Info    InfoTestConfig
	Calls   CallsTestConfig
}

func (cfg LDAppTestConfig) ToAppConfig() LDAppConfig {
	return LDAppConfig{
		EnvName: cfg.EnvName,
		Web:     cfg.Web,
		Calls:   cfg.Calls.ToCallsConfig(),
		Info:    cfg.Info.ToInfoConfig(),
	}
}

// TestConfigService builds the configurations of the tests, pointing at the
// test servers and simulators of a TestNetwork.
type TestConfigService interface {
	// InMemoryDBConfig is the SQLite databases kept in memory.
	InMemoryDBConfig() DBTestConfig
	// TestdataDBFolderConfig is the SQLite database files in testdata/dbs.
	TestdataDBFolderConfig() DBTestConfig
	// PostgresDBConfig is the PostgreSQL test server on the network.
	PostgresDBConfig(net TestNetwork) DBTestConfig
	// CockroachDBConfig is the CockroachDB test cluster on the network.
	CockroachDBConfig(net TestNetwork) DBTestConfig
	// GHLTestConfigWithNet is the GHL simulator on the network.
	GHLTestConfig(net TestNetwork) GHLTestConfig
	// InfoTestConfig is the info service on the network; it uses the
	// SQLite files on the internal network and PostgreSQL on the others.
	InfoTestConfig(net TestNetwork) InfoTestConfig
	// SipConfig is the SIP server on UDP, calling the test trunk.
	SipConfig(net TestNetwork) SIPTestConfig
	// SipSecureConfig is the SIP server on TLS, calling the test trunk.
	SipSecureConfig(net TestNetwork) SIPTestConfig
	// SipFsConfig is the SIP server calling a local FreeSWITCH trunk with
	// digest authentication.
	SipFsConfig() SIPTestConfig
	// CallsConfig is the calls with the SipConfig SIP server.
	CallsConfig(net TestNetwork) CallsTestConfig
	// CallsSecureConfig is the calls with the SipSecureConfig SIP server.
	CallsSecureConfig(net TestNetwork) CallsTestConfig
	// CallsFsConfig is the calls with the SipFsConfig SIP server.
	CallsFsConfig() CallsTestConfig
	// TelnyxTestConfig is the Telnyx simulator on the network.
	TelnyxTestConfig(net TestNetwork) TelnyxTestConfig
	// StripeTestConfig is the Stripe simulator on the network.
	StripeTestConfig(net TestNetwork) StripeTestConfig
	// EventsTestConfig is the Kafka test server on the network.
	EventsTestConfig(net TestNetwork) EventsTestConfig
	// LDAppTestConfig is the configuration of the whole server on the test
	// network, with the GHL simulator and the databases it runs with.
	LDAppTestConfig(net TestNetwork) LDAppTestConfig
	TLSCertsTest() TLSCerts
}
