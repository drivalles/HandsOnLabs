package ldghl_test

import (
	"testing"

	ldghl "ld-backend/internal/impl/back/ghl"
	lddata "ld-backend/internal/impl/core/data"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppInstalled(t *testing.T) {
	ctx := newTestContext(t, ldspec.GHLDataMedium)
	sim := ctx.GHLSimServer
	companies := sim.ListCompanies()
	require.Len(t, companies, 3, "the medium data has 3 companies")

	t.Run("installs each company with its code", func(t *testing.T) {
		provider := ldghl.NewMockAuthProvider()
		service, err := ctx.NewGHLService(provider)
		require.NoError(t, err)

		for _, companyId := range companies {
			codes := sim.GetCompanyAuthCodes(companyId)
			require.NotEmpty(t, codes)
			resp, err := service.AppInstalled(codes[0])
			require.NoError(t, err)

			assert.Equal(t, ldspec.GHLInstallType(ldspec.GHLInstallTypeCompany), resp.InstallType)
			assert.Nil(t, resp.Location)
			require.NotNil(t, resp.Company)
			assert.Equal(t, companyId, resp.Company.CompanyId)
			require.NotNil(t, resp.Company.AccessToken)
			require.NotNil(t, resp.Company.RefreshToken)
			assert.NoError(t, sim.AgencyAuth(*resp.Company.AccessToken), "the agency token is one GHL gave")
			require.NotNil(t, resp.Company.ExpiresIn)
			assert.Positive(t, *resp.Company.ExpiresIn)
			assert.Equal(t, codes[0], *resp.Company.InstallAuthCode)

			saved, err := provider.FindCompany(companyId)
			require.NoError(t, err)
			assert.Equal(t, *resp.Company.AccessToken, *saved.AccessToken, "the company is saved with its token")
		}
	})

	t.Run("saves the installed locations of the company", func(t *testing.T) {
		provider := ldghl.NewMockAuthProvider()
		service, err := ctx.NewGHLService(provider)
		require.NoError(t, err)

		for _, companyId := range companies {
			_, err := service.AppInstalled(sim.GetCompanyAuthCodes(companyId)[0])
			require.NoError(t, err)

			locations, err := service.GetLocations(companyId)
			require.NoError(t, err)
			ids := make([]string, 0, len(locations))
			for _, location := range locations {
				ids = append(ids, location.LocationId)
				assert.Equal(t, companyId, location.CompanyId)
				assert.Equal(t, ldspec.GHLInstallType(ldspec.GHLInstallTypeCompany), location.InstallType)
				assert.NotEmpty(t, location.Name)
				assert.Nil(t, location.AccessToken, "the location token is got when it is first used")
			}
			assert.Equal(t, sim.GetCompanyLocations(companyId), ids)
		}
	})

	t.Run("installing again with the same code keeps the installation", func(t *testing.T) {
		service, err := ctx.NewGHLService(nil)
		require.NoError(t, err)
		code := sim.GetCompanyAuthCodes(companies[0])[0]

		first, err := service.AppInstalled(code)
		require.NoError(t, err)
		second, err := service.AppInstalled(code)
		require.NoError(t, err)
		assert.Equal(t, *first.Company.AccessToken, *second.Company.AccessToken)

		locations, err := service.GetLocations(companies[0])
		require.NoError(t, err)
		assert.Len(t, locations, len(sim.GetCompanyLocations(companies[0])), "the locations are not duplicated")
	})

	t.Run("an unknown code is not installed", func(t *testing.T) {
		provider := ldghl.NewMockAuthProvider()
		service, err := ctx.NewGHLService(provider)
		require.NoError(t, err)

		_, err = service.AppInstalled("not-a-code")
		require.Error(t, err)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
		saved, err := provider.FindCompanies()
		require.NoError(t, err)
		assert.Empty(t, saved)
	})

	t.Run("a company without installed locations fails", func(t *testing.T) {
		sim.AddCompany("company-without-locations", "code-without-locations")
		service, err := ctx.NewGHLService(nil)
		require.NoError(t, err)

		_, err = service.AppInstalled("code-without-locations")
		assert.ErrorContains(t, err, "no installed locations")
	})
}

func TestGetLocation(t *testing.T) {
	ctx := newTestContext(t, ldspec.GHLDataMedium)
	sim := ctx.GHLSimServer
	companies := sim.ListCompanies()
	service, err := ctx.NewGHLService(nil)
	require.NoError(t, err)
	installed := companies[0]
	notInstalled := companies[1]
	_, err = service.AppInstalled(sim.GetCompanyAuthCodes(installed)[0])
	require.NoError(t, err)

	t.Run("returns the service of each installed location", func(t *testing.T) {
		for _, locationId := range sim.GetCompanyLocations(installed) {
			location, err := service.GetLocation(locationId)
			require.NoError(t, err)
			assert.Equal(t, locationId, location.LocationId())
			assert.Equal(t, installed, location.CompanyId())
		}
	})

	t.Run("fails for a location of a company not installed", func(t *testing.T) {
		_, err := service.GetLocation(sim.GetCompanyLocations(notInstalled)[0])
		assert.Error(t, err)
	})

	t.Run("fails for an unknown location", func(t *testing.T) {
		_, err := service.GetLocation("unknown-location")
		assert.Error(t, err)
	})
}

func TestIsValidLocation(t *testing.T) {
	ctx := newTestContext(t, ldspec.GHLDataMedium)
	sim := ctx.GHLSimServer
	companies := sim.ListCompanies()
	service, err := ctx.NewGHLService(nil)
	require.NoError(t, err)
	for _, companyId := range companies[:2] {
		_, err = service.AppInstalled(sim.GetCompanyAuthCodes(companyId)[0])
		require.NoError(t, err)
	}

	t.Run("the locations of the company are valid", func(t *testing.T) {
		for _, companyId := range companies[:2] {
			for _, locationId := range sim.GetCompanyLocations(companyId) {
				assert.True(t, service.IsValidLocation(companyId, locationId), "%s of %s", locationId, companyId)
			}
		}
	})

	t.Run("the locations of another company are not valid", func(t *testing.T) {
		for _, locationId := range sim.GetCompanyLocations(companies[1]) {
			assert.False(t, service.IsValidLocation(companies[0], locationId))
		}
	})

	t.Run("the locations of a company not installed are not valid", func(t *testing.T) {
		for _, locationId := range sim.GetCompanyLocations(companies[2]) {
			assert.False(t, service.IsValidLocation(companies[2], locationId))
		}
	})

	t.Run("unknown ids are not valid", func(t *testing.T) {
		assert.False(t, service.IsValidLocation(companies[0], "unknown-location"))
		assert.False(t, service.IsValidLocation("unknown-company", sim.GetCompanyLocations(companies[0])[0]))
		assert.False(t, service.IsValidLocation("", ""))
	})
}

func TestGHLUserData(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	sim := ctx.GHLSimServer
	service := ctx.Service

	t.Run("decrypts the user data GHL sends", func(t *testing.T) {
		for _, user := range sim.GetLocationUsers(ctx.GHLTestSelection.LocationId) {
			encrypted, err := sim.EncryptGHLUserData(user)
			require.NoError(t, err)
			decrypted, err := service.DecryptGHLUserData(encrypted)
			require.NoError(t, err)
			assert.Equal(t, user, decrypted)
		}
	})

	t.Run("decrypts what it encrypts", func(t *testing.T) {
		user := ctx.GHLTestSelection.User
		require.NotNil(t, user)
		user.IsAgencyOwner = ldutils.Ptr(true)
		user.VersionId = ldutils.Ptr("v2")
		encrypted, err := service.EncryptGHLUserData(user)
		require.NoError(t, err)
		decrypted, err := service.DecryptGHLUserData(encrypted)
		require.NoError(t, err)
		assert.Equal(t, user, decrypted)
	})

	t.Run("encrypts as GHL does", func(t *testing.T) {
		encrypted, err := service.EncryptGHLUserData(ctx.GHLTestSelection.User)
		require.NoError(t, err)
		other, err := ldghl.EncryptGHLUserDataWithKey(ctx.GHLTestConfig.SimulatorSharedKey, ctx.GHLTestSelection.User)
		require.NoError(t, err)
		first, err := service.DecryptGHLUserData(encrypted)
		require.NoError(t, err)
		second, err := service.DecryptGHLUserData(other)
		require.NoError(t, err)
		assert.Equal(t, first, second)
	})

	t.Run("rejects invalid data", func(t *testing.T) {
		otherKey, err := ldghl.EncryptGHLUserDataWithKey("another-shared-key", ctx.GHLTestSelection.User)
		require.NoError(t, err)
		notJson, err := lddata.NewAesCrypt(ctx.GHLTestConfig.SimulatorSharedKey).Encrypt("not the user data")
		require.NoError(t, err)

		cases := map[string]string{
			"empty":                  "",
			"too short":              "abc",
			"not encrypted":          "this is plain text that is long enough",
			"not base64":             "!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!",
			"encrypted with another": otherKey,
			"encrypted not json":     notJson,
		}
		for name, data := range cases {
			t.Run(name, func(t *testing.T) {
				result, err := service.DecryptGHLUserData(data)
				assert.ErrorIs(t, err, ldspec.ErrGHLInvalidEncryptedData)
				assert.Nil(t, result)
			})
		}
	})
}
