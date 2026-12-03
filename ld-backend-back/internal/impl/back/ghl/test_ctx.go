package ldghl

import (
	"fmt"
	ldcfg "ld-backend/internal/impl/core/cfg"

	"ld-backend/internal/spec"
	"log/slog"
)

var configServ = ldcfg.NewConfigService()

// GHLTestContext is a GHL simulator with generated data for the tests, with
// the configuration of the app to call it and its first records selected.
type GHLTestContext struct {
	GHLSimServer     ldspec.GHLServerSimulator
	GHLTestSelection ldspec.GHLTestSelection
	GHLTestConfig    ldspec.GHLTestConfig
}

// NewGHLTestContext runs a simulator with generated data of the size on the
// default test configuration, with its first records selected.
func NewGHLTestContext(sample ldspec.GHLDataSize) (*GHLTestContext, error) {
	cfg := configServ.GHLTestConfig(ldspec.TestNetworkInternal)
	return NewGHLTestContextWithCfg(cfg, sample)
}

// NewGHLTestContextWithCfg is NewGHLTestContext on the configuration, as
// another port for tests that run at the same time.
func NewGHLTestContextWithCfg(cfg ldspec.GHLTestConfig, sample ldspec.GHLDataSize) (*GHLTestContext, error) {
	ghlSimServer, err := StartGHLTestServer(cfg, sample)
	if err != nil {
		if ghlSimServer != nil {
			_ = ghlSimServer.Shutdown()
		}
		return nil, err
	}
	return &GHLTestContext{
		GHLTestConfig:    cfg,
		GHLSimServer:     ghlSimServer,
		GHLTestSelection: ghlSimServer.SelectFirstRecords(),
	}, nil
}

// NewGHLService creates the GHL service of the app for the simulator of the
// context, with the provider; a nil provider is a new mock provider.
func (ctx *GHLTestContext) NewGHLService(provider ldspec.GHLAuthProvider) (ldspec.GHLService, error) {
	if provider == nil {
		provider = NewMockAuthProvider()
	}
	return NewGHLServiceImpl(ctx.GHLTestConfig.ToGHLConfig(), provider)
}

func (ctx *GHLTestContext) Close() {
	err := ctx.GHLSimServer.Shutdown()
	if err != nil {
		slog.Error(fmt.Sprintf("failed to close ghl test server: %v", err))
	}
}

// GHLLocationTestContext is a GHL test context with the app installed in the
// selected company, as when GHL sends the install code, and the service of
// the selected location.
type GHLLocationTestContext struct {
	*GHLTestContext
	Provider ldspec.GHLAuthProvider
	Service  ldspec.GHLService
	Location ldspec.GHLLocationService
}

// NewGHLLocationTestContext runs a GHL test context with generated data of
// the size on the configuration, installs the app with the code of the
// selected company and gets the service of the selected location; a nil
// provider is a new mock provider.
func NewGHLLocationTestContext(cfg ldspec.GHLTestConfig, size ldspec.GHLDataSize, provider ldspec.GHLAuthProvider) (*GHLLocationTestContext, error) {
	ctx, err := NewGHLTestContextWithCfg(cfg, size)
	if err != nil {
		return nil, err
	}
	if provider == nil {
		provider = NewMockAuthProvider()
	}
	result := &GHLLocationTestContext{GHLTestContext: ctx, Provider: provider}
	result.Service, err = ctx.NewGHLService(provider)
	if err != nil {
		ctx.Close()
		return nil, fmt.Errorf("failed to create the GHL service: %w", err)
	}
	result.Location, err = result.InstallSelection(ctx.GHLTestSelection)
	if err != nil {
		ctx.Close()
		return nil, err
	}
	return result, nil
}

// InstallSelection installs the app with the code of the selected company
// and returns the service of the selected location.
func (ctx *GHLLocationTestContext) InstallSelection(selection ldspec.GHLTestSelection) (ldspec.GHLLocationService, error) {
	if selection.LocationId == "" {
		return nil, fmt.Errorf("the selection has no location, the simulator has no data")
	}
	_, err := ctx.Service.AppInstalled(selection.AuthCode)
	if err != nil {
		return nil, fmt.Errorf("failed to install the app in company %s: %w", selection.CompanyId, err)
	}
	location, err := ctx.Service.GetLocation(selection.LocationId)
	if err != nil {
		return nil, fmt.Errorf("failed to get the location %s: %w", selection.LocationId, err)
	}
	return location, nil
}
