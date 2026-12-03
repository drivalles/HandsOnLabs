package ldtenant

import (
	tenantQuery "ld-backend/internal/impl/back/db/tenant/query"
	"ld-backend/internal/spec"
)

func (c *tenantsRepoImpl) FindDialerSessionBySessionId(sessionId string) (*ldspec.DbDialerSession, error) {
	return c.tenantDb.DbDialerSession.
		Where(c.tenantDb.DbDialerSession.SessionId.Eq(sessionId)).
		First()
}

func (c *tenantsRepoImpl) FindFullDialerSessionBySessionId(sessionId string) (*ldspec.DbDialerSession, error) {
	return c.tenantDb.DbDialerSession.
		Preload(c.tenantDb.DbDialerSession.User).
		Preload(c.tenantDb.DbDialerSession.LastCall).
		Preload(c.tenantDb.DbDialerSession.LastCall.Contact).
		Preload(c.tenantDb.DbDialerSession.LastCall.Did).
		Preload(c.tenantDb.DbDialerSession.LastCall.User).
		Preload(c.tenantDb.DbDialerSession.LastCall.Disposition).
		Preload(c.tenantDb.DbDialerSession.Pipeline).
		Where(c.tenantDb.DbDialerSession.SessionId.Eq(sessionId)).
		First()
}

func (c *tenantsRepoImpl) FindDialerSessions(userId uint, sessionDate string) ([]*ldspec.DbDialerSession, error) {
	session, err := c.tenantDb.DbDialerSession.
		Preload(c.tenantDb.DbDialerSession.User).
		Preload(c.tenantDb.DbDialerSession.LastCall).
		Preload(c.tenantDb.DbDialerSession.LastCall.Contact).
		Preload(c.tenantDb.DbDialerSession.LastCall.Did).
		Preload(c.tenantDb.DbDialerSession.LastCall.User).
		Preload(c.tenantDb.DbDialerSession.LastCall.Disposition).
		Preload(c.tenantDb.DbDialerSession.Pipeline).
		Where(c.tenantDb.DbDialerSession.UserId.Eq(userId)).
		Where(c.tenantDb.DbDialerSession.SessionDate.Eq(sessionDate)).
		Order(c.tenantDb.DbDialerSession.UpdatedAt.Desc()).
		Find()
	return session, err
}

func (c *tenantsRepoImpl) FindAllDialerSessions(userId uint) ([]*ldspec.DbDialerSession, error) {
	session, err := c.tenantDb.DbDialerSession.
		Preload(c.tenantDb.DbDialerSession.User).
		Preload(c.tenantDb.DbDialerSession.LastCall).
		Preload(c.tenantDb.DbDialerSession.LastCall.Contact).
		Preload(c.tenantDb.DbDialerSession.LastCall.Did).
		Preload(c.tenantDb.DbDialerSession.LastCall.User).
		Preload(c.tenantDb.DbDialerSession.LastCall.Disposition).
		Preload(c.tenantDb.DbDialerSession.Pipeline).
		Where(c.tenantDb.DbDialerSession.UserId.Eq(userId)).
		Order(c.tenantDb.DbDialerSession.UpdatedAt.Desc()).
		Find()
	return session, err
}

func (c *tenantsRepoImpl) FindActiveDialerSessions(userId *uint) ([]*ldspec.DbDialerSession, error) {
	session, err := c.tenantDb.DbDialerSession.
		Preload(c.tenantDb.DbDialerSession.User).
		Preload(c.tenantDb.DbDialerSession.LastCall).
		Preload(c.tenantDb.DbDialerSession.LastCall.Contact).
		Preload(c.tenantDb.DbDialerSession.LastCall.Did).
		Preload(c.tenantDb.DbDialerSession.LastCall.User).
		Preload(c.tenantDb.DbDialerSession.LastCall.Disposition).
		Preload(c.tenantDb.DbDialerSession.Pipeline).
		Where(c.tenantDb.DbDialerSession.UserId.Eq(*userId)).
		Where(c.tenantDb.DbDialerSession.CallerStatus.Eq(string(ldspec.CallerStatusActive))).
		Where(c.tenantDb.DbDialerSession.Closed.Eq(false)).
		Order(c.tenantDb.DbDialerSession.UpdatedAt.Desc()).
		Find()
	return session, err
}

func (c *tenantsRepoImpl) FindOpenDialerSessions(locationId string) ([]*ldspec.DbDialerSession, error) {
	session, err := c.tenantDb.DbDialerSession.
		Preload(c.tenantDb.DbDialerSession.User).
		Preload(c.tenantDb.DbDialerSession.LastCall).
		Preload(c.tenantDb.DbDialerSession.LastCall.Contact).
		Preload(c.tenantDb.DbDialerSession.LastCall.Did).
		Preload(c.tenantDb.DbDialerSession.LastCall.User).
		Preload(c.tenantDb.DbDialerSession.LastCall.Disposition).
		Preload(c.tenantDb.DbDialerSession.Pipeline).
		Where(c.tenantDb.DbDialerSession.CallerStatus.IsNotNull()).
		Where(c.tenantDb.DbDialerSession.LocationId.Eq(locationId)).
		Where(c.tenantDb.DbDialerSession.Closed.Eq(false)).
		Order(c.tenantDb.DbDialerSession.UpdatedAt.Desc()).
		Find()
	return session, err
}

func (c *tenantsRepoImpl) SaveDialerSession(session *ldspec.DbDialerSession) error {
	if err := validateDialerSession(session); err != nil {
		return err
	}

	return c.transaction(func(tq *tenantQuery.Query) error {
		return tq.DbDialerSession.Save(session)
	})
}

func (c *tenantsRepoImpl) RemoveOldDialerSessions(nodes ...string) error {
	err := c.transaction(func(tq *tenantQuery.Query) error {
		ds := tq.DbDialerSession
		_, err := ds.
			Where(ds.NodeId.IsNull()).
			Or(ds.NodeId.Eq("")).
			Or(ds.NodeId.In(nodes...)).
			Update(ds.Closed, true)
		return err
	})
	if err != nil {
		return err
	}

	return c.transaction(func(tq *tenantQuery.Query) error {
		ds := tq.DbDialerSession
		_, err := ds.
			Unscoped().
			Where(ds.Closed.Eq(true)).
			Where(ds.Or(ds.NumberOfCalls.Eq(0), ds.NumberOfCalls.IsNotNull())).
			Where(ds.Or(ds.ActiveSecToday.Eq(0), ds.ActiveSecToday.IsNotNull())).
			Delete()
		return err
	})
}
