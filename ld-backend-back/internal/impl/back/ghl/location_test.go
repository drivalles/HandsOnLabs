package ldghl_test

import (
	"fmt"
	"testing"
	"time"

	ldghl "ld-backend/internal/impl/back/ghl"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// callsPage is the page size of the calls exports of the tests, smaller than
// the calls of a location so the exports take several pages.
const callsPage = 25

// samples is how many records of each kind are read one by one.
const samples = 8

// TestLocationGeneratedData reads all the data of the installed locations
// with the location service and compares it with the data the simulator
// generated, for the data sizes.
func TestLocationGeneratedData(t *testing.T) {
	t.Run("small", func(t *testing.T) {
		ctx := newLocationContext(t, ldspec.GHLDataSmall)
		checkLocationData(t, ctx.GHLSimServer, ctx.Location)
	})

	t.Run("medium", func(t *testing.T) {
		// the first location of every company, each company installed with
		// its code in the same service
		ctx := newLocationContext(t, ldspec.GHLDataMedium)
		sim := ctx.GHLSimServer
		for _, companyId := range sim.ListCompanies() {
			locationId := sim.GetCompanyLocations(companyId)[0]
			t.Run(locationId, func(t *testing.T) {
				location, err := ctx.InstallSelection(ldspec.GHLTestSelection{
					CompanyId:  companyId,
					AuthCode:   sim.GetCompanyAuthCodes(companyId)[0],
					LocationId: locationId,
				})
				require.NoError(t, err)
				assert.Equal(t, companyId, location.CompanyId())
				checkLocationData(t, sim, location)
			})
		}
	})
}

// TestLocationLargeData pages through the data of a large location, where
// the contacts and opportunities take several GHL pages.
func TestLocationLargeData(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataLarge)
	sim := ctx.GHLSimServer
	locationId := ctx.GHLTestSelection.LocationId

	t.Run("searches all the contacts", func(t *testing.T) {
		expected := sim.GetLocationContacts(locationId)
		require.Greater(t, len(expected), 1000, "the contacts take several pages")
		assert.Equal(t, expected, searchAllContacts(t, ctx.Location))
	})

	t.Run("gets all the opportunities", func(t *testing.T) {
		expected := sim.GetLocationOpportunities(locationId)
		require.Greater(t, len(expected), 500, "the opportunities take several pages")
		got, err := ctx.Location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{})
		require.NoError(t, err)
		assert.ElementsMatch(t, expected, got)
	})

	t.Run("exports all the calls", func(t *testing.T) {
		expected := sim.GetLocationCalls(locationId)
		got := exportAll(t, 100, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return ctx.Location.ExportAllCalls(cursor, 100)
		})
		requireUniqueCalls(t, got)
		requireNewestFirst(t, got)
		assert.ElementsMatch(t, expected, got)
	})
}

