package ldspec

import (
	"fmt"
	ldspec "ld-backend/internal/spec"
)

// Config es el acceso raíz.
// Jerarquía: cfg.Categoria.Tipo.Propiedad
type Config struct {
	Calls  CallsConfig  `mapstructure:"calls"   yaml:"calls"`
	DB     DBConfig     `mapstructure:"db"      yaml:"db"`
	Events EventsConfig `mapstructure:"events"  yaml:"events"`
	GHL    GHLConfig    `mapstructure:"ghl"     yaml:"ghl"`
	Info   InfoConfig   `mapstructure:"info"    yaml:"info"`
	Stripe StripeConfig `mapstructure:"stripe"  yaml:"stripe"`
	Telnyx TelnyxConfig `mapstructure:"telnyx"  yaml:"telnyx"`
}

func (c *Config) Validate() error {
	if err := c.DB.Validate(); err != nil {
		return fmt.Errorf("db: %w", err)
	}
	// ... etc

	c.Events.KafkaIpAddr = "10.1.1.1"
	

	return nil

}
