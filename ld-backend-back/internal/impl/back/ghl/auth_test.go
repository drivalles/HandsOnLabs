package ldghl_test

import (
	"sync"
	"testing"
	"time"

	ldghl "ld-backend/internal/impl/back/ghl"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// tokenLifetime is the lifetime in seconds of the tokens the simulator
// gives, as GHL does.
const tokenLifetime = int64(86399)

// expiredCreation is a creation time of a token that the service considers
// expired, as it expires the tokens 6 hours before GHL.
var expiredCreation = func() time.Time { return time.Now().Add(-19 * time.Hour) }

func TestLocationToken(t *testing.T) {
	t.Run("a new location gets its token on the first call", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		locationId := ctx.GHLTestSelection.LocationId
		before, err := ctx.Provider.FindLocation(locationId)
		require.NoError(t, err)
		require.Nil(t, before.AccessToken)

		_, err = ctx.Location.GetPipelines()
		require.NoError(t, err)

		after, err := ctx.Provider.FindLocation(locationId)
		require.NoError(t, err)
		require.NotNil(t, after.AccessToken)
		tokenLocation, err := ctx.GHLSimServer.LocationAuth(*after.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, locationId, tokenLocation, "the token is of the location")
		assert.Equal(t, ctx.GHLTestSelection.CompanyId, after.CompanyId)
		assert.Equal(t, ldspec.GHLInstallType(ldspec.GHLInstallTypeCompany), after.InstallType)
	})

	t.Run("the token is kept while it is valid", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		locationId := ctx.GHLTestSelection.LocationId
		_, err := ctx.Location.GetPipelines()
		require.NoError(t, err)
		first, err := ctx.Provider.FindLocation(locationId)
		require.NoError(t, err)

		_, err = ctx.Location.GetCustomFields()
		require.NoError(t, err)
		_, err = ctx.Location.SearchUsers()
		require.NoError(t, err)

		second, err := ctx.Provider.FindLocation(locationId)
		require.NoError(t, err)
		assert.Equal(t, *first.AccessToken, *second.AccessToken)
	})

	t.Run("an expired location token is replaced", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		locationId := ctx.GHLTestSelection.LocationId
		_, err := ctx.Location.GetPipelines()
		require.NoError(t, err)
		expired, err := ctx.Provider.FindLocation(locationId)
		require.NoError(t, err)
		expiredToken := *expired.AccessToken
		expired.ExpiresIn = ldutils.Ptr(tokenLifetime)
		expired.CreatedAt = expiredCreation()
		require.NoError(t, ctx.Provider.SaveLocation(expired))

		_, err = ctx.Location.GetPipelines()
		require.NoError(t, err)

		renewed, err := ctx.Provider.FindLocation(locationId)
		require.NoError(t, err)
		assert.NotEqual(t, expiredToken, *renewed.AccessToken)
		assert.WithinDuration(t, time.Now(), renewed.CreatedAt, time.Minute)
	})

	t.Run("an expired agency token is refreshed first", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		companyId := ctx.GHLTestSelection.CompanyId
		company, err := ctx.Provider.FindCompany(companyId)
		require.NoError(t, err)
		oldAccess, oldRefresh := *company.AccessToken, *company.RefreshToken
		company.CreatedAt = expiredCreation()
		require.NoError(t, ctx.Provider.SaveCompany(company))

		_, err = ctx.Location.GetPipelines()
		require.NoError(t, err)

		refreshed, err := ctx.Provider.FindCompany(companyId)
		require.NoError(t, err)
		require.NotNil(t, refreshed.AccessToken)
		require.NotNil(t, refreshed.RefreshToken)
		assert.NotEqual(t, oldAccess, *refreshed.AccessToken)
		assert.NotEqual(t, oldRefresh, *refreshed.RefreshToken, "GHL replaces the refresh token")
		assert.NoError(t, ctx.GHLSimServer.AgencyAuth(*refreshed.AccessToken))
		assert.Equal(t, company.InstallAuthCode, refreshed.InstallAuthCode, "the install code is kept")

		location, err := ctx.Provider.FindLocation(ctx.GHLTestSelection.LocationId)
		require.NoError(t, err)
		assert.NotNil(t, location.AccessToken)
	})

	t.Run("an expired agency token without a refresh token fails", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		company, err := ctx.Provider.FindCompany(ctx.GHLTestSelection.CompanyId)
		require.NoError(t, err)
		company.CreatedAt = expiredCreation()
		company.RefreshToken = nil
		require.NoError(t, ctx.Provider.SaveCompany(company))

		_, err = ctx.Location.GetPipelines()
		assert.ErrorContains(t, err, "refresh token")
	})

	t.Run("a refresh token GHL does not know fails", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		company, err := ctx.Provider.FindCompany(ctx.GHLTestSelection.CompanyId)
		require.NoError(t, err)
		company.CreatedAt = expiredCreation()
		company.RefreshToken = ldutils.Ptr("unknown-refresh-token")
		require.NoError(t, ctx.Provider.SaveCompany(company))

		_, err = ctx.Location.GetPipelines()
		assert.ErrorContains(t, err, "unauthorized")
	})

	t.Run("a location token GHL does not know fails", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		location, err := ctx.Provider.FindLocation(ctx.GHLTestSelection.LocationId)
		require.NoError(t, err)
		location.AccessToken = ldutils.Ptr("revoked-token")
		location.CreatedAt = time.Now()
		require.NoError(t, ctx.Provider.SaveLocation(location))

		_, err = ctx.Location.GetPipelines()
		assert.ErrorContains(t, err, "unauthorized")
		_, err = ctx.Location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{})
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})
}