// checkLocationData compares everything the location service reads with the
// data of the location in the simulator.
func checkLocationData(t *testing.T, sim ldspec.GHLServerSimulator, location ldspec.GHLLocationService) {
	locationId := location.LocationId()
	pipelines := sim.GetCompanyPipelines(locationId)
	contacts := sim.GetLocationContacts(locationId)
	opportunities := sim.GetLocationOpportunities(locationId)
	calls := sim.GetLocationCalls(locationId)
	require.NotEmpty(t, pipelines)
	require.NotEmpty(t, contacts)
	require.NotEmpty(t, opportunities)
	require.Greater(t, len(calls), callsPage, "the calls take several pages")

	t.Run("pipelines", func(t *testing.T) {
		got, err := location.GetPipelines()
		require.NoError(t, err)
		assert.Equal(t, pipelines, got)
		for _, pipeline := range got {
			assert.Equal(t, locationId, pipeline.LocationId)
			assert.NotEmpty(t, pipeline.Stages)
		}
	})

	t.Run("users", func(t *testing.T) {
		expected := []*ldspec.GHLUserData{}
		for _, user := range sim.GetLocationUsers(locationId) {
			companyId := location.CompanyId()
			expected = append(expected, &ldspec.GHLUserData{
				CompanyId: &companyId,
				UserId:    user.UserId,
				UserName:  user.UserName,
				Email:     user.Email,
			})
		}
		got, err := location.SearchUsers()
		require.NoError(t, err)
		assert.Equal(t, expected, got)
	})

	t.Run("custom fields", func(t *testing.T) {
		got, err := location.GetCustomFields()
		require.NoError(t, err)
		assert.Equal(t, sim.GetLocationCustomFields(locationId), got)
	})

	t.Run("contacts search", func(t *testing.T) {
		assert.Equal(t, contacts, searchAllContacts(t, location))
	})

	t.Run("contact by id", func(t *testing.T) {
		for _, i := range sampleIndexes(len(contacts), samples) {
			got, err := location.GetContact(contacts[i].Id)
			require.NoError(t, err)
			assert.Equal(t, contacts[i], got)
		}
	})

	t.Run("all opportunities", func(t *testing.T) {
		got, err := location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{})
		require.NoError(t, err)
		assert.ElementsMatch(t, opportunities, got)
	})

	t.Run("opportunity by id", func(t *testing.T) {
		for _, i := range sampleIndexes(len(opportunities), samples) {
			got, err := location.GetOpportunity(opportunities[i].Id)
			require.NoError(t, err)
			assert.Equal(t, opportunities[i], got)
		}
	})

	t.Run("opportunities by filter", func(t *testing.T) {
		expected := opportunities
		sample := expected[0]
		filters := map[string]struct {
			filter ldspec.GHLSearchOpportunitiesFilter
			keep   func(*ldspec.GHLOpportunity) bool
		}{
			"pipeline": {
				ldspec.GHLSearchOpportunitiesFilter{PipelineId: &sample.PipelineId},
				func(o *ldspec.GHLOpportunity) bool { return o.PipelineId == sample.PipelineId },
			},
			"pipeline and stage": {
				ldspec.GHLSearchOpportunitiesFilter{PipelineId: &sample.PipelineId, StageId: &sample.Stage},
				func(o *ldspec.GHLOpportunity) bool {
					return o.PipelineId == sample.PipelineId && o.Stage == sample.Stage
				},
			},
			"contact": {
				ldspec.GHLSearchOpportunitiesFilter{ContactId: &sample.Contact.Id},
				func(o *ldspec.GHLOpportunity) bool { return o.Contact.Id == sample.Contact.Id },
			},
			"location of the service": {
				ldspec.GHLSearchOpportunitiesFilter{LocationId: locationId, PipelineId: &sample.PipelineId},
				func(o *ldspec.GHLOpportunity) bool { return o.PipelineId == sample.PipelineId },
			},
		}
		for _, opportunity := range expected {
			if opportunity.AssignedTo != nil {
				assigned := *opportunity.AssignedTo
				filters["assigned user"] = struct {
					filter ldspec.GHLSearchOpportunitiesFilter
					keep   func(*ldspec.GHLOpportunity) bool
				}{
					ldspec.GHLSearchOpportunitiesFilter{AssignedTo: &assigned},
					func(o *ldspec.GHLOpportunity) bool { return o.AssignedTo != nil && *o.AssignedTo == assigned },
				}
				break
			}
		}
		require.Contains(t, filters, "assigned user", "some opportunities are assigned")

		for name, tc := range filters {
			t.Run(name, func(t *testing.T) {
				want := filterOpportunities(expected, tc.keep)
				require.NotEmpty(t, want)
				got, err := location.GetOpportunities(tc.filter)
				require.NoError(t, err)
				assert.ElementsMatch(t, want, got)
			})
		}
	})

	t.Run("all calls", func(t *testing.T) {
		got := exportAll(t, callsPage, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return location.ExportAllCalls(cursor, callsPage)
		})
		requireUniqueCalls(t, got)
		requireNewestFirst(t, got)
		assert.ElementsMatch(t, calls, got)
	})

	t.Run("latest calls", func(t *testing.T) {
		since := middleTime(calls)
		want := filterCalls(calls, func(c *ldspec.GHLCall) bool { return c.Time.After(since) })
		require.NotEmpty(t, want)
		require.Less(t, len(want), len(calls))
		got := exportAll(t, callsPage, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return location.ExportLatestCalls(cursor, callsPage, since)
		})
		requireUniqueCalls(t, got)
		requireNewestFirst(t, got)
		assert.ElementsMatch(t, want, got)
	})

	t.Run("calls by contact", func(t *testing.T) {
		called := []string{}
		seen := map[string]bool{}
		for _, call := range calls {
			if !seen[call.ContactId] {
				seen[call.ContactId] = true
				called = append(called, call.ContactId)
			}
		}
		for _, i := range sampleIndexes(len(called), samples) {
			contactId := called[i]
			want := filterCalls(calls, func(c *ldspec.GHLCall) bool { return c.ContactId == contactId })
			got := exportAll(t, 2, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
				return location.ExportCallsByContact(cursor, 2, contactId)
			})
			requireNewestFirst(t, got)
			assert.ElementsMatch(t, want, got, "contact %s", contactId)
		}
	})

	t.Run("call by id", func(t *testing.T) {
		for _, i := range sampleIndexes(len(calls), samples) {
			got, err := location.GetCall(calls[i].Id)
			require.NoError(t, err)
			assert.Equal(t, calls[i], got)
		}
	})
}

