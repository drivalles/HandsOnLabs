package ldghl

import (
	"errors"
	"fmt"
	"ld-backend/internal/impl/back/ghl/api"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"log/slog"
	"sync"
	"time"
)

type ghlAuthServiceImpl struct {
	provider          ldspec.GHLAuthProvider
	ghlClient         ldghlapi.GHLApiClient
	agencyRefreshMu   sync.Mutex
	locationRefreshMu sync.Mutex
	appInstalledMu    sync.Mutex
}

func newGHLAuthServiceImpl(provider ldspec.GHLAuthProvider) *ghlAuthServiceImpl {
	return &ghlAuthServiceImpl{provider: provider}
}

func (as *ghlAuthServiceImpl) setGHLClient(ghlClient ldghlapi.GHLApiClient) {
	as.ghlClient = ghlClient
}

func (as *ghlAuthServiceImpl) AppInstalled(code string) (*ldspec.GHLInstallResponse, error) {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	slog.Info(fmt.Sprintf("getting app install for code: %s", code), "module", "impl/back/ghl/auth")
	auth, err := as.ghlClient.SubmitOAuth(code)
	if err != nil {
		return nil, fmt.Errorf("failed to submit oauth: %w", err)
	}

	slog.Info(fmt.Sprintf("received oauth response: %+v", auth), "module", "impl/back/ghl/auth")

	if auth.UserType != nil && *auth.UserType == "Location" {
		return as.locationAppInstall(code, auth)
	}

	return as.companyAppInstall(code, auth)
}

func (as *ghlAuthServiceImpl) AgencyJwtExpired(companyId string) bool {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	install, err := as.provider.FindCompany(companyId)
	if err != nil || install == nil {
		return true
	}
	res := companyJwtHasExpire(install)
	return res
}

func (as *ghlAuthServiceImpl) GetCompanyId(locationId string) (string, error) {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	install, err := as.provider.FindLocation(locationId)
	if err != nil {
		return "", err
	}
	if install == nil {
		return "", errors.New("location not found")
	}
	return install.CompanyId, nil
}

func (as *ghlAuthServiceImpl) GetLocations(companyId string) ([]*ldspec.GHLLocation, error) {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	return as.provider.FindLocations(companyId)
}

func (as *ghlAuthServiceImpl) LocationsJwtExpired(locationId string) bool {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	install, err := as.provider.FindLocation(locationId)
	if err != nil || install == nil {
		return true
	}
	res := locationJwtHasExpire(install)
	return res
}

func (as *ghlAuthServiceImpl) RefreshAgencyJwt(companyId string) error {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	install, err := as.provider.FindCompany(companyId)
	if err != nil {
		return err
	}
	if install.RefreshToken == nil {
		return fmt.Errorf("company has no refresh token: %s", companyId)
	}

	newInst, err := as.refreshAgencyToken(companyId, install)
	if err != nil {
		return fmt.Errorf("failed to refresh agency token: %w", err)
	}

	err = as.provider.SaveCompany(newInst)
	if err != nil {
		return fmt.Errorf("failed to save new agency token: %w", err)
	}
	return nil
}

func (as *ghlAuthServiceImpl) RefreshLocationJwt(locationId string) error {
	install, err := as.provider.FindLocation(locationId)
	if err != nil {
		return err
	}
	if install.InstallType == ldspec.GHLInstallTypeLocation {
		return as.refreshLocationJwtWithLocationToken(install)
	}
	return as.refreshLocationJwtWithAgencyToken(install)
}

func (as *ghlAuthServiceImpl) refreshLocationJwtWithAgencyToken(install *ldspec.GHLLocation) error {
	if as.AgencyJwtExpired(install.CompanyId) {
		err := as.RefreshAgencyJwt(install.CompanyId)
		if err != nil {
			return fmt.Errorf("failed to refresh agency jwt: %w", err)
		}
	}

	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	result, err := as.getLocationAccessFromGHL(install)
	if err != nil {
		return fmt.Errorf("failed to get location access: %w", err)
	}
	err = as.provider.SaveLocation(result)
	if err != nil {
		return fmt.Errorf("failed to save location access: %w", err)
	}
	return nil
}

func (as *ghlAuthServiceImpl) refreshLocationJwtWithLocationToken(install *ldspec.GHLLocation) error {
	as.appInstalledMu.Lock()
	defer as.appInstalledMu.Unlock()

	if install.RefreshToken == nil {
		return fmt.Errorf("location has no refresh token: %s", install.LocationId)
	}

	newInst, err := as.refreshLocationToken(install.LocationId, install)
	if err != nil {
		return fmt.Errorf("failed to refresh agency token: %w", err)
	}

	err = as.provider.SaveLocation(newInst)
	if err != nil {
		return fmt.Errorf("failed to save new agency token: %w", err)
	}
	return nil
}

