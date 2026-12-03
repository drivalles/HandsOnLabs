package ldtelnyx

import ldspec "ld-backend/internal/spec"

type telnyxSimulator struct {
}

func NewTelnyxSimulator(cfg ldspec.TelnyxTestConfig) ldspec.TelnyxSimulator {
	return &telnyxSimulator{}
}

func (sim *telnyxSimulator) StartRunning() error {
	return nil
}

func (sim *telnyxSimulator) IsRunning() bool {
	return false
}

func (sim *telnyxSimulator) IsShuttingDown() bool {
	return false
}

func (sim *telnyxSimulator) Shutdown() error {
	return nil
}

func (sim *telnyxSimulator) AwaitShutdown() error {
	return nil
}