func TestLocationNotFound(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	location := ctx.Location

	t.Run("an unknown opportunity is nil", func(t *testing.T) {
		got, err := location.GetOpportunity("unknown-opportunity")
		require.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("a filter with no match is empty", func(t *testing.T) {
		got, err := location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{PipelineId: ldutils.Ptr("unknown-pipeline")})
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("a filter of another location fails", func(t *testing.T) {
		_, err := location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{LocationId: "another-location"})
		assert.ErrorContains(t, err, "does not match")
	})

	t.Run("an unknown contact fails", func(t *testing.T) {
		_, err := location.GetContact("unknown-contact")
		assert.Error(t, err)
	})

	t.Run("an unknown call fails", func(t *testing.T) {
		_, err := location.GetCall("unknown-message")
		assert.Error(t, err)
	})

	t.Run("a contact without calls has an empty export", func(t *testing.T) {
		calls, cursor, err := location.ExportCallsByContact(nil, callsPage, "unknown-contact")
		require.NoError(t, err)
		assert.Empty(t, calls)
		assert.Nil(t, cursor)
	})

	t.Run("an invalid cursor fails", func(t *testing.T) {
		_, _, err := location.ExportAllCalls(ldutils.Ptr("not-a-cursor"), callsPage)
		assert.Error(t, err)
		_, _, err = location.SearchContacts(&ldspec.GHLContactSearchAfter{float64(0), "unknown-contact"})
		assert.Error(t, err)
	})
}

// TestLocationWithoutData reads a location installed without any data.
func TestLocationWithoutData(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	location := installEmptyLocation(t, ctx, "empty")

	pipelines, err := location.GetPipelines()
	require.NoError(t, err)
	assert.Empty(t, pipelines)

	users, err := location.SearchUsers()
	require.NoError(t, err)
	assert.Nil(t, users, "nil when there are no users")

	fields, err := location.GetCustomFields()
	require.NoError(t, err)
	assert.Empty(t, fields)

	contacts, cursor, err := location.SearchContacts(nil)
	require.NoError(t, err)
	assert.Empty(t, contacts)
	assert.Nil(t, cursor)

	opportunities, err := location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{})
	require.NoError(t, err)
	assert.Empty(t, opportunities)

	calls, callsCursor, err := location.ExportAllCalls(nil, callsPage)
	require.NoError(t, err)
	assert.Empty(t, calls)
	assert.Nil(t, callsCursor)
}

func TestRegisterCall(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	sim := ctx.GHLSimServer
	location := ctx.Location
	contact := ctx.GHLTestSelection.Contact
	require.NotNil(t, contact)
	before := len(sim.GetLocationCalls(location.LocationId()))

	register := func(t *testing.T, recordingUrl string) *ldspec.GHLCall {
		t.Helper()
		at := time.Now().UTC().Truncate(time.Second)
		call := &ldspec.GHLCall{
			From: ldutils.Ptr("+15550009999"),
			To:   ldutils.Ptr(contact.PhoneNumber),
			Time: &at,
		}
		messageId, err := location.RegisterCall(call, contact, recordingUrl)
		require.NoError(t, err)
		require.NotEmpty(t, messageId)

		got, err := location.GetCall(messageId)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, messageId, got.Id)
		assert.Equal(t, contact.Id, got.ContactId)
		assert.Equal(t, *call.From, *got.From)
		assert.Equal(t, *call.To, *got.To)
		assert.True(t, got.Outbound, "the dialer calls are outbound")
		require.NotNil(t, got.Status)
		assert.Equal(t, "completed", *got.Status)
		assert.Equal(t, "TYPE_CALL", got.MessageType)
		assert.True(t, at.Equal(*got.Time), "the call keeps its time")
		return got
	}

	t.Run("registers a call with its recording", func(t *testing.T) {
		register(t, "https://leaddial.test/recordings/rec-1.wav")
	})

	t.Run("registers a call without recording", func(t *testing.T) {
		register(t, "")
	})

	t.Run("the registered calls are exported", func(t *testing.T) {
		got := exportAll(t, callsPage, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return location.ExportCallsByContact(cursor, callsPage, contact.Id)
		})
		assert.ElementsMatch(t, filterCalls(sim.GetLocationCalls(location.LocationId()), func(c *ldspec.GHLCall) bool {
			return c.ContactId == contact.Id
		}), got)
		assert.Len(t, sim.GetLocationCalls(location.LocationId()), before+2)
	})

	t.Run("a call to an unknown contact fails", func(t *testing.T) {
		at := time.Now()
		_, err := location.RegisterCall(&ldspec.GHLCall{Time: &at}, &ldspec.GHLContact{Id: "unknown-contact"}, "")
		assert.Error(t, err)
		assert.Len(t, sim.GetLocationCalls(location.LocationId()), before+2)
	})
}

