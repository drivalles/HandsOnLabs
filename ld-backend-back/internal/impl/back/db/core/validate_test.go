package ldcore

import (
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestValidateRecords(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name  string
		err   error
		valid bool
	}{
		{"tenant", validateTenant(&ldspec.DbTenant{BusinessId: "loc", DbName: "loc_loc", Url: "postgres://x", Driver: "cockroachdb"}), true},
		{"tenant without url", validateTenant(&ldspec.DbTenant{BusinessId: "loc", DbName: "loc_loc", Driver: "cockroachdb"}), false},
		{"nil tenant", validateTenant(nil), false},

		{"company without install code", validateCompany(&ldspec.DbGHLCompany{CompanyId: "c"}), true},
		{"company without id", validateCompany(&ldspec.DbGHLCompany{Name: "c"}), false},
		{"company with an empty install code", validateCompany(&ldspec.DbGHLCompany{CompanyId: "c", InstallAuthCode: ldutils.Ptr("")}), false},

		{"location installed by its company", validateLocation(&ldspec.DbGHLLocation{LocationId: "l", CompanyId: "c", InstallType: ldspec.DbGHLInstallTypeCompany}), true},
		{"location without company", validateLocation(&ldspec.DbGHLLocation{LocationId: "l", InstallType: ldspec.DbGHLInstallTypeLocation}), false},
		{"location without install type", validateLocation(&ldspec.DbGHLLocation{LocationId: "l", CompanyId: "c"}), false},

		{"service account without secret", validateServiceAccount(&ldspec.DbServiceAccount{ClientId: "client"}), true},
		{"service account without client id", validateServiceAccount(&ldspec.DbServiceAccount{Name: "svc"}), false},

		{"system admin without password", validateSystemAdmin(&ldspec.DbSystemAdmin{Username: "admin"}), true},
		{"system admin without username", validateSystemAdmin(&ldspec.DbSystemAdmin{Password: ldutils.Ptr("hash")}), false},

		{"node without status", validateNode(&ldspec.DbServerNode{NodeId: "node-1"}), true},
		{"node without id", validateNode(&ldspec.DbServerNode{Status: ldspec.NodeLive}), false},

		{"payment", validatePayment(&ldspec.DbPaymentRecord{LocationId: ldutils.Ptr("l"), Amount: ldutils.Ptr(10.0), DateTime: &now}), true},
		{"payment without amount", validatePayment(&ldspec.DbPaymentRecord{LocationId: ldutils.Ptr("l"), DateTime: &now}), false},
		{"payment without location", validatePayment(&ldspec.DbPaymentRecord{Amount: ldutils.Ptr(10.0), DateTime: &now}), false},

		{"paid subscription without status", validatePaidSubscription(&ldspec.DbPaidSubscription{BusinessId: "c", LocationId: "l"}), true},
		{"paid subscription without location", validatePaidSubscription(&ldspec.DbPaidSubscription{BusinessId: "c"}), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.valid {
				assert.NoError(t, c.err)
			} else {
				assert.Error(t, c.err)
			}
		})
	}
}
