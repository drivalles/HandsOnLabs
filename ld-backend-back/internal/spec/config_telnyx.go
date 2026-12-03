package ldspec

import "fmt"

// TelnyxConfig is the configuration of the Telnyx API client.
type TelnyxConfig struct {
	// BaseURL is the base url of the Telnyx API, or of a simulator.
	BaseURL string
	// ApiKey is the key of the Telnyx API.
	ApiKey string
}

// TelnyxTestConfig is the Telnyx simulator of the tests.
type TelnyxTestConfig struct {
	// IPAddr is the address the simulator listens on.
	IPAddr string
	// Port is the port the simulator listens on.
	Port int
	// ApiKey is the API key the simulator accepts.
	ApiKey string
}

func (tCfg TelnyxTestConfig) ToTelnyxConfig() TelnyxConfig {
	return TelnyxConfig{
		BaseURL: fmt.Sprintf("http://%s:%d", tCfg.IPAddr, tCfg.Port),
		ApiKey:  tCfg.ApiKey,
	}
}
