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

func (c *tenantsRepoImpl) FindContactByGHLId(ghlId string) (*ldspec.DbContact, error) {
	tq := c.tenantDb
	return tq.DbContact.
		Where(tq.DbContact.GHLId.Eq(ghlId)).
		First()
}

func (c *tenantsRepoImpl) FindContactById(id uint) (*ldspec.DbContact, error) {
	tq := c.tenantDb
	return tq.DbContact.
		Where(tq.DbContact.ID.Eq(id)).
		First()
}

// FindContactByPhoneNumber finds the newest contact with the phone number; the
// numbers are stored as GHL sends them, so the US formats +1XXXXXXXXXX,
// 1XXXXXXXXXX and XXXXXXXXXX are matched.
func (c *tenantsRepoImpl) FindContactByPhoneNumber(phoneNumber string) (*ldspec.DbContact, error) {
	number, err := lddata.ValidatePhoneNumber(phoneNumber)
	if err != nil {
		return nil, err
	}
	tq := c.tenantDb
	return tq.DbContact.
		Where(tq.DbContact.PhoneNumber.In("+"+number, number, number[1:])).
		Order(tq.DbContact.ID.Desc()).
		First()
}

type ContactsNoCalls struct {
	Id            uint
	NumberOfCalls int16
}

func (c *tenantsRepoImpl) UpdateContactsNoCalls() {
	tq := c.tenantDb
	result := []ContactsNoCalls{}
	err := tq.DbContact.
		Select(tq.DbContact.ID, tq.DbCall.ID.Count().As("number_of_calls")).
		LeftJoin(tq.DbCall, tq.DbCall.ContactId.EqCol(tq.DbContact.ID)).
		Group(tq.DbContact.ID).
		Scan(&result)
	if err != nil {
		slog.Error(fmt.Sprintf("error counting calls per contact: %v", err))
		return
	}
	// a transaction per contact keeps each one short: a single one for all
	// the contacts conflicts with the dialers locking the contacts meanwhile,
	// and fails even after retrying
	for _, r := range result {
		err = c.transaction(func(tq *tenantQuery.Query) error {
			_, err := tq.DbContact.Where(tq.DbContact.ID.Eq(r.Id)).UpdateSimple(tq.DbContact.NumberOfCalls.Value(r.NumberOfCalls))
			return err
		})
		if err != nil {
			slog.Error(fmt.Sprintf("error updating calls of contact %d: %v", r.Id, err))
		}
	}
}

func (c *tenantsRepoImpl) FindContactTags(contactId uint) []string {
	tq := c.tenantDb
	tags, err := tq.DbContactTag.
		Where(tq.DbContactTag.ContactId.Eq(contactId)).
		Find()
	if err != nil {
		slog.Error(fmt.Sprintf("error getting tags for contact %d: %v", contactId, err))
		return nil
	}

	result := make([]string, 0, len(tags))
	for _, tag := range tags {
		result = append(result, tag.Tags)
	}
	return result
}

func (il *tenantsRepoImpl) ReleaseAllLocks(nodes ...string) {
	err := il.transaction(func(tq *tenantQuery.Query) error {
		_, err := tq.DbContact.
			Where(tq.DbContact.LockNodeId.In(nodes...)).
			UpdateSimple(tq.DbContact.LockSessionId.Null(), tq.DbContact.LockNodeId.Null(), tq.DbContact.LockTs.Null(), tq.DbContact.LockUserId.Null())
		if err != nil {
			return fmt.Errorf("error releasing contacts: %w", err)
		}

		_, err = tq.DbDid.
			Where(tq.DbDid.LockSessionId.In(nodes...)).
			UpdateSimple(tq.DbDid.LockSessionId.Null(), tq.DbDid.LockNodeId.Null(), tq.DbDid.LockTs.Null(), tq.DbDid.LockUserId.Null())
		if err != nil {
			return fmt.Errorf("error releasing dids: %w", err)
		}
		return nil
	})
	if err != nil {
		slog.Error(fmt.Sprintf("error releasing locks for node %v: %v", nodes, err))
	}
}