func TestUpdateCustomField(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	location := ctx.Location
	contact := ctx.GHLTestSelection.Contact
	require.NotNil(t, contact)
	fields, err := location.GetCustomFields()
	require.NoError(t, err)
	require.NotEmpty(t, fields)

	t.Run("sets each field of a contact", func(t *testing.T) {
		for _, field := range fields {
			value := "value of " + *field.Name
			if field.PicklistOptions != nil && len(*field.PicklistOptions) > 0 {
				value = (*field.PicklistOptions)[0]
			}
			assert.NoError(t, location.UpdateCustomField(contact.Id, *field.Id, value), *field.Name)
		}
	})

	t.Run("an unknown field fails", func(t *testing.T) {
		assert.Error(t, location.UpdateCustomField(contact.Id, "unknown-field", "value"))
	})

	t.Run("an unknown contact fails", func(t *testing.T) {
		assert.Error(t, location.UpdateCustomField("unknown-contact", *fields[0].Id, "value"))
	})
}

// TestCallMessageTypes exports calls among messages that are not calls,
// which the exports skip.
func TestCallMessageTypes(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	sim := ctx.GHLSimServer
	location := installEmptyLocation(t, ctx, "messages")
	locationId := location.LocationId()
	contactId := sim.AddContact(locationId, ldspec.GHLContact{Id: "messages-contact", PhoneNumber: "+15550001111", FirstName: "Sam"})

	// the calls are older than the messages, so the newest pages have no calls
	now := time.Now().UTC().Truncate(time.Second)
	callIds := []string{}
	for i := range 3 {
		at := now.Add(-time.Duration(10+i) * time.Hour)
		id := fmt.Sprintf("call-%d", i)
		callIds = append(callIds, id)
		sim.AddCall(locationId, &ldspec.GHLCall{Id: id, ContactId: contactId, Time: &at, Outbound: true})
	}
	at := now.Add(-11 * time.Hour)
	sim.AddCall(locationId, &ldspec.GHLCall{Id: "ivr-call", ContactId: contactId, Time: &at, MessageType: "TYPE_IVR_CALL"})
	callIds = append(callIds, "ivr-call")
	for i := range 6 {
		at := now.Add(-time.Duration(i) * time.Minute)
		sim.AddCall(locationId, &ldspec.GHLCall{Id: fmt.Sprintf("sms-%d", i), ContactId: contactId, Time: &at, MessageType: "TYPE_SMS"})
	}

	ids := func(calls []*ldspec.GHLCall) []string {
		result := []string{}
		for _, call := range calls {
			result = append(result, call.Id)
		}
		return result
	}

	t.Run("a message that is not a call is nil", func(t *testing.T) {
		got, err := location.GetCall("sms-0")
		require.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("an IVR call is a call", func(t *testing.T) {
		got, err := location.GetCall("ivr-call")
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, "TYPE_IVR_CALL", got.MessageType)
	})

	t.Run("one page skips the messages", func(t *testing.T) {
		got := exportAll(t, 20, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return location.ExportAllCalls(cursor, 20)
		})
		assert.ElementsMatch(t, callIds, ids(got))
	})

	t.Run("pages with only messages do not end the export", func(t *testing.T) {
		got := exportAll(t, 3, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return location.ExportAllCalls(cursor, 3)
		})
		assert.ElementsMatch(t, callIds, ids(got))
	})

	t.Run("pages with only messages do not end the contact export", func(t *testing.T) {
		got := exportAll(t, 3, func(cursor *string) ([]*ldspec.GHLCall, *string, error) {
			return location.ExportCallsByContact(cursor, 3, contactId)
		})
		assert.ElementsMatch(t, callIds, ids(got))
	})
}

