package ldspec

// InfoConfig is the configuration of the info service, the business layer of
// the GHL locations.
type InfoConfig struct {
	// NodeId is the id of the server node, which holds the locks of the
	// contacts and DIDs its dialers call.
	NodeId  string
	BaseURL string
	// BaseURL is the public url of the node, as https://host:port, saved
	// with the node for the clients to find the nodes of the cluster.
	NodeBaseURL string
	// DBConfig are the core database and the database of each location.
	DB DBConfig
	// GHLConfig is the GHL marketplace app the server is.
	GHL    GHLConfig
	Events EventsConfig
	Stripe StripeConfig
	Telnyx TelnyxConfig
	// JWTSecret is the secret used to sign the JWT tokens for all user sessions.
	JWTSecret  string
	Recordings RecordingsConfig
}

// InfoTestConfig is the configuration of the info service in the tests, with
// the test databases and the GHL simulator.
type InfoTestConfig struct {
	// NodeId is the id of the server node.
	NodeId string
	// JWTSecret is the secret used to sign the JWT tokens for all user sessions.
	JWTSecret string
	// GHLDataSize is the size of the data the GHL simulator generates.
	GHLDataSize GHLDataSize
	// DBTestConfig are the test databases.
	DB DBTestConfig
	// GHLTestConfig is the GHL simulator the service calls.
	GHL        GHLTestConfig
	Events     EventsTestConfig
	Stripe     StripeTestConfig
	Telnyx     TelnyxTestConfig
	Recordings RecordingsConfig
}

// ToInfoConfig is the configuration of the info service with the test
// databases and the GHL simulator.
func (cfg InfoTestConfig) ToInfoConfig() InfoConfig {
	return InfoConfig{
		NodeId:     cfg.NodeId,
		JWTSecret:  cfg.JWTSecret,
		Events:     cfg.Events.ToEventsConfig(),
		DB:         cfg.DB.ToDBConfig(),
		GHL:        cfg.GHL.ToGHLConfig(),
		Telnyx:     cfg.Telnyx.ToTelnyxConfig(),
		Stripe:     cfg.Stripe.ToStripeConfig(),
		Recordings: cfg.Recordings,
	}
}
