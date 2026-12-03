package ldtenant

import (
	"errors"
	"fmt"
	tenantQuery "ld-backend/internal/impl/back/db/tenant/query"
	"ld-backend/internal/spec"
	"log/slog"
	"sync"

	"gorm.io/gorm"
)

type tenantsManager struct {
	core            ldspec.CoreRepo
	tenantDbManager *tenantDbManager
	// mu guards tenantsMap and locks; it is not held while connecting, so a
	// tenant being created does not hold up the others.
	mu         sync.RWMutex
	tenantsMap map[string]ldspec.TenantRepo
	// locks lets one call at a time connect each location, so the calls
	// arriving together for a new tenant do not create it more than once.
	locks map[string]*sync.Mutex
}

func NewTenantsManager(core ldspec.CoreRepo, config ldspec.DBConfig) ldspec.TenantsManager {
	return &tenantsManager{
		core:            core,
		tenantDbManager: newTenantDbManager(core, config),
		tenantsMap:      map[string]ldspec.TenantRepo{},
		locks:           map[string]*sync.Mutex{},
	}
}

func (t *tenantsManager) FindOrCreateTenant(locationId string) (ldspec.TenantRepo, error) {
	if tenant, ok := t.cached(locationId); ok {
		return tenant, nil
	}
	defer t.lockLocation(locationId)()
	if tenant, ok := t.cached(locationId); ok {
		return tenant, nil
	}
	db, err := t.tenantDbManager.findOrCreate(locationId)
	if err != nil {
		return nil, err
	}
	if db != nil {
		return t.cache(locationId, db), nil
	}
	return nil, nil
}

func (t *tenantsManager) GetTenant(locationId string) (ldspec.TenantRepo, error) {
	if tenant, ok := t.cached(locationId); ok {
		return tenant, nil
	}
	defer t.lockLocation(locationId)()
	if tenant, ok := t.cached(locationId); ok {
		return tenant, nil
	}
	db, err := t.tenantDbManager.find(locationId)
	if err != nil {
		return nil, err
	}
	if db != nil {
		return t.cache(locationId, db), nil
	}
	return nil, errors.New("tenant not found")
}

func (t *tenantsManager) FindAllTenants() ([]string, error) {
	locations, err := t.core.FindAllLocations()
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(locations))
	for _, location := range locations {
		result = append(result, location.LocationId)
	}
	return result, nil
}

func (t *tenantsManager) VerifyTenantsHealth() error {
	tenants, err := t.FindAllTenants()
	if err != nil {
		return err
	}
	slog.Info(fmt.Sprintf("verifying health for %d tenants", len(tenants)))
	wg := sync.WaitGroup{}
	errChan := make(chan error, len(tenants))
	for _, tenantId := range tenants {
		wg.Add(1)
		go func() {
			slog.Info("Verifying health for tenant " + tenantId)
			_, err := t.FindOrCreateTenant(tenantId)
			if err != nil {
				errChan <- err
			}
			wg.Done()
		}()
	}
	wg.Wait()
	slog.Info("all tenants verified")
	select {
	case err := <-errChan:
		return err
	default:
	}
	return nil
}

func (t *tenantsManager) cached(locationId string) (ldspec.TenantRepo, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	tenant, ok := t.tenantsMap[locationId]
	return tenant, ok
}

// cache keeps the repo of the tenant connected to the database.
func (t *tenantsManager) cache(locationId string, db *gorm.DB) ldspec.TenantRepo {
	t.mu.Lock()
	defer t.mu.Unlock()
	tenant := newTenantsRepo(db, tenantQuery.Use(db))
	t.tenantsMap[locationId] = tenant
	return tenant
}

// lockLocation waits until no other call is connecting the location, and
// returns the function releasing it.
func (t *tenantsManager) lockLocation(locationId string) func() {
	t.mu.Lock()
	lock, ok := t.locks[locationId]
	if !ok {
		lock = &sync.Mutex{}
		t.locks[locationId] = lock
	}
	t.mu.Unlock()
	lock.Lock()
	return lock.Unlock
}