func (as *ghlAuthServiceImpl) AgencyJwt(companyId string) string {
	install, err := as.provider.FindCompany(companyId)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to find company %s: %v", companyId, err), "module", "impl/back/ghl/auth")
		return ""
	}
	if install.AccessToken == nil {
		slog.Error(fmt.Sprintf("company %s has no access token", companyId), "module", "impl/back/ghl/auth")
		return ""
	}
	return *install.AccessToken
}

func (as *ghlAuthServiceImpl) LocationJwt(locationId string) string {
	install, err := as.provider.FindLocation(locationId)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to find location %s: %v", locationId, err), "module", "impl/back/ghl/auth")
		return ""
	}
	if install.AccessToken == nil {
		slog.Error(fmt.Sprintf("location %s has no access token", locationId), "module", "impl/back/ghl/auth")
		return ""
	}
	return *install.AccessToken
}

func (as *ghlAuthServiceImpl) locationAppInstall(code string, auth *oauth.GetAccessCodeSuccessfulResponseDto) (*ldspec.GHLInstallResponse, error) {
	location := toGHLLocation(auth, code)
	location, err := as.provider.SaveLocationAppInstall(code, location)
	if err != nil {
		return nil, fmt.Errorf("failed to save app install: %w", err)
	}

	return &ldspec.GHLInstallResponse{
		Location:    location,
		Company:     nil,
		InstallType: ldspec.GHLInstallTypeLocation,
	}, nil
}

func (as *ghlAuthServiceImpl) companyAppInstall(code string, auth *oauth.GetAccessCodeSuccessfulResponseDto) (*ldspec.GHLInstallResponse, error) {
	company := toGHLCompany(auth, code)
	company, err := as.provider.SaveCompanyAppInstall(code, company)
	if err != nil {
		return nil, fmt.Errorf("failed to save app install: %w", err)
	}
	slog.Info(fmt.Sprintf("app install saved, updating locations: company ID: %s", company.CompanyId), "module", "impl/back/ghl/auth")
	err = as.updateLocations(company)
	if err != nil {
		return nil, fmt.Errorf("failed to update locations: %w", err)
	}
	return &ldspec.GHLInstallResponse{
		Location:    nil,
		Company:     company,
		InstallType: ldspec.GHLInstallTypeCompany,
	}, nil
}

func (as *ghlAuthServiceImpl) refreshAgencyToken(companyId string, prev *ldspec.GHLCompany) (*ldspec.GHLCompany, error) {
	slog.Info(fmt.Sprintf("refreshing agency token for company %s", companyId), "module", "impl/back/ghl")
	var resp *oauth.GetAccessCodeSuccessfulResponseDto
	var err error
	resp, err = as.ghlClient.RefreshToken(companyId, *prev.RefreshToken, oauth.Company)
	if err != nil {
		return nil, err
	}
	slog.Info(fmt.Sprintf("new refresh agency token received length: %d", len(*resp.RefreshToken)), "module", "impl/back/ghl")
	ai := toGHLCompany(resp, "")
	if ai == nil {
		return nil, fmt.Errorf("refreshed agency token of company %s has no company id", companyId)
	}
	// the install code is kept as it was, nil when the company has none
	ai.InstallAuthCode = prev.InstallAuthCode
	return ai, nil
}

func (as *ghlAuthServiceImpl) refreshLocationToken(locationId string, prev *ldspec.GHLLocation) (*ldspec.GHLLocation, error) {
	slog.Info(fmt.Sprintf("refreshing agency token for location %s", locationId), "module", "impl/back/ghl")
	var resp *oauth.GetAccessCodeSuccessfulResponseDto
	var err error
	resp, err = as.ghlClient.RefreshToken(locationId, *prev.RefreshToken, oauth.Location)
	if err != nil {
		return nil, err
	}
	slog.Info(fmt.Sprintf("new refresh location token received length: %d", len(*resp.RefreshToken)), "module", "impl/back/ghl")
	ai := toGHLLocation(resp, "")
	if ai == nil {
		return nil, fmt.Errorf("refreshed location token of location %s has no company id", locationId)
	}
	// the install code is kept as it was, nil when the location has none
	ai.InstallAuthCode = prev.InstallAuthCode
	return ai, nil
}

func (as *ghlAuthServiceImpl) updateLocations(inst *ldspec.GHLCompany) error {
	result := make([]*ldspec.GHLLocation, 0)

	locations, err := as.ghlClient.GetInstalledLocations(inst.CompanyId)
	if err != nil {
		return fmt.Errorf("failed to get installed locations: %w", err)
	}
	if locations == nil || locations.Locations == nil {
		return fmt.Errorf("no installed locations returned for company ID: %s", inst.CompanyId)
	}

	for _, location := range *locations.Locations {
		if location.IsInstalled != nil && *location.IsInstalled {
			result = append(result, installedToGHLLocation(location, inst))
		}
	}

	if len(result) == 0 {
		return fmt.Errorf("no installed locations found for company ID: %s", inst.CompanyId)
	}

	for _, res := range result {
		err = as.provider.SaveLocation(res)
		if err != nil {
			slog.Error(fmt.Sprintf("failed to save location: %v", err), "module", "impl/back/ghl/auth")
		}
	}
	return nil
}

