package ldspec

import "fmt"

// StripeConfig is the configuration of the Stripe API client.
type StripeConfig struct {
	// BaseURL is the base url of the Stripe API, or of a simulator.
	BaseURL string
	// ApiKey is the key of the Stripe API.
	ApiKey string
}

// StripeTestConfig is the Stripe simulator of the tests.
type StripeTestConfig struct {
	// IPAddr is the address the simulator listens on.
	IPAddr string
	// Port is the port the simulator listens on.
	Port int
	// ApiKey is the API key the simulator accepts.
	ApiKey string
}

// ToStripeConfig is the configuration of the client calling the simulator.
func (tCfg StripeTestConfig) ToStripeConfig() StripeConfig {
	return StripeConfig{
		BaseURL: fmt.Sprintf("http://%s:%d", tCfg.IPAddr, tCfg.Port),
		ApiKey:  tCfg.ApiKey,
	}
}