func (il *tenantsRepoImpl) LockMaintenance() {
	tq := il.tenantDb

	contacts, err := tq.DbContact.
		Preload(tq.DbContact.LastCall).
		Preload(tq.DbContact.LockUser).
		Where(tq.DbContact.LockTs.IsNotNull(), tq.DbContact.LockTs.Lt(time.Now().Add(-2*time.Hour))).
		Find()
	if err != nil {
		slog.Error(fmt.Sprintf("error getting contacts to unlock: %v", err))
		return
	}

	for _, contact := range contacts {
		if il.isCompleted(contact.LastCall) {
			slog.Info(fmt.Sprintf("unlocking contact %s that was locked for more than 2 hours", contact.PhoneNumber))
			err = il.transaction(func(tq *tenantQuery.Query) error {
				_, err := tq.DbContact.
					Where(tq.DbContact.ID.Eq(contact.ID)).
					UpdateSimple(tq.DbContact.LockSessionId.Null(), tq.DbContact.LockNodeId.Null(), tq.DbContact.LockTs.Null(), tq.DbContact.LockUserId.Null())
				return err
			})
			if err != nil {
				slog.Error(fmt.Sprintf("error unlocking contact %d: %v", contact.ID, err))
			}
		}
	}

	dids, err := tq.DbDid.
		Preload(tq.DbDid.LastCall).
		Preload(tq.DbDid.LockUser).
		Where(tq.DbDid.LockTs.IsNotNull(), tq.DbDid.LockTs.Lt(time.Now().Add(-2*time.Hour))).
		Find()
	if err != nil {
		slog.Error(fmt.Sprintf("error getting contacts to unlock: %v", err))
		return
	}

	for _, did := range dids {
		if il.isCompleted(did.LastCall) {
			slog.Info(fmt.Sprintf("unlocking did %s that was locked for more than 2 hours", did.DidNumber))
			err = il.transaction(func(tq *tenantQuery.Query) error {
				_, err := tq.DbDid.
					Where(tq.DbDid.ID.Eq(did.ID)).
					UpdateSimple(tq.DbDid.LockSessionId.Null(), tq.DbDid.LockNodeId.Null(), tq.DbDid.LockTs.Null(), tq.DbDid.LockUserId.Null())
				return err
			})
			if err != nil {
				slog.Error(fmt.Sprintf("error unlocking did %s: %v", did.DidNumber, err))
			}
		}
	}
}

