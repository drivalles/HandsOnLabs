package ldstripe

import ldspec "ld-backend/internal/spec"

type stripeSimulator struct {
}

func NewStripeSimulator(cfg ldspec.StripeTestConfig) ldspec.StripeSimulator {
	return &stripeSimulator{}
}

func (*stripeSimulator) StartRunning() error {
	return nil
}

func (*stripeSimulator) IsRunning() bool {
	return false
}

func (*stripeSimulator) IsShuttingDown() bool {
	return false
}

func (*stripeSimulator) Shutdown() error {
	return nil
}

func (*stripeSimulator) AwaitShutdown() error {
	return nil
}
