package ldtenant

import (
	"ld-backend/internal/impl/back/db/conn"
	tenantQuery "ld-backend/internal/impl/back/db/tenant/query"
	"ld-backend/internal/spec"

	"gorm.io/gorm"
)

type tenantsRepoImpl struct {
	db       *gorm.DB
	tenantDb *tenantQuery.Query
	// didStats updates the call stats of the DIDs in the background.
	didStats *statsQueue
	// contactStats updates the call stats of the contacts in the background.
	contactStats *statsQueue
}

func newTenantsRepo(db *gorm.DB, tenantDb *tenantQuery.Query) ldspec.TenantRepo {
	repo := &tenantsRepoImpl{
		db:       db,
		tenantDb: tenantDb,
	}
	repo.didStats = newStatsQueue("did call stats", didStatsQueueSize, repo.updateDidCallStats)
	repo.didStats.start()
	repo.contactStats = newStatsQueue("contact call stats", contactStatsQueueSize, repo.updateContactCallStats)
	repo.contactStats.start()
	return repo
}

// transaction runs fn in a transaction with the queries bound to it, trying
// again when it conflicts with another; fn may run more than once.
func (c *tenantsRepoImpl) transaction(fn func(tq *tenantQuery.Query) error) error {
	return ldconn.Transaction(c.db, func(tx *gorm.DB) error {
		return fn(tenantQuery.Use(tx))
	})
}
