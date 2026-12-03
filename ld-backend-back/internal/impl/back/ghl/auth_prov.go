package ldghl

import (
	"errors"
	"ld-backend/internal/spec"
	"sort"
	"sync"
	"time"

	"gorm.io/gorm"
)

// mockAuthProviderImpl keeps the GHL companies and locations in memory, for
// the tests, as the provider on the core database does: a save updates the
// record with the same id, an authorization code is used once, and a record
// not saved is gorm.ErrRecordNotFound. It keeps and returns copies, and it is
// safe for concurrent use.
type mockAuthProviderImpl struct {
	mu        sync.RWMutex
	companies map[string]*ldspec.GHLCompany
	locations map[string]*ldspec.GHLLocation
}

// NewMockAuthProvider is an empty provider keeping the GHL companies and
// locations in memory.
func NewMockAuthProvider() ldspec.GHLAuthProvider {
	return &mockAuthProviderImpl{
		companies: make(map[string]*ldspec.GHLCompany),
		locations: make(map[string]*ldspec.GHLLocation),
	}
}

// FindCompanies returns all the companies, by company id.
func (ap *mockAuthProviderImpl) FindCompanies() ([]*ldspec.GHLCompany, error) {
	ap.mu.RLock()
	defer ap.mu.RUnlock()
	result := make([]*ldspec.GHLCompany, 0, len(ap.companies))
	for _, company := range ap.companies {
		result = append(result, copyCompany(company))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CompanyId < result[j].CompanyId })
	return result, nil
}

// FindCompany returns the company with the id.
func (ap *mockAuthProviderImpl) FindCompany(companyId string) (*ldspec.GHLCompany, error) {
	ap.mu.RLock()
	defer ap.mu.RUnlock()
	company, ok := ap.companies[companyId]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return copyCompany(company), nil
}

// SaveCompanyAppInstall saves the company with the authorization code; the
// company already saved with the code is returned unchanged.
func (ap *mockAuthProviderImpl) SaveCompanyAppInstall(authCode string, company *ldspec.GHLCompany) (*ldspec.GHLCompany, error) {
	if authCode == "" {
		return nil, errors.New("authorization code is empty")
	}
	if company == nil {
		return nil, errors.New("company is nil")
	}
	ap.mu.Lock()
	defer ap.mu.Unlock()
	for _, saved := range ap.companies {
		if saved.InstallAuthCode != nil && *saved.InstallAuthCode == authCode {
			return copyCompany(saved), nil
		}
	}
	saved := copyCompany(company)
	saved.InstallAuthCode = &authCode
	ap.saveCompany(saved)
	return copyCompany(saved), nil
}

// SaveCompany saves the company, replacing the one with the same id.
func (ap *mockAuthProviderImpl) SaveCompany(company *ldspec.GHLCompany) error {
	if company == nil {
		return errors.New("company is nil")
	}
	ap.mu.Lock()
	defer ap.mu.Unlock()
	ap.saveCompany(copyCompany(company))
	return nil
}

// saveCompany keeps the company; it is created now when it has no date, as
// the token expiration counts from it.
func (ap *mockAuthProviderImpl) saveCompany(company *ldspec.GHLCompany) {
	if company.CreatedAt.IsZero() {
		company.CreatedAt = time.Now()
	}
	ap.companies[company.CompanyId] = company
}

// FindLocations returns the locations of the company, by location id.
func (ap *mockAuthProviderImpl) FindLocations(companyId string) ([]*ldspec.GHLLocation, error) {
	ap.mu.RLock()
	defer ap.mu.RUnlock()
	result := make([]*ldspec.GHLLocation, 0)
	for _, location := range ap.locations {
		if location.CompanyId == companyId {
			result = append(result, copyLocation(location))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].LocationId < result[j].LocationId })
	return result, nil
}

// FindLocation returns the location with the id.
func (ap *mockAuthProviderImpl) FindLocation(locationId string) (*ldspec.GHLLocation, error) {
	ap.mu.RLock()
	defer ap.mu.RUnlock()
	location, ok := ap.locations[locationId]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return copyLocation(location), nil
}

// SaveLocation saves the location, replacing the one with the same id.
func (ap *mockAuthProviderImpl) SaveLocation(location *ldspec.GHLLocation) error {
	if location == nil {
		return errors.New("location is nil")
	}
	ap.mu.Lock()
	defer ap.mu.Unlock()
	ap.saveLocation(copyLocation(location))
	return nil
}

// SaveLocationAppInstall saves the location with the authorization code; the
// location already saved with the code is returned unchanged.
func (ap *mockAuthProviderImpl) SaveLocationAppInstall(authCode string, location *ldspec.GHLLocation) (*ldspec.GHLLocation, error) {
	if authCode == "" {
		return nil, errors.New("authorization code is empty")
	}
	if location == nil {
		return nil, errors.New("location is nil")
	}
	ap.mu.Lock()
	defer ap.mu.Unlock()
	for _, saved := range ap.locations {
		if saved.InstallAuthCode != nil && *saved.InstallAuthCode == authCode {
			return copyLocation(saved), nil
		}
	}
	saved := copyLocation(location)
	saved.InstallAuthCode = &authCode
	ap.saveLocation(saved)
	return copyLocation(saved), nil
}

// saveLocation keeps the location; it is created now when it has no date, as
// the token expiration counts from it.
func (ap *mockAuthProviderImpl) saveLocation(location *ldspec.GHLLocation) {
	if location.CreatedAt.IsZero() {
		location.CreatedAt = time.Now()
	}
	ap.locations[location.LocationId] = location
}

func copyCompany(company *ldspec.GHLCompany) *ldspec.GHLCompany {
	result := *company
	result.InstallAuthCode = copyPtr(company.InstallAuthCode)
	result.AccessToken = copyPtr(company.AccessToken)
	result.RefreshToken = copyPtr(company.RefreshToken)
	result.UserId = copyPtr(company.UserId)
	result.ExpiresIn = copyPtr(company.ExpiresIn)
	return &result
}

func copyLocation(location *ldspec.GHLLocation) *ldspec.GHLLocation {
	result := *location
	result.InstallAuthCode = copyPtr(location.InstallAuthCode)
	result.AccessToken = copyPtr(location.AccessToken)
	result.RefreshToken = copyPtr(location.RefreshToken)
	result.UserId = copyPtr(location.UserId)
	result.ExpiresIn = copyPtr(location.ExpiresIn)
	return &result
}

func copyPtr[T any](value *T) *T {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}
