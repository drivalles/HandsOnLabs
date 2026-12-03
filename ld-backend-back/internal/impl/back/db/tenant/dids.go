package ldtenant

import (
	"errors"
	"fmt"
	tenantQuery "ld-backend/internal/impl/back/db/tenant/query"
	lddata "ld-backend/internal/impl/core/data"
	"ld-backend/internal/spec"
	"log/slog"
	"time"

	"gorm.io/gen/field"
	"gorm.io/gorm"
)

// UpdateDidCallStats queues the update of the call stats of the DID, done in
// the background; a DID already queued is not queued again.
func (m *tenantsRepoImpl) UpdateDidCallStats(phoneNumber string) {
	if phoneNumber == "" {
		return
	}
	m.didStats.enqueue(phoneNumber)
}

// updateDidCallStats recounts the calls of the DID in the last 10 days and
// sets its last call.
func (m *tenantsRepoImpl) updateDidCallStats(phoneNumber string) {

	tq := m.tenantDb
	count, err := tq.DbCall.
		Where(tq.DbCall.DidNumber.Eq(phoneNumber), tq.DbCall.DateTime.Gt(time.Now().Add(-10*24*time.Hour))).
		Count()
	if err != nil {
		slog.Error(fmt.Sprintf("failed to count calls for phone number %s: %v", phoneNumber, err), "module", "impl/back/db/tenant")
		return
	}

	lastCall, err := tq.DbCall.
		Where(tq.DbCall.DidNumber.Eq(phoneNumber)).Order(tq.DbCall.DateTime.Desc()).
		Limit(1).
		First()
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error(fmt.Sprintf("failed to get last call for phone number %s: %v", phoneNumber, err), "module", "impl/back/db/tenant")
		}
	}

	updates := []field.AssignExpr{tq.DbDid.NumberOfCalls.Value(int16(count))}
	if lastCall != nil {
		updates = append(updates, tq.DbDid.LastCallId.Value(lastCall.ID))
	}
	// the update runs in a transaction to retry it when it conflicts with
	// another update of the did
	var rows int64
	err = m.transaction(func(tq *tenantQuery.Query) error {
		result, err := tq.DbDid.Where(tq.DbDid.DidNumber.Eq(phoneNumber)).UpdateSimple(updates...)
		rows = result.RowsAffected
		return err
	})
	if err != nil {
		slog.Error(fmt.Sprintf("error updating did %s call stats: %v", phoneNumber, err), "module", "impl/back/db/tenant")
		return
	}
	if rows == 0 {
		slog.Error(fmt.Sprintf("error updating did %s call stats: did not found", phoneNumber), "module", "impl/back/db/tenant")
	}
}

