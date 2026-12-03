package ldspec

type LDServer interface {
	StartRunning() error
	IsRunning() bool
	IsShuttingDown() bool
	Shutdown() error
	AwaitShutdown() error
}

type LDProcess interface {
	Start() error
	Stop() error
}

type LDNetworkService interface {
	Listen() error
	Close() error
}
