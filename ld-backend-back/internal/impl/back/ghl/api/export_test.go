package ldghlapi

import (
	"time"

	"ld-backend/internal/spec"
)

// This file exports internals of the package for the tests of the ldghlapi_test
// package.

type SimulationData = simulationData

type GhlApiServerClaims = ghlApiServerClaims

var GenerateSimulationData = generateSimulationData

var StageStatus = stageStatus

var CustomFieldTemplatesCount = len(customFieldTemplates)

// RateLimit and RateBurst are the limits of the client's rate limiters.
const (
	RateLimit = ghlRateLimit
	RateBurst = ghlRateBurst
)

// DataSizeSpec is the exported copy of dataSizeSpec.
type DataSizeSpec struct {
	Companies           int
	LocationsPerCompany int
	UsersPerCompany     int
	Pipelines           int
	Contacts            int
	Calls               int
	CallsHistory        time.Duration
	ContactsHistory     time.Duration
}

var DataSizes = func() map[ldspec.GHLDataSize]DataSizeSpec {
	sizes := make(map[ldspec.GHLDataSize]DataSizeSpec, len(dataSizes))
	for size, s := range dataSizes {
		sizes[size] = DataSizeSpec{
			Companies:           s.companies,
			LocationsPerCompany: s.locationsPerCompany,
			UsersPerCompany:     s.usersPerCompany,
			Pipelines:           s.pipelines,
			Contacts:            s.contacts,
			Calls:               s.calls,
			CallsHistory:        s.callsHistory,
			ContactsHistory:     s.contactsHistory,
		}
	}
	return sizes
}()

// ClientConfig is the configuration a client was created with.
type ClientConfig struct {
	BaseUrl     string
	ClientCred  ldspec.GHLClientCredentials
	AppId       string
	JwtResolver JwtResolver
	Timeout     time.Duration
}

func ClientConfigOf(client GHLApiClient) ClientConfig {
	c := client.(*ghlApiClientImpl)
	return ClientConfig{
		BaseUrl:     c.baseUrl,
		ClientCred:  c.clientCred,
		AppId:       c.appId,
		JwtResolver: c.jwtResolver,
		Timeout:     c.timeout,
	}
}

func ShiftDates(loc *GHLSimulatedLocation, delta time.Duration) {
	loc.shiftDates(delta)
}

func GeneratedAt(repo GHLApiServerSimulationRepo) time.Time {
	return repo.(*ghlApiServerSimulationRepo).generatedAt
}