func (c *tenantsRepoImpl) FindOrCreateDid(from *string, enabled bool) (*ldspec.DbDid, error) {
	if from == nil {
		return nil, fmt.Errorf("nil from number")
	}

	number, err := lddata.ValidatePhoneNumber(*from)
	if number == "" || err != nil {
		slog.Warn(fmt.Sprintf("Skipping DID %s, too long or invalid", *from))
		return nil, fmt.Errorf("invalid did number %s", *from)
	}

	var dbDid *ldspec.DbDid
	err = c.transaction(func(tq *tenantQuery.Query) error {
		var err error
		dbDid, err = tq.DbDid.
			Preload(tq.DbDid.Group, tq.DbDid.Group.User).
			Where(tq.DbDid.DidNumber.Eq(number)).
			First()
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("error getting did for number %s: %w", *from, err)
		}
		dbDid = &ldspec.DbDid{
			DidNumber: number,
			Enabled:   &enabled,
		}
		if err = tq.DbDid.Save(dbDid); err != nil {
			return fmt.Errorf("error saving did for number %s: %w", *from, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return dbDid, nil
}

// FindEnabledDids returns the DIDs that can be used to dial, with their
// group.
func (c *tenantsRepoImpl) FindEnabledDids() ([]*ldspec.DbDid, error) {
	d := c.tenantDb.DbDid
	return d.
		Preload(d.Group, d.Group.User).
		Where(d.Enabled.Eq(true)).
		Find()
}

// FindAllDids returns all the DIDs, with their group.
func (c *tenantsRepoImpl) FindAllDids() ([]*ldspec.DbDid, error) {
	d := c.tenantDb.DbDid
	return d.
		Preload(d.Group, d.Group.User).
		Find()
}

// FindDid finds the DID by its number, with its group.
func (c *tenantsRepoImpl) FindDid(number string) (*ldspec.DbDid, error) {
	d := c.tenantDb.DbDid
	return d.
		Preload(d.Group, d.Group.User).
		Where(d.DidNumber.Eq(number)).
		First()
}

// SetDidGroup updates only the group column, so it does not overwrite the
// lock the dialers may be setting at the same time.
func (c *tenantsRepoImpl) SetDidGroup(number string, groupId *uint) (bool, error) {
	validated, err := lddata.ValidatePhoneNumber(number)
	if err != nil {
		return false, fmt.Errorf("invalid did number %s: %w", number, err)
	}
	updated := false
	err = c.transaction(func(tq *tenantQuery.Query) error {
		group := tq.DbDid.GroupId.Null()
		if groupId != nil {
			// the group is checked in the transaction, so it is not deleted
			// before the did is in it
			if _, err := tq.DbDidGroup.Where(tq.DbDidGroup.ID.Eq(*groupId)).First(); err != nil {
				return fmt.Errorf("error finding did group %d: %w", *groupId, err)
			}
			group = tq.DbDid.GroupId.Value(*groupId)
		}
		info, err := tq.DbDid.
			Where(tq.DbDid.DidNumber.Eq(validated)).
			UpdateSimple(group)
		if err != nil {
			return fmt.Errorf("error updating did %s: %w", number, err)
		}
		updated = info.RowsAffected == 1
		return nil
	})
	return updated, err
}

// SetDidEnabled updates only the enabled column, so it does not overwrite
// the lock the dialers may be setting at the same time.
func (c *tenantsRepoImpl) SetDidEnabled(number string, enabled bool) (bool, error) {
	validated, err := lddata.ValidatePhoneNumber(number)
	if err != nil {
		return false, fmt.Errorf("invalid did number %s: %w", number, err)
	}
	updated := false
	err = c.transaction(func(tq *tenantQuery.Query) error {
		info, err := tq.DbDid.
			Where(tq.DbDid.DidNumber.Eq(validated)).
			UpdateSimple(tq.DbDid.Enabled.Value(enabled))
		if err != nil {
			return fmt.Errorf("error updating did %s: %w", number, err)
		}
		updated = info.RowsAffected == 1
		return nil
	})
	return updated, err
}

func (il *tenantsRepoImpl) SaveDid(did *ldspec.DbDid) error {
	if err := validateDid(did); err != nil {
		return err
	}
	return il.transaction(func(tq *tenantQuery.Query) error {
		return tq.DbDid.Save(did)
	})
}

// LockDid releases the lock of the did when it is older than 10 minutes and
// locks it, both in the same transaction.
func (il *tenantsRepoImpl) LockDid(number string, lockId string, nodeId string, userId uint) (bool, error) {
	locked := false
	err := il.transaction(func(tq *tenantQuery.Query) error {
		_, err := tq.DbDid.
			Where(tq.DbDid.DidNumber.Eq(number)).
			Where(tq.DbDid.Or(tq.DbDid.LockTs.IsNotNull(), tq.DbDid.LockTs.Lt(time.Now().Add(-10*time.Minute)))).
			UpdateSimple(tq.DbDid.LockSessionId.Null(), tq.DbDid.LockNodeId.Null(), tq.DbDid.LockTs.Null())
		if err != nil {
			return err
		}

		simple, err := tq.DbDid.
			Where(tq.DbDid.DidNumber.Eq(number)).
			Where(tq.DbDid.LockSessionId.IsNull()).
			UpdateSimple(tq.DbDid.LockSessionId.Value(lockId),
				tq.DbDid.LockNodeId.Value(nodeId),
				tq.DbDid.LockTs.Value(time.Now()),
				tq.DbDid.LockUserId.Value(userId))
		if err != nil {
			return err
		}
		locked = simple.RowsAffected == 1
		return nil
	})
	if err != nil {
		return false, err
	}
	return locked, nil
}

func (il *tenantsRepoImpl) UnlockDid(number string, lockId string) (bool, error) {
	unlocked := false
	err := il.transaction(func(tq *tenantQuery.Query) error {
		simple, err := tq.DbDid.
			Where(tq.DbDid.DidNumber.Eq(number)).
			Where(tq.DbDid.LockSessionId.Eq(lockId)).
			UpdateSimple(tq.DbDid.LockSessionId.Null(), tq.DbDid.LockNodeId.Null(), tq.DbDid.LockTs.Null(), tq.DbDid.LockUserId.Null(), tq.DbDid.LastUsed.Value(time.Now()))
		if err != nil {
			return err
		}
		unlocked = simple.RowsAffected == 1
		return nil
	})
	if err != nil {
		return false, err
	}
	return unlocked, nil
}

// FindDidHealthReports returns the health reports of the DID, the newest
// first.
func (c *tenantsRepoImpl) FindDidHealthReports(didId uint) ([]*ldspec.DbDidHealthReport, error) {
	tq := c.tenantDb
	return tq.DbDidHealthReport.
		Where(tq.DbDidHealthReport.DidId.Eq(didId)).
		Order(tq.DbDidHealthReport.CreatedAt.Desc(), tq.DbDidHealthReport.ID.Desc()).
		Find()
}

func (c *tenantsRepoImpl) SaveDidHealthReport(report *ldspec.DbDidHealthReport) error {
	if err := validateDidHealthReport(report); err != nil {
		return err
	}
	return c.transaction(func(tq *tenantQuery.Query) error {
		return tq.DbDidHealthReport.Save(report)
	})
}
