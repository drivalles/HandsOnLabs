package ldtenant

import (
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateRecords(t *testing.T) {
	access := ldspec.LDUserAccess("guest")
	cases := []struct {
		name  string
		err   error
		valid bool
	}{
		{"dialer session", validateDialerSession(&ldspec.DbDialerSession{CompanyId: "c", LocationId: "l", NodeId: "n", SessionId: "s", SessionDate: "2026-11-20"}), true},
		{"dialer session without date", validateDialerSession(&ldspec.DbDialerSession{CompanyId: "c", LocationId: "l", NodeId: "n", SessionId: "s"}), false},
		{"dialer session with a blank node", validateDialerSession(&ldspec.DbDialerSession{CompanyId: "c", LocationId: "l", NodeId: " ", SessionId: "s", SessionDate: "d"}), false},
		{"nil dialer session", validateDialerSession(nil), false},

		{"call of the dialer", validateCall(&ldspec.DbCall{SIPSessionId: ldutils.Ptr("sip")}), true},
		{"call imported from GHL without phone", validateCall(&ldspec.DbCall{GHLId: ldutils.Ptr("msg")}), true},
		{"call without ids", validateCall(&ldspec.DbCall{PhoneNumber: "15550000001"}), false},
		{"call with an empty GHL id", validateCall(&ldspec.DbCall{GHLId: ldutils.Ptr(""), SIPSessionId: ldutils.Ptr("sip")}), false},

		{"did group", validateDidGroup(&ldspec.DbDidGroup{Name: "east"}), true},
		{"did group without name", validateDidGroup(&ldspec.DbDidGroup{}), false},
		{"call script", validateCallScript(&ldspec.DbCallScript{Name: "intro"}), true},
		{"call script without name", validateCallScript(&ldspec.DbCallScript{Text: "hello"}), false},

		{"disposition", validateDisposition(&ldspec.DbDisposition{Name: "Callback"}), true},
		{"disposition with an empty GHL id", validateDisposition(&ldspec.DbDisposition{Name: "x", GHLId: ldutils.Ptr("")}), false},

		{"pipeline", validatePipeline(&ldspec.DbPipeline{GHLId: "p"}), true},
		{"pipeline without GHL id", validatePipeline(&ldspec.DbPipeline{Name: "p"}), false},

		{"stage", validateStage(&ldspec.DbPipelineStage{GHLId: "s", PipelineId: 1}), true},
		{"stage with a new pipeline", validateStage(&ldspec.DbPipelineStage{GHLId: "s", Pipeline: &ldspec.DbPipeline{GHLId: "p"}}), true},
		{"stage without pipeline", validateStage(&ldspec.DbPipelineStage{GHLId: "s"}), false},

		{"opportunity", validateOpportunity(&ldspec.DbOpportunity{GHLId: "o", ContactId: 1, PipelineId: 1, StageId: 1}), true},
		{"opportunity without stage", validateOpportunity(&ldspec.DbOpportunity{GHLId: "o", ContactId: 1, PipelineId: 1}), false},

		{"transfer contact", validateTransferContact(&ldspec.DbTransferContact{Name: "desk", PhoneNumber: ldutils.Ptr("15550000001")}), true},
		{"transfer contact without phone", validateTransferContact(&ldspec.DbTransferContact{Name: "desk", PhoneNumber: ldutils.Ptr("")}), false},

		{"user", validateUser(&ldspec.DbUser{GHLId: ldutils.Ptr("u")}), true},
		{"user without GHL id", validateUser(&ldspec.DbUser{UserName: ldutils.Ptr("u")}), false},
		{"user with an unknown access", validateUser(&ldspec.DbUser{GHLId: ldutils.Ptr("u"), LDAccessType: &access}), false},

		{"contact without phone", validateContact(&ldspec.DbContact{GHLId: "c"}), true},
		{"contact without GHL id", validateContact(&ldspec.DbContact{PhoneNumber: "15550000001"}), false},

		{"did", validateDid(&ldspec.DbDid{DidNumber: "15550000001"}), true},
		{"did without number", validateDid(&ldspec.DbDid{}), false},

		{"did health report", validateDidHealthReport(&ldspec.DbDidHealthReport{DidId: ldutils.Ptr(uint(1))}), true},
		{"did health report without did", validateDidHealthReport(&ldspec.DbDidHealthReport{}), false},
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