func TestLocationTokenConcurrent(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	expected := ctx.GHLSimServer.GetCompanyPipelines(ctx.GHLTestSelection.LocationId)

	// every call finds the token missing at the same time
	const calls = 12
	var wg sync.WaitGroup
	errs := make([]error, calls)
	results := make([][]*ldspec.GHLPipeline, calls)
	for i := range calls {
		wg.Go(func() {
			results[i], errs[i] = ctx.Location.GetPipelines()
		})
	}
	wg.Wait()

	for i := range calls {
		require.NoError(t, errs[i], "call %d", i)
		assert.Equal(t, expected, results[i], "call %d", i)
	}
	location, err := ctx.Provider.FindLocation(ctx.GHLTestSelection.LocationId)
	require.NoError(t, err)
	require.NotNil(t, location.AccessToken)
	_, err = ctx.GHLSimServer.LocationAuth(*location.AccessToken)
	assert.NoError(t, err, "the saved token is valid")
}

func TestMockAuthProvider(t *testing.T) {
	provider := ldghl.NewMockAuthProvider()

	t.Run("a record not saved is not found", func(t *testing.T) {
		_, err := provider.FindCompany("unknown")
		assert.Error(t, err)
		_, err = provider.FindLocation("unknown")
		assert.Error(t, err)
	})

	t.Run("keeps copies of the records", func(t *testing.T) {
		company := &ldspec.GHLCompany{CompanyId: "c1", AccessToken: ldutils.Ptr("token")}
		require.NoError(t, provider.SaveCompany(company))
		*company.AccessToken = "changed"

		saved, err := provider.FindCompany("c1")
		require.NoError(t, err)
		assert.Equal(t, "token", *saved.AccessToken)
		assert.False(t, saved.CreatedAt.IsZero(), "a record without date is created now")
	})

	t.Run("an install code is used once", func(t *testing.T) {
		first, err := provider.SaveCompanyAppInstall("code", &ldspec.GHLCompany{CompanyId: "c2", AccessToken: ldutils.Ptr("first")})
		require.NoError(t, err)
		second, err := provider.SaveCompanyAppInstall("code", &ldspec.GHLCompany{CompanyId: "c2", AccessToken: ldutils.Ptr("second")})
		require.NoError(t, err)
		assert.Equal(t, *first.AccessToken, *second.AccessToken)

		_, err = provider.SaveCompanyAppInstall("", &ldspec.GHLCompany{CompanyId: "c3"})
		assert.Error(t, err)
	})

	t.Run("lists the locations of a company by id", func(t *testing.T) {
		for _, id := range []string{"l3", "l1", "l2"} {
			require.NoError(t, provider.SaveLocation(&ldspec.GHLLocation{CompanyId: "c4", LocationId: id}))
		}
		require.NoError(t, provider.SaveLocation(&ldspec.GHLLocation{CompanyId: "other", LocationId: "l4"}))

		locations, err := provider.FindLocations("c4")
		require.NoError(t, err)
		ids := []string{}
		for _, location := range locations {
			ids = append(ids, location.LocationId)
		}
		assert.Equal(t, []string{"l1", "l2", "l3"}, ids)
	})
}