func (il *tenantsRepoImpl) LockContact(contactId string, lockId string, nodeId string, userId uint) (bool, error) {
	locked := false
	err := il.transaction(func(tq *tenantQuery.Query) error {
		simple, err := tq.DbContact.
			Where(tq.DbContact.GHLId.Eq(contactId)).
			Where(tq.DbContact.Where(tq.DbContact.LockSessionId.IsNull()).Or(tq.DbContact.LockSessionId.Eq(lockId))).
			UpdateSimple(tq.DbContact.LockSessionId.Value(lockId),
				tq.DbContact.LockNodeId.Value(nodeId),
				tq.DbContact.LockTs.Value(time.Now()),
				tq.DbContact.LastCallAttemptTime.Value(time.Now()),
				tq.DbContact.LockUserId.Value(userId))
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

func (il *tenantsRepoImpl) UnlockContact(contactId string, lockId string) (bool, error) {
	unlocked := false
	err := il.transaction(func(tq *tenantQuery.Query) error {
		simple, err := tq.DbContact.
			Where(tq.DbContact.GHLId.Eq(contactId)).
			Where(tq.DbContact.LockSessionId.Eq(lockId)).
			UpdateSimple(tq.DbContact.LockSessionId.Null(), tq.DbContact.LockNodeId.Null(), tq.DbContact.LockTs.Null(), tq.DbContact.LockUserId.Null())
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

func (il *tenantsRepoImpl) ClearContactCallback(contactId string) error {
	return il.transaction(func(tq *tenantQuery.Query) error {
		_, err := tq.DbContact.
			Where(tq.DbContact.GHLId.Eq(contactId), tq.DbContact.CallbackTime.IsNotNull()).
			UpdateSimple(tq.DbContact.CallbackTime.Null(), tq.DbContact.CallbackUserId.Null())
		return err
	})
}

func (il *tenantsRepoImpl) UpdateContactCallback(contactId string, userId uint, callbackTime time.Time) error {
	return il.transaction(func(tq *tenantQuery.Query) error {
		info, err := tq.DbContact.
			Where(tq.DbContact.GHLId.Eq(contactId)).
			UpdateSimple(tq.DbContact.CallbackTime.Value(callbackTime), tq.DbContact.CallbackUserId.Value(userId))
		if err != nil {
			return err
		}
		if info.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func (c *tenantsRepoImpl) SaveContact(contact *ldspec.DbContact) error {
	if err := validateContact(contact); err != nil {
		return err
	}
	return c.transaction(func(tq *tenantQuery.Query) error {
		return tq.DbContact.Save(contact)
	})
}

func (c *tenantsRepoImpl) CountAbandonedLeads() (int64, error) {
	return c.tenantDb.DbContact.
		Where(c.tenantDb.DbContact.DateRegistered.Lt(time.Now().Add(-1 * time.Hour))).
		Where(c.tenantDb.DbContact.NumberOfCalls.Eq(0)).
		Count()
}

// inProgressCallStatuses are the saved statuses of a call still going on:
// active is the status of a call just created.
var inProgressCallStatuses = []string{
	string(ldspec.CallerStatusActive),
	string(ldspec.CallStatusDialing),
	string(ldspec.CallStatusRinging),
	string(ldspec.CallStatusTalking),
	string(ldspec.CallStatusTransfer),
	"rng",
	"prg",
}

func (m *tenantsRepoImpl) isCompleted(call *ldspec.DbCall) bool {
	if call == nil {
		return true
	}
	if call.CallStatus == nil {
		return false
	}
	if *call.CallStatus == "completed" || *call.CallStatus == "cmp" {
		return true
	}
	return false
}

// UpdateContactCallStats queues the update of the call stats of the
// contact, done in the background; a contact already queued is not queued
// again.
func (m *tenantsRepoImpl) UpdateContactCallStats(contactId *string) {
	if contactId == nil || *contactId == "" {
		return
	}
	m.contactStats.enqueue(*contactId)
}

// updateContactCallStats recounts the calls of the contact and sets its last
// call and the time of its last ended call.
func (m *tenantsRepoImpl) updateContactCallStats(contactId string) {

	tq := m.tenantDb
	count, err := tq.DbCall.
		Where(tq.DbCall.GHLContactId.Eq(contactId)).
		Count()
	if err != nil {
		slog.Error(fmt.Sprintf("failed to count calls for contact %s: %v", contactId, err), "module", "impl/back/db/tenant")
		return
	}
	updates := []field.AssignExpr{tq.DbContact.NumberOfCalls.Value(int16(count))}

	if count > 0 {
		lastCall, err := tq.DbCall.
			Where(tq.DbCall.GHLContactId.Eq(contactId)).Order(tq.DbCall.DateTime.Desc()).Limit(1).
			First()
		if err != nil {
			slog.Error(fmt.Sprintf("failed to get last call for contact %s: %v", contactId, err), "module", "impl/back/db/tenant")
			return
		}
		updates = append(updates, tq.DbContact.LastCallId.Value(lastCall.ID))

		// the last call time starts the cooldown of the contact, so it is the
		// time of the last call that ended, the call going on doesn't count
		// until it ends (the contact is locked while it's called)
		lastEnded, err := tq.DbCall.
			Where(tq.DbCall.GHLContactId.Eq(contactId)).
			Where(tq.DbCall.Where(tq.DbCall.CallStatus.IsNull()).Or(tq.DbCall.CallStatus.NotIn(inProgressCallStatuses...))).
			Order(tq.DbCall.DateTime.Desc()).Limit(1).
			First()
		if err == nil {
			if lastEnded.DateTime != nil {
				updates = append(updates, tq.DbContact.LastCallTime.Value(*lastEnded.DateTime))
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error(fmt.Sprintf("failed to get last ended call for contact %s: %v", contactId, err), "module", "impl/back/db/tenant")
			return
		}
	}

	// the update runs in a transaction to retry it when it conflicts with
	// another update of the contact; an unknown contact updates no row, it is
	// ignored
	err = m.transaction(func(tq *tenantQuery.Query) error {
		_, err := tq.DbContact.Where(tq.DbContact.GHLId.Eq(contactId)).UpdateSimple(updates...)
		return err
	})
	if err != nil {
		slog.Error(fmt.Sprintf("error updating contact %s call stats: %v", contactId, err), "module", "impl/back/db/tenant")
	}
}
