package ldtenant

import (
	"fmt"
	tenantQuery "ld-backend/internal/impl/back/db/tenant/query"
	"ld-backend/internal/spec"
	"strings"

	"gorm.io/gorm"
)

// FindDidGroups returns all the DID groups with their user, by name.
func (c *tenantsRepoImpl) FindDidGroups() ([]*ldspec.DbDidGroup, error) {
	g := c.tenantDb.DbDidGroup
	return g.
		Preload(g.User).
		Order(g.Name, g.ID).
		Find()
}

// FindDidGroup finds the DID group by its id, with its user.
func (c *tenantsRepoImpl) FindDidGroup(id uint) (*ldspec.DbDidGroup, error) {
	g := c.tenantDb.DbDidGroup
	return g.
		Preload(g.User).
		Where(g.ID.Eq(id)).
		First()
}

// SaveDidGroup creates or updates the name and user of the DID group; the
// name is trimmed and must not be the one of another group, ignoring case.
func (c *tenantsRepoImpl) SaveDidGroup(group *ldspec.DbDidGroup) error {
	if err := validateDidGroup(group); err != nil {
		return err
	}
	group.Name = strings.TrimSpace(group.Name)
	// isNew is decided before the transaction: Create sets the ID even when
	// the commit fails, and a retry must create the group again.
	isNew := group.ID == 0
	return c.transaction(func(q *tenantQuery.Query) error {
		if group.UserId != nil {
			// the user is checked in the transaction, as not every database
			// enforces the foreign key
			if _, err := q.DbUser.Where(q.DbUser.ID.Eq(*group.UserId)).First(); err != nil {
				return fmt.Errorf("error finding did group user %d: %w", *group.UserId, err)
			}
		}
		tq := q.DbDidGroup
		// the name is checked in the transaction: cockroachdb, serializable,
		// retries one of two groups saved at the same time with the same
		// name, but postgres, read committed, can save both
		sameName := tq.Where(tq.Name.Lower().Eq(strings.ToLower(group.Name)))
		if !isNew {
			sameName = sameName.Where(tq.ID.Neq(group.ID))
		}
		count, err := sameName.Count()
		if err != nil {
			return fmt.Errorf("error finding did groups named %q: %w", group.Name, err)
		}
		if count > 0 {
			return ldspec.ErrDidGroupExists
		}
		if isNew {
			group.ID = 0
			return tq.Omit(tq.User.Field()).Create(group)
		}
		// Select updates the user to nil as well, which Updates skips
		info, err := tq.
			Select(tq.Name, tq.UserId).
			Where(tq.ID.Eq(group.ID)).
			Updates(group)
		if err != nil {
			return err
		}
		if info.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

// DeleteDidGroup deletes the DID group and removes its DIDs from it in the
// same transaction, so no DID is left in a deleted group.
func (c *tenantsRepoImpl) DeleteDidGroup(id uint) error {
	return c.transaction(func(q *tenantQuery.Query) error {
		if _, err := q.DbDid.Where(q.DbDid.GroupId.Eq(id)).UpdateSimple(q.DbDid.GroupId.Null()); err != nil {
			return fmt.Errorf("error removing the dids from group %d: %w", id, err)
		}
		info, err := q.DbDidGroup.Where(q.DbDidGroup.ID.Eq(id)).Delete()
		if err != nil {
			return fmt.Errorf("error deleting did group %d: %w", id, err)
		}
		if info.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}