// TestOpportunityStatus checks the status the opportunities have in GHL, as
// open or won, which GHLOpportunity documents.
func TestOpportunityStatus(t *testing.T) {
	ctx := newLocationContext(t, ldspec.GHLDataSmall)
	expected := map[string]string{}
	for _, opportunity := range ctx.GHLSimServer.GetLocationOpportunities(ctx.GHLTestSelection.LocationId) {
		require.NotEmpty(t, opportunity.Status)
		expected[opportunity.Id] = opportunity.Status
	}

	got, err := ctx.Location.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{})
	require.NoError(t, err)
	statuses := map[string]string{}
	for _, opportunity := range got {
		statuses[opportunity.Id] = opportunity.Status
	}
	assert.Equal(t, expected, statuses)
}

// installEmptyLocation adds a company with a location without data to the
// simulator and installs it in the service of the context.
func installEmptyLocation(t *testing.T, ctx *ldghl.GHLLocationTestContext, name string) ldspec.GHLLocationService {
	t.Helper()
	sim := ctx.GHLSimServer
	companyId, code, locationId := "company-"+name, "code-"+name, "location-"+name
	sim.AddCompany(companyId, code)
	require.NoError(t, sim.AddLocation(ldspec.GHLLocation{CompanyId: companyId, LocationId: locationId, Name: name}))
	location, err := ctx.InstallSelection(ldspec.GHLTestSelection{CompanyId: companyId, AuthCode: code, LocationId: locationId})
	require.NoError(t, err)
	return location
}