func (as *ghlAuthServiceImpl) getLocationAccessFromGHL(prev *ldspec.GHLLocation) (*ldspec.GHLLocation, error) {
	slog.Info(fmt.Sprintf("getting location token for location ID: %s, company ID: %s", prev.LocationId, prev.CompanyId), "module", "impl/back/ghl")
	body := oauth.GetLocationAccessTokenFormdataRequestBody{
		LocationId: prev.LocationId,
		CompanyId:  prev.CompanyId,
	}
	result, err := as.ghlClient.GetLocationToken(body)
	if err != nil {
		return nil, fmt.Errorf("failed to get location token: %w", err)
	}
	ans := accessToGHLLocation(result, prev)
	return ans, nil
}

func toGHLCompany(auth *oauth.GetAccessCodeSuccessfulResponseDto, authCode string) *ldspec.GHLCompany {
	if auth.CompanyId == nil {
		return nil
	}
	return &ldspec.GHLCompany{
		AccessToken:     auth.AccessToken,
		RefreshToken:    auth.RefreshToken,
		ExpiresIn:       toInt64(auth.ExpiresIn),
		CreatedAt:       time.Now(),
		Name:            "",
		CompanyId:       *auth.CompanyId,
		UserId:          &auth.UserId,
		InstallAuthCode: ldutils.Ptr(authCode),
	}
}

func toGHLLocation(auth *oauth.GetAccessCodeSuccessfulResponseDto, authCode string) *ldspec.GHLLocation {
	if auth.CompanyId == nil {
		return nil
	}
	return &ldspec.GHLLocation{
		AccessToken:     auth.AccessToken,
		RefreshToken:    auth.RefreshToken,
		ExpiresIn:       toInt64(auth.ExpiresIn),
		CreatedAt:       time.Now(),
		Name:            "",
		LocationId:      *auth.LocationId,
		CompanyId:       *auth.CompanyId,
		UserId:          &auth.UserId,
		InstallAuthCode: ldutils.Ptr(authCode),
		InstallType:     ldspec.DbGHLInstallTypeLocation,
	}
}

func companyJwtHasExpire(company *ldspec.GHLCompany) bool {
	if company.AccessToken == nil {
		return true
	}
	if company.ExpiresIn != nil {
		seconds := *company.ExpiresIn
		expTime := company.CreatedAt.Add(time.Duration(seconds) * time.Second).Add(-6 * time.Hour)
		if time.Now().After(expTime) {
			return true
		}
	}
	return false
}

func locationJwtHasExpire(location *ldspec.GHLLocation) bool {
	if location.AccessToken == nil {
		return true
	}
	if location.ExpiresIn != nil {
		seconds := *location.ExpiresIn
		expTime := location.CreatedAt.Add(time.Duration(seconds) * time.Second).Add(-6 * time.Hour)
		last2Hours := time.Now()
		if last2Hours.After(expTime) {
			return true
		}
	}
	return false
}

func installedToGHLLocation(location oauth.InstalledLocationSchema, company *ldspec.GHLCompany) *ldspec.GHLLocation {
	return &ldspec.GHLLocation{
		CompanyId:       company.CompanyId,
		LocationId:      location.UnderscoreId,
		Name:            location.Name,
		AccessToken:     nil,
		RefreshToken:    nil,
		InstallType:     ldspec.GHLInstallTypeCompany,
		UserId:          company.UserId,
		InstallAuthCode: nil,
		ExpiresIn:       nil,
		CreatedAt:       time.Time{},
	}
}

// accessToGHLLocation is the location with the token got from the agency
// token; that token has no refresh token, a new one is got from the agency
// token again when it expires.
func accessToGHLLocation(location *oauth.GetLocationAccessTokenSuccessfulResponseDto, prev *ldspec.GHLLocation) *ldspec.GHLLocation {
	locationId := prev.LocationId
	if location.LocationId != nil && *location.LocationId != "" {
		locationId = *location.LocationId
	}
	userId := prev.UserId
	if location.UserId != "" {
		userId = ldutils.Ptr(location.UserId)
	}
	return &ldspec.GHLLocation{
		CompanyId:       prev.CompanyId,
		LocationId:      locationId,
		Name:            prev.Name,
		AccessToken:     location.AccessToken,
		RefreshToken:    nil,
		InstallType:     ldspec.GHLInstallTypeCompany,
		UserId:          userId,
		InstallAuthCode: prev.InstallAuthCode,
		ExpiresIn:       toInt64(location.ExpiresIn),
		CreatedAt:       time.Now(),
	}
}

func toInt64(in *float32) *int64 {
	if in == nil {
		return nil
	}
	res := int64(*in)
	return &res
}
