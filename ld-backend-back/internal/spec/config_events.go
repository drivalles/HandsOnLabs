package ldspec

// EventsConfig is the configuration of the events published between the
// services.
type EventsConfig struct {
	UserInMemoryProvider bool
	// KafkaIpAddr is the address of the Kafka broker.
	KafkaIpAddr string
}

// EventsTestConfig is the Kafka test server of the tests.
type EventsTestConfig struct {
	UserInMemoryProvider bool
	// KafkaIpAddr is the address of the Kafka test server.
	KafkaIpAddr string
}

// ToEventsConfig is the configuration of the events with the test server.
func (e EventsTestConfig) ToEventsConfig() EventsConfig {
	return EventsConfig{
		UserInMemoryProvider: e.UserInMemoryProvider,
		KafkaIpAddr:          e.KafkaIpAddr,
	}
}
