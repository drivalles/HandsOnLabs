package ldtenant

import (
	"errors"
	"fmt"
	tenantQuery "ld-backend/internal/impl/back/db/tenant/query"
	"ld-backend/internal/spec"

	"gorm.io/gorm"
)

// maxDialModeLen is the size of the dial mode column.
const maxDialModeLen = 50

func (p *tenantsRepoImpl) GetNewLeadsStage() (*ldspec.DbPipelineStage, error) {
	settings, err := p.tenantDb.DbTenantSettings.
		Preload(p.tenantDb.DbTenantSettings.NewLeadsStage).
		Preload(p.tenantDb.DbTenantSettings.NewLeadsStage.Pipeline).
		Where(p.tenantDb.DbTenantSettings.PK.Eq("default")).
		First()
	if err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, nil
		}
		return nil, err
	}
	if settings.NewLeadsStage != nil {
		return settings.NewLeadsStage, nil
	}
	return nil, nil
}

func (p *tenantsRepoImpl) SetNewLeadsStage(stageId uint) error {
	if stageId == 0 {
		return required("new leads stage id")
	}
	return p.transaction(func(tq *tenantQuery.Query) error {
		_, err := tq.DbTenantSettings.
			Where(tq.DbTenantSettings.PK.Eq("default")).
			First()
		if err != nil {
			if errors.Is(gorm.ErrRecordNotFound, err) {
				return tq.DbTenantSettings.Save(&ldspec.DbTenantSettings{
					PK:              "default",
					NewLeadsStageId: &stageId,
				})
			}
			return err
		}
		_, err = tq.DbTenantSettings.
			Where(tq.DbTenantSettings.PK.Eq("default")).
			Update(tq.DbTenantSettings.NewLeadsStageId, &stageId)
		return err
	})
}

func (p *tenantsRepoImpl) GetDispositionField() (string, error) {
	settings, err := p.tenantDb.DbTenantSettings.
		Where(p.tenantDb.DbTenantSettings.PK.Eq("default")).
		First()
	if err != nil {
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return "", nil
		}
		return "", err
	}
	if settings.DispositionFieldGHLId != nil {
		return *settings.DispositionFieldGHLId, nil
	}
	return "", nil
}

func (p *tenantsRepoImpl) SetDispositionField(ghlId string) error {
	if isBlank(ghlId) {
		return required("disposition field GHL id")
	}
	return p.transaction(func(tq *tenantQuery.Query) error {
		_, err := tq.DbTenantSettings.
			Where(tq.DbTenantSettings.PK.Eq("default")).
			First()
		if err != nil {
			if errors.Is(gorm.ErrRecordNotFound, err) {
				return tq.DbTenantSettings.Save(&ldspec.DbTenantSettings{
					PK:                    "default",
					DispositionFieldGHLId: &ghlId,
				})
			}
			return err
		}
		_, err = tq.DbTenantSettings.
			Where(tq.DbTenantSettings.PK.Eq("default")).
			Update(tq.DbTenantSettings.DispositionFieldGHLId, &ghlId)
		return err
	})
}

// GetDidSettings returns the daily cap of the DIDs and the dial mode; nil
// when they are not set.
func (p *tenantsRepoImpl) GetDidSettings() (*uint, *string, error) {
	settings, err := p.tenantDb.DbTenantSettings.
		Where(p.tenantDb.DbTenantSettings.PK.Eq("default")).
		First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil
		}
		return nil, nil, err
	}
	return settings.DIDDailyCap, settings.DialMode, nil
}

// SetDidSettings sets both columns, so a nil one is cleared, and leaves the
// other settings as they are.
func (p *tenantsRepoImpl) SetDidSettings(dailyCap *uint, dialMode *string) error {
	if dialMode != nil && len(*dialMode) > maxDialModeLen {
		return fmt.Errorf("dial mode is longer than %d characters", maxDialModeLen)
	}
	return p.transaction(func(tq *tenantQuery.Query) error {
		ts := tq.DbTenantSettings
		_, err := ts.Where(ts.PK.Eq("default")).First()
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ts.Create(&ldspec.DbTenantSettings{
					PK:          "default",
					DIDDailyCap: dailyCap,
					DialMode:    dialMode,
				})
			}
			return err
		}
		_, err = ts.
			Select(ts.DIDDailyCap, ts.DialMode).
			Where(ts.PK.Eq("default")).
			Updates(&ldspec.DbTenantSettings{DIDDailyCap: dailyCap, DialMode: dialMode})
		return err
	})
}
