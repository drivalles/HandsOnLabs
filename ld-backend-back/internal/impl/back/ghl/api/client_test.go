package ldghlapi_test

import (
	"context"
	"fmt"
	"ld-backend/internal/impl/back/ghl/api"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	locs "ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	opp "ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/impl/back/ghl/api/users"
	"ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ===== configuration =====

func TestClientTimeoutConfig(t *testing.T) {
	tests := []struct {
		name     string
		timeout  time.Duration
		expected time.Duration
	}{
		{name: "default", timeout: 0, expected: ldghlapi.DefaultGHLApiTimeout},
		{name: "configured", timeout: 3 * time.Second, expected: 3 * time.Second},
		{name: "negative uses the default", timeout: -time.Second, expected: ldghlapi.DefaultGHLApiTimeout},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := newSimClientTest(t, func(cfg *ldspec.GHLTestConfig) { cfg.ClientTimeout = tt.timeout })
			assert.Equal(t, tt.expected, ldghlapi.ClientConfigOf(st.client).Timeout)
		})
	}
}

func TestClientConfig(t *testing.T) {
	cfg := simTestConfig()
	resolver := &simResolver{}
	client := ldghlapi.ClientConfigOf(newSimClient(t, cfg, resolver))
	assert.Equal(t, fmt.Sprintf("http://%s:%d", cfg.SimulatorIPAddr, cfg.SimulatorPort), client.BaseUrl)
	assert.Equal(t, simCredentials, client.ClientCred)
	assert.Equal(t, cfg.SimulatorAppId, client.AppId)
	assert.Same(t, resolver, client.JwtResolver)
	assert.Equal(t, cfg.ClientTimeout, client.Timeout)
}

// ===== oauth =====

func TestClientSubmitOAuth(t *testing.T) {
	st := newSimClientTest(t)

	auth, err := st.client.SubmitOAuth(simCode)
	require.NoError(t, err)
	assert.Equal(t, simCompany, *auth.CompanyId)
	assert.Equal(t, []string{simLocation}, *auth.ApprovedLocations)
	assert.NotEmpty(t, *auth.AccessToken)
	assert.NotEmpty(t, *auth.RefreshToken)
	assert.EqualValues(t, 86399, *auth.ExpiresIn)
	assert.NoError(t, st.repo.AgencyAuth(*auth.AccessToken), "GHL must know the token it gave")
}

func TestClientSubmitOAuthErrors(t *testing.T) {
	t.Run("unknown code", func(t *testing.T) {
		st := newSimClientTest(t)
		auth, err := st.client.SubmitOAuth("unknown-code")
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
		assert.Nil(t, auth)
	})

	t.Run("wrong client secret", func(t *testing.T) {
		st := newSimClientTest(t, func(cfg *ldspec.GHLTestConfig) { cfg.ClientCredentials.ClientSecret = "wrong-secret" })
		_, err := st.client.SubmitOAuth(simCode)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
		assert.NotContains(t, err.Error(), "wrong-secret", "the secret must not be in the error")
	})

	t.Run("wrong client id", func(t *testing.T) {
		st := newSimClientTest(t, func(cfg *ldspec.GHLTestConfig) { cfg.ClientCredentials.ClientId = "wrong-id" })
		_, err := st.client.SubmitOAuth(simCode)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})

	t.Run("empty code", func(t *testing.T) {
		st := newSimClientTest(t)
		_, err := st.client.SubmitOAuth("")
		assert.ErrorContains(t, err, "code is required")
	})
}

func TestClientRefreshToken(t *testing.T) {
	st := newSimClientTest(t)
	auth, err := st.client.SubmitOAuth(simCode)
	require.NoError(t, err)

	refreshed, err := st.client.RefreshToken(simCompany, *auth.RefreshToken, oauth.Company)
	require.NoError(t, err)
	assert.Equal(t, simCompany, *refreshed.CompanyId)
	assert.NotEqual(t, *auth.AccessToken, *refreshed.AccessToken)
	assert.NotEqual(t, *auth.RefreshToken, *refreshed.RefreshToken)

	t.Run("used refresh token", func(t *testing.T) {
		_, err := st.client.RefreshToken(simCompany, *auth.RefreshToken, oauth.Company)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
		assert.NotContains(t, err.Error(), *auth.RefreshToken, "the refresh token must not be in the error")
	})

	t.Run("new refresh token", func(t *testing.T) {
		_, err := st.client.RefreshToken(simCompany, *refreshed.RefreshToken, oauth.Company)
		assert.NoError(t, err)
	})

	t.Run("unknown refresh token", func(t *testing.T) {
		_, err := st.client.RefreshToken(simCompany, "unknown", oauth.Company)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})
}

func TestClientGetInstalledLocations(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddInstalledLocation(simCompany, oauth.InstalledLocationSchema{UnderscoreId: "location2", Name: "Location 2"}))
	require.NoError(t, st.repo.AddInstalledLocation("company2", oauth.InstalledLocationSchema{UnderscoreId: "location3"}))

	resp, err := st.client.GetInstalledLocations(simCompany)
	require.NoError(t, err)
	ids := []string{}
	for _, loc := range *resp.Locations {
		ids = append(ids, loc.UnderscoreId)
	}
	assert.Equal(t, []string{simLocation, "location2"}, ids)
}

func TestClientGetLocationToken(t *testing.T) {
	st := newSimClientTest(t)
	auth, err := st.client.SubmitOAuth(simCode)
	require.NoError(t, err)
	st.resolver.setTokens(*auth.AccessToken, "")

	token, err := st.client.GetLocationToken(oauth.GetLocationAccessTokenFormdataRequestBody{CompanyId: simCompany, LocationId: simLocation})
	require.NoError(t, err)
	assert.Equal(t, simLocation, *token.LocationId)
	locationId, err := st.repo.LocationAuth(*token.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, simLocation, locationId)

	t.Run("location of another company", func(t *testing.T) {
		require.NoError(t, st.repo.AddInstalledLocation("company2", oauth.InstalledLocationSchema{UnderscoreId: "location3"}))
		_, err := st.client.GetLocationToken(oauth.GetLocationAccessTokenFormdataRequestBody{CompanyId: simCompany, LocationId: "location3"})
		assert.ErrorContains(t, err, "location location3 is not installed for company company1")
		assert.NotErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})
}

// ===== tokens =====

func TestClientWithoutAgencyToken(t *testing.T) {
	st := newSimClientTest(t)

	_, err := st.client.GetInstalledLocations(simCompany)
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	assert.ErrorContains(t, err, "has no access token")

	_, err = st.client.GetLocationToken(oauth.GetLocationAccessTokenFormdataRequestBody{CompanyId: simCompany, LocationId: simLocation})
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
}

func TestClientWithoutLocationToken(t *testing.T) {
	st := newSimClientTest(t)
	calls := map[string]func() error{
		"GetPipelines": func() error { _, err := st.client.GetPipelines(simLocation); return err },
		"SearchOpportunities": func() error {
			_, err := st.client.SearchOpportunities(ldspec.GHLSearchOpportunitiesFilter{LocationId: simLocation})
			return err
		},
		"GetCall":                func() error { _, err := st.client.GetCall(simLocation, "m1"); return err },
		"ExportCalls":            func() error { _, err := st.client.ExportCalls(simLocation, nil, 10, nil); return err },
		"ExportCallsByContactId": func() error { _, err := st.client.ExportCallsByContactId(simLocation, nil, 10, "c1"); return err },
		"AddOutboundCall": func() error {
			_, err := st.client.AddOutboundCall(simLocation, conv.AddAnOutboundMessageJSONRequestBody{Type: conv.ProcessOutboundMessageBodyDtoTypeCall})
			return err
		},
		"UploadFile":               func() error { _, err := st.client.UploadFile(simLocation, conv.UploadFilesDto{}); return err },
		"GetContactById":           func() error { _, err := st.client.GetContactById(simLocation, "c1"); return err },
		"UpdateContactCustomField": func() error { _, err := st.client.UpdateContactCustomField(simLocation, "c1", "f1", "x"); return err },
		"SearchContacts":           func() error { _, err := st.client.SearchContacts(simLocation, nil); return err },
		"SearchUsers":              func() error { _, err := st.client.SearchUsers(simCompany, simLocation); return err },
		"GetUserById":              func() error { _, err := st.client.GetUserById(simLocation, "u1"); return err },
		"GetCustomFields":          func() error { _, err := st.client.GetCustomFields(simLocation); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()
			assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
			assert.ErrorContains(t, err, "has no access token")
		})
	}
}

func TestClientUnknownTokens(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	st.resolver.setTokens("forged-agency", "forged-location")

	_, err := st.client.GetInstalledLocations(simCompany)
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	_, err = st.client.GetPipelines(simLocation)
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	_, err = st.client.SearchOpportunities(ldspec.GHLSearchOpportunitiesFilter{LocationId: simLocation})
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	_, err = st.client.SearchUsers(simCompany, simLocation)
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
}

func TestClientTokensAfterClear(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	_, err := st.client.GetPipelines(simLocation)
	require.NoError(t, err)

	st.repo.ClearAll()
	_, err = st.client.GetPipelines(simLocation)
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized, "GHL no longer knows the token")
}

// ===== opportunities =====

func TestClientGetPipelines(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddPipeline(simLocation, opp.PipelinesResponseSchema{
		Id: ldutils.Ptr("p1"), Name: ldutils.Ptr("Sales"),
		Stages: &[]opp.PipelineStageResponseSchema{
			{Id: ldutils.Ptr("s1"), Name: ldutils.Ptr("New")},
			{Id: ldutils.Ptr("s2"), Name: ldutils.Ptr("Won")},
		},
	}))
	require.NoError(t, st.repo.AddPipeline("location2", opp.PipelinesResponseSchema{Id: ldutils.Ptr("p2")}))

	resp, err := st.client.GetPipelines(simLocation)
	require.NoError(t, err)
	require.Len(t, *resp.Pipelines, 1)
	pipeline := (*resp.Pipelines)[0]
	assert.Equal(t, "Sales", *pipeline.Name)
	assert.Equal(t, simLocation, *pipeline.LocationId)
	require.Len(t, *pipeline.Stages, 2)
	assert.Equal(t, "s2", *(*pipeline.Stages)[1].Id)
}

func TestClientGetPipelinesEmpty(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	resp, err := st.client.GetPipelines(simLocation)
	require.NoError(t, err)
	require.NotNil(t, resp.Pipelines)
	assert.Empty(t, *resp.Pipelines)
}

func TestClientSearchOpportunitiesFilter(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	add := func(id, pipeline, stage string, assignedTo *string, contactId string) {
		require.NoError(t, st.repo.AddOpportunity(simLocation, opp.SearchOpportunitiesResponseSchema{
			Id: &id, PipelineId: &pipeline, PipelineStageId: &stage, AssignedTo: assignedTo,
			Contact: &opp.SearchOpportunitiesContactResponseSchema{Id: &contactId},
		}))
	}
	add("o1", "p1", "s1", ldutils.Ptr("u1"), "c1")
	add("o2", "p1", "s2", nil, "c2")
	add("o3", "p2", "s1", ldutils.Ptr("u2"), "c1")

	tests := []struct {
		name   string
		filter ldspec.GHLSearchOpportunitiesFilter
		ids    []string
	}{
		{name: "location", filter: ldspec.GHLSearchOpportunitiesFilter{}, ids: []string{"o1", "o2", "o3"}},
		{name: "pipeline and stage", filter: ldspec.GHLSearchOpportunitiesFilter{PipelineId: ldutils.Ptr("p1"), StageId: ldutils.Ptr("s1")}, ids: []string{"o1"}},
		{name: "assigned to", filter: ldspec.GHLSearchOpportunitiesFilter{AssignedTo: ldutils.Ptr("u2")}, ids: []string{"o3"}},
		{name: "contact", filter: ldspec.GHLSearchOpportunitiesFilter{ContactId: ldutils.Ptr("c1")}, ids: []string{"o1", "o3"}},
		{name: "opportunity", filter: ldspec.GHLSearchOpportunitiesFilter{OpportunityId: ldutils.Ptr("o2")}, ids: []string{"o2"}},
		{name: "no match", filter: ldspec.GHLSearchOpportunitiesFilter{PipelineId: ldutils.Ptr("missing")}, ids: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filter.LocationId = simLocation
			result, err := st.client.SearchOpportunities(tt.filter)
			require.NoError(t, err)
			ids := []string{}
			for _, o := range result {
				ids = append(ids, *o.Id)
			}
			assert.Equal(t, tt.ids, ids)
		})
	}
}

func TestClientSearchOpportunitiesPages(t *testing.T) {
	for _, count := range []int{0, 499, 500, 501, 1201} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			st := newAuthorizedSimClientTest(t)
			for i := range count {
				require.NoError(t, st.repo.AddOpportunity(simLocation, opp.SearchOpportunitiesResponseSchema{Id: ldutils.Ptr(fmt.Sprintf("o%d", i))}))
			}

			result, err := st.client.SearchOpportunities(ldspec.GHLSearchOpportunitiesFilter{LocationId: simLocation})
			require.NoError(t, err)
			require.Len(t, result, count, "every page must be read")
			seen := map[string]bool{}
			for _, o := range result {
				seen[*o.Id] = true
			}
			assert.Len(t, seen, count, "no opportunity is repeated")
		})
	}
}

// ===== conversations =====

func TestClientGetCall(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	added := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	call := simCall("c1", added)
	call.Meta = &conv.MessageMeta{CallDuration: ldutils.Ptr("42")}
	require.NoError(t, st.repo.AddCall(simLocation, "m1", call))

	resp, err := st.client.GetCall(simLocation, "m1")
	require.NoError(t, err)
	assert.Equal(t, "m1", resp.Id)
	assert.Equal(t, "c1", resp.ContactId)
	assert.Equal(t, added.Format(time.RFC3339), resp.DateAdded)
	assert.Equal(t, "42", *resp.Meta.CallDuration)

	_, err = st.client.GetCall(simLocation, "unknown")
	assert.ErrorContains(t, err, "message unknown not found")
	assert.NotErrorIs(t, err, ldspec.ErrGHLUnauthorized)
}

func TestClientExportCalls(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	base := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	for i := range 7 {
		contactId := "c1"
		if i%3 == 0 {
			contactId = "c2"
		}
		require.NoError(t, st.repo.AddCall(simLocation, fmt.Sprintf("m%d", i), simCall(contactId, base.Add(time.Duration(i)*time.Hour))))
	}

	// readAll follows the cursor as the call imports do
	readAll := func(t *testing.T, export func(cursor *string) (*conv.ExportMessagesResponseDto, error)) []string {
		ids := []string{}
		var cursor *string
		for range 10 {
			resp, err := export(cursor)
			require.NoError(t, err)
			for _, m := range resp.Messages {
				ids = append(ids, m.Id)
			}
			if resp.NextCursor == nil {
				return ids
			}
			cursor = resp.NextCursor
		}
		t.Fatal("the export did not end")
		return nil
	}

	t.Run("all calls newest first", func(t *testing.T) {
		ids := readAll(t, func(cursor *string) (*conv.ExportMessagesResponseDto, error) {
			return st.client.ExportCalls(simLocation, cursor, 3, nil)
		})
		assert.Equal(t, []string{"m6", "m5", "m4", "m3", "m2", "m1", "m0"}, ids)
	})

	t.Run("from a start date", func(t *testing.T) {
		start := base.Add(4 * time.Hour).Format(time.RFC3339)
		ids := readAll(t, func(cursor *string) (*conv.ExportMessagesResponseDto, error) {
			return st.client.ExportCalls(simLocation, cursor, 2, &start)
		})
		assert.Equal(t, []string{"m6", "m5", "m4"}, ids)
	})

	t.Run("by contact", func(t *testing.T) {
		ids := readAll(t, func(cursor *string) (*conv.ExportMessagesResponseDto, error) {
			return st.client.ExportCallsByContactId(simLocation, cursor, 2, "c2")
		})
		assert.Equal(t, []string{"m6", "m3", "m0"}, ids)
	})

	t.Run("contact without calls", func(t *testing.T) {
		resp, err := st.client.ExportCallsByContactId(simLocation, nil, 10, "c9")
		require.NoError(t, err)
		assert.Empty(t, resp.Messages)
		assert.Nil(t, resp.NextCursor)
	})

	t.Run("invalid cursor", func(t *testing.T) {
		_, err := st.client.ExportCalls(simLocation, ldutils.Ptr("not-a-cursor"), 3, nil)
		assert.ErrorContains(t, err, `invalid cursor "not-a-cursor"`)
	})

	t.Run("invalid start date", func(t *testing.T) {
		_, err := st.client.ExportCalls(simLocation, nil, 3, ldutils.Ptr("2026-10-01"))
		assert.ErrorContains(t, err, "invalid startDate")
	})
}

func TestClientAddOutboundCall(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddContact(simLocation, simContact("c1")))
	date := time.Date(2026, 10, 20, 9, 30, 0, 0, time.UTC)
	status := conv.CallDataDTOStatusCompleted

	resp, err := st.client.AddOutboundCall(simLocation, conv.AddAnOutboundMessageJSONRequestBody{
		Type:                   conv.ProcessOutboundMessageBodyDtoTypeCall,
		ContactId:              ldutils.Ptr("c1"),
		ConversationProviderId: "provider1",
		Date:                   &date,
		Call:                   &conv.CallDataDTO{From: ldutils.Ptr("+15550000000"), To: ldutils.Ptr("+15550001111"), Status: &status},
	})
	require.NoError(t, err)
	assert.True(t, resp.Success)
	require.NotEmpty(t, resp.MessageId)
	assert.Equal(t, "c1", *resp.ContactId)
	assert.True(t, date.Equal(*resp.DateAdded))

	call, err := st.client.GetCall(simLocation, resp.MessageId)
	require.NoError(t, err)
	assert.Equal(t, "c1", call.ContactId)
	assert.Equal(t, conv.GetMessageResponseDtoDirectionOutbound, call.Direction)
	assert.Equal(t, conv.GetMessageResponseDtoMessageTypeTYPECALL, call.MessageType)
	assert.Equal(t, "+15550000000", *call.From)
	assert.Equal(t, "+15550001111", *call.To)
	assert.Equal(t, conv.MessageMetaCallStatusCompleted, *call.Meta.CallStatus)
	assert.Equal(t, "provider1", *call.ConversationProviderId)

	stored := st.repo.GetLocation(simCompany, simLocation).Calls
	require.Len(t, stored, 1, "the call is stored in GHL")
	assert.Equal(t, resp.MessageId, stored[0].Id)
	assert.Equal(t, date.Format(time.RFC3339), stored[0].DateAdded)
}

func TestClientAddOutboundCallErrors(t *testing.T) {
	st := newAuthorizedSimClientTest(t)

	_, err := st.client.AddOutboundCall(simLocation, conv.AddAnOutboundMessageJSONRequestBody{
		Type: conv.ProcessOutboundMessageBodyDtoTypeCall, ContactId: ldutils.Ptr("unknown"),
	})
	assert.ErrorContains(t, err, "contact unknown not found")

	_, err = st.client.AddOutboundCall(simLocation, conv.AddAnOutboundMessageJSONRequestBody{Type: conv.ProcessOutboundMessageBodyDtoTypeCall})
	assert.ErrorContains(t, err, "contactId is required")
}

func TestClientUploadFile(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddContact(simLocation, simContact("c1")))

	resp, err := st.client.UploadFile(simLocation, conv.UploadFilesDto{
		ContactId: "c1", LocationId: simLocation,
		AttachmentUrls: []string{"https://recorder.test/calls/c1.wav"},
	})
	require.NoError(t, err)
	require.Len(t, resp.UploadedFiles, 1)
	url, ok := resp.UploadedFiles["c1.wav"].(string)
	require.True(t, ok)
	assert.Contains(t, url, "https://simulation.ghl/location1/")

	// the uploaded url is attached to the registered call
	added, err := st.client.AddOutboundCall(simLocation, conv.AddAnOutboundMessageJSONRequestBody{
		Type: conv.ProcessOutboundMessageBodyDtoTypeCall, ContactId: ldutils.Ptr("c1"),
		Attachments: &[]string{url},
	})
	require.NoError(t, err)
	call, err := st.client.GetCall(simLocation, added.MessageId)
	require.NoError(t, err)
	assert.Equal(t, []string{url}, *call.Attachments)

	_, err = st.client.UploadFile(simLocation, conv.UploadFilesDto{ContactId: "c1", LocationId: simLocation})
	assert.ErrorContains(t, err, "attachmentUrls is required")
}

// ===== contacts =====

func TestClientGetContactById(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	contact := simContact("c1")
	contact.Tags = &[]string{"lead", "hot"}
	contact.Dnd = ldutils.Ptr(true)
	require.NoError(t, st.repo.AddContact(simLocation, contact))

	resp, err := st.client.GetContactById(simLocation, "c1")
	require.NoError(t, err)
	assert.Equal(t, "c1", *resp.Id)
	assert.Equal(t, "Name c1", *resp.FirstName)
	assert.Equal(t, "+1555c1", *resp.Phone)
	assert.Equal(t, []string{"lead", "hot"}, *resp.Tags)
	assert.True(t, *resp.Dnd)
	assert.Equal(t, simLocation, *resp.LocationId)

	_, err = st.client.GetContactById(simLocation, "unknown")
	assert.ErrorContains(t, err, "contact unknown not found")
}

func TestClientUpdateContactCustomField(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddContact(simLocation, simContact("c1")))
	require.NoError(t, st.repo.AddCustomField(simLocation, locs.CustomFieldSchema{Id: ldutils.Ptr("disposition")}))
	require.NoError(t, st.repo.AddCustomField(simLocation, locs.CustomFieldSchema{Id: ldutils.Ptr("notes")}))

	_, err := st.client.UpdateContactCustomField(simLocation, "c1", "disposition", "Interested")
	require.NoError(t, err)
	_, err = st.client.UpdateContactCustomField(simLocation, "c1", "notes", "call back friday")
	require.NoError(t, err)
	updated, err := st.client.UpdateContactCustomField(simLocation, "c1", "disposition", "Sold")
	require.NoError(t, err)
	assert.Equal(t, "c1", *updated.Id)

	expected := []interface{}{
		map[string]interface{}{"id": "disposition", "value": "Sold"},
		map[string]interface{}{"id": "notes", "value": "call back friday"},
	}
	assert.Equal(t, expected, updated.CustomFields)
	stored, err := st.client.GetContactById(simLocation, "c1")
	require.NoError(t, err)
	assert.Equal(t, expected, stored.CustomFields, "the value is kept in GHL")
	storedContacts := st.repo.GetLocation(simCompany, simLocation).Contacts
	require.Len(t, storedContacts, 1)
	assert.Equal(t, expected, storedContacts[0].CustomFields)
}

func TestClientUpdateContactCustomFieldErrors(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddContact(simLocation, simContact("c1")))
	require.NoError(t, st.repo.AddCustomField(simLocation, locs.CustomFieldSchema{Id: ldutils.Ptr("disposition")}))

	_, err := st.client.UpdateContactCustomField(simLocation, "c1", "unknown-field", "x")
	assert.ErrorContains(t, err, "custom field unknown-field not found")

	_, err = st.client.UpdateContactCustomField(simLocation, "unknown", "disposition", "x")
	assert.ErrorContains(t, err, "contact unknown not found")

	_, err = st.client.UpdateContactCustomField(simLocation, "c1", "disposition", make(chan int))
	assert.ErrorContains(t, err, "failed to create custom field value")
}

func TestClientSearchContacts(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	for i := range 1001 {
		require.NoError(t, st.repo.AddContact(simLocation, simContact(fmt.Sprintf("c%d", i))))
	}
	require.NoError(t, st.repo.AddContact("location2", simContact("other")))

	ids := []string{}
	pages := 0
	var cursor *ldspec.GHLContactSearchAfter
	for range 10 {
		page, err := st.client.SearchContacts(simLocation, cursor)
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		pages++
		for _, contact := range page {
			ids = append(ids, *contact.Id)
		}
		next := ldspec.GHLContactSearchAfter(*page[len(page)-1].SearchAfter)
		cursor = &next
	}
	assert.Equal(t, 3, pages, "pages of 500")
	require.Len(t, ids, 1001)
	assert.Equal(t, "c0", ids[0])
	assert.Equal(t, "c1000", ids[1000])
	assert.NotContains(t, ids, "other")

	_, err := st.client.SearchContacts(simLocation, &ldspec.GHLContactSearchAfter{float64(1), "unknown"})
	assert.ErrorContains(t, err, "invalid searchAfter")
}

func TestClientSearchContactsEmpty(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	result, err := st.client.SearchContacts(simLocation, nil)
	require.NoError(t, err)
	assert.Empty(t, result)
}

// ===== users =====

func TestClientSearchUsers(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddUser(simCompany, simLocation, users.UserSchema{Id: ldutils.Ptr("u1"), Name: ldutils.Ptr("One"), Email: ldutils.Ptr("one@test.com")}))
	require.NoError(t, st.repo.AddUser(simCompany, simLocation, users.UserSchema{Id: ldutils.Ptr("u2"), Name: ldutils.Ptr("Two")}))

	result, err := st.client.SearchUsers(simCompany, simLocation)
	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, "One", *result[0].Name)
	assert.Equal(t, "one@test.com", *result[0].Email)

	other, err := st.client.SearchUsers("company2", simLocation)
	require.NoError(t, err)
	assert.Empty(t, other)
}

func TestClientGetUserById(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddUser(simCompany, simLocation, users.UserSchema{
		Id: ldutils.Ptr("u1"), Name: ldutils.Ptr("One"), FirstName: ldutils.Ptr("First"), Phone: ldutils.Ptr("+1555"),
	}))

	user, err := st.client.GetUserById(simLocation, "u1")
	require.NoError(t, err)
	assert.Equal(t, "u1", *user.Id)
	assert.Equal(t, "One", *user.Name)
	assert.Equal(t, "First", *user.FirstName)
	assert.Equal(t, "+1555", *user.Phone)

	_, err = st.client.GetUserById(simLocation, "unknown")
	assert.ErrorContains(t, err, "failed to get user")
	assert.ErrorContains(t, err, "user unknown not found")
}

// ===== locations =====

func TestClientGetCustomFields(t *testing.T) {
	st := newAuthorizedSimClientTest(t)

	empty, err := st.client.GetCustomFields(simLocation)
	require.NoError(t, err)
	assert.NotNil(t, empty)
	assert.Empty(t, empty)

	require.NoError(t, st.repo.AddCustomField(simLocation, locs.CustomFieldSchema{Id: ldutils.Ptr("f1"), Name: ldutils.Ptr("Disposition"), DataType: ldutils.Ptr("TEXT")}))
	require.NoError(t, st.repo.AddCustomField(simLocation, locs.CustomFieldSchema{Id: ldutils.Ptr("f2"), Name: ldutils.Ptr("Notes")}))
	require.NoError(t, st.repo.AddCustomField("location2", locs.CustomFieldSchema{Id: ldutils.Ptr("f3")}))

	fields, err := st.client.GetCustomFields(simLocation)
	require.NoError(t, err)
	require.Len(t, fields, 2)
	assert.Equal(t, "Disposition", *fields[0].Name)
	assert.Equal(t, "TEXT", *fields[0].DataType)
	assert.Equal(t, simLocation, *fields[0].LocationId)
}

// ===== timeouts and rate limits =====

// TestClientTimeout serves a slow simulation on the next port, so the shared
// test server keeps answering without delay.
func TestClientTimeout(t *testing.T) {
	cfg := simTestConfig()
	cfg.SimulatorPort++
	cfg.SimulatorDelay = 200 * time.Millisecond
	slowRepo := ldghlapi.NewGHLApiServerSimulationRepo(cfg)
	require.NoError(t, slowRepo.AddInstalledLocation(simCompany, oauth.InstalledLocationSchema{UnderscoreId: simLocation}))
	require.NoError(t, slowRepo.AddLocationAuth(simCompany, simLocation, "location-jwt"))
	startSimServer(t, cfg, slowRepo)

	newClient := func(timeout time.Duration) ldghlapi.GHLApiClient {
		clientCfg := cfg
		clientCfg.ClientTimeout = timeout
		return newSimClient(t, clientCfg, &simResolver{locationJwt: "location-jwt"})
	}

	t.Run("answer slower than the timeout", func(t *testing.T) {
		start := time.Now()
		_, err := newClient(50 * time.Millisecond).GetPipelines(simLocation)
		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Less(t, time.Since(start), 180*time.Millisecond, "the call must stop at the timeout")
	})

	t.Run("answer within the timeout", func(t *testing.T) {
		_, err := newClient(time.Second).GetPipelines(simLocation)
		assert.NoError(t, err)
	})

	t.Run("each call has its own timeout", func(t *testing.T) {
		client := newClient(300 * time.Millisecond)
		for range 3 {
			_, err := client.GetCustomFields(simLocation)
			require.NoError(t, err)
		}
	})

	t.Run("each opportunities page has its own timeout", func(t *testing.T) {
		for i := range 1001 {
			require.NoError(t, slowRepo.AddOpportunity(simLocation, opp.SearchOpportunitiesResponseSchema{Id: ldutils.Ptr(fmt.Sprintf("o%d", i))}))
		}
		result, err := newClient(300 * time.Millisecond).SearchOpportunities(ldspec.GHLSearchOpportunitiesFilter{LocationId: simLocation})
		require.NoError(t, err, "3 pages of 200ms fit only with a timeout per page")
		assert.Len(t, result, 1001)
	})
}

func TestClientRateLimitPerLocation(t *testing.T) {
	st := newAuthorizedSimClientTest(t)
	require.NoError(t, st.repo.AddInstalledLocation(simCompany, oauth.InstalledLocationSchema{UnderscoreId: "location2"}))

	// the burst is immediate and each of the next 4 waits 1/RateLimit
	const extra = 4
	interval := time.Second / ldghlapi.RateLimit
	start := time.Now()
	for range ldghlapi.RateBurst + extra {
		_, err := st.client.GetCustomFields(simLocation)
		require.NoError(t, err)
	}
	assert.GreaterOrEqual(t, time.Since(start), (extra-1)*interval)

	// another location has its own limiter, so its burst is immediate
	start = time.Now()
	for range ldghlapi.RateBurst {
		_, err := st.client.GetCustomFields("location2")
		require.NoError(t, err)
	}
	assert.Less(t, time.Since(start), 150*time.Millisecond)
}

func TestClientRateLimitWaitBoundByTimeout(t *testing.T) {
	// past the burst a call waits 1/RateLimit, longer than the timeout
	timeout := time.Second / ldghlapi.RateLimit / 2
	st := newAuthorizedSimClientTest(t, func(cfg *ldspec.GHLTestConfig) { cfg.ClientTimeout = timeout })
	var err error
	calls := 0
	for range ldghlapi.RateBurst + 4 {
		calls++
		_, err = st.client.GetCustomFields(simLocation)
		if err != nil {
			break
		}
	}
	require.Error(t, err)
	assert.ErrorContains(t, err, "failed to wait for rate limiter")
	assert.LessOrEqual(t, calls, ldghlapi.RateBurst+1, "a call past the burst fails")
}

func TestClientNoServer(t *testing.T) {
	st := newSimClientTest(t, func(cfg *ldspec.GHLTestConfig) {
		cfg.SimulatorIPAddr = "127.0.0.1"
		cfg.SimulatorPort = 1
		cfg.ClientTimeout = time.Second
	})
	st.resolver.setTokens("agency-jwt", "location-jwt")
	_, err := st.client.GetPipelines(simLocation)
	require.Error(t, err)
	assert.NotErrorIs(t, err, ldspec.ErrGHLUnauthorized)
}

// ===== end to end =====

// TestClientAppFlow runs the flow of the app with the client: install the
// app, read the location, register a call and refresh the agency token.
func TestClientAppFlow(t *testing.T) {
	st := newSimClientTest(t)
	require.NoError(t, st.repo.AddPipeline(simLocation, opp.PipelinesResponseSchema{
		Id: ldutils.Ptr("p1"), Name: ldutils.Ptr("Sales"),
		Stages: &[]opp.PipelineStageResponseSchema{{Id: ldutils.Ptr("s1"), Name: ldutils.Ptr("New")}},
	}))
	require.NoError(t, st.repo.AddContact(simLocation, simContact("c1")))
	require.NoError(t, st.repo.AddOpportunity(simLocation, opp.SearchOpportunitiesResponseSchema{
		Id: ldutils.Ptr("o1"), PipelineId: ldutils.Ptr("p1"), PipelineStageId: ldutils.Ptr("s1"),
		Contact: &opp.SearchOpportunitiesContactResponseSchema{Id: ldutils.Ptr("c1")},
	}))
	require.NoError(t, st.repo.AddUser(simCompany, simLocation, users.UserSchema{Id: ldutils.Ptr("u1"), Name: ldutils.Ptr("One")}))
	require.NoError(t, st.repo.AddCustomField(simLocation, locs.CustomFieldSchema{Id: ldutils.Ptr("disposition")}))
	client := st.client

	// install and authorize the agency
	auth, err := client.SubmitOAuth(simCode)
	require.NoError(t, err)
	st.resolver.setTokens(*auth.AccessToken, "")
	installed, err := client.GetInstalledLocations(simCompany)
	require.NoError(t, err)
	require.Len(t, *installed.Locations, 1)
	locationToken, err := client.GetLocationToken(oauth.GetLocationAccessTokenFormdataRequestBody{CompanyId: simCompany, LocationId: simLocation})
	require.NoError(t, err)
	st.resolver.setTokens(*auth.AccessToken, *locationToken.AccessToken)

	// read the location data
	pipelines, err := client.GetPipelines(simLocation)
	require.NoError(t, err)
	require.Len(t, *pipelines.Pipelines, 1)
	opportunities, err := client.SearchOpportunities(ldspec.GHLSearchOpportunitiesFilter{
		LocationId: simLocation, PipelineId: ldutils.Ptr("p1"), StageId: ldutils.Ptr("s1"),
	})
	require.NoError(t, err)
	require.Len(t, opportunities, 1)
	assert.Equal(t, "c1", *opportunities[0].ContactId)
	found, err := client.SearchContacts(simLocation, nil)
	require.NoError(t, err)
	assert.Len(t, found, 1)
	usrs, err := client.SearchUsers(simCompany, simLocation)
	require.NoError(t, err)
	assert.Len(t, usrs, 1)
	fields, err := client.GetCustomFields(simLocation)
	require.NoError(t, err)
	assert.Len(t, fields, 1)

	// register a call with its recording and disposition
	uploaded, err := client.UploadFile(simLocation, conv.UploadFilesDto{ContactId: "c1", LocationId: simLocation, AttachmentUrls: []string{"https://recorder/c1.wav"}})
	require.NoError(t, err)
	recording := uploaded.UploadedFiles["c1.wav"].(string)
	date := time.Now().UTC().Truncate(time.Second)
	added, err := client.AddOutboundCall(simLocation, conv.AddAnOutboundMessageJSONRequestBody{
		Type: conv.ProcessOutboundMessageBodyDtoTypeCall, ContactId: ldutils.Ptr("c1"),
		ConversationProviderId: "provider1", Date: &date, Attachments: &[]string{recording},
	})
	require.NoError(t, err)
	exported, err := client.ExportCallsByContactId(simLocation, nil, 10, "c1")
	require.NoError(t, err)
	require.Len(t, exported.Messages, 1)
	assert.Equal(t, added.MessageId, exported.Messages[0].Id)
	assert.Equal(t, []string{recording}, *exported.Messages[0].Attachments)
	assert.Nil(t, exported.NextCursor)
	_, err = client.UpdateContactCustomField(simLocation, "c1", "disposition", "Interested")
	require.NoError(t, err)

	loc := st.repo.GetLocation(simCompany, simLocation)
	require.Len(t, loc.Calls, 1, "GHL has the call")
	assert.Equal(t, []interface{}{map[string]interface{}{"id": "disposition", "value": "Interested"}}, loc.Contacts[0].CustomFields,
		"GHL has the disposition")

	// refresh the agency token; the old refresh token stops working
	refreshed, err := client.RefreshToken(simCompany, *auth.RefreshToken, oauth.Company)
	require.NoError(t, err)
	assert.NotEqual(t, *auth.AccessToken, *refreshed.AccessToken)
	_, err = client.RefreshToken(simCompany, *auth.RefreshToken, oauth.Company)
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	st.resolver.setTokens(*refreshed.AccessToken, *locationToken.AccessToken)
	_, err = client.GetInstalledLocations(simCompany)
	assert.NoError(t, err, "the new agency token works")
}

// TestClientGeneratedData reads generated data through the client, knowing
// only the install code of the company, as the app does.
func TestClientGeneratedData(t *testing.T) {
	st := newSimClientTest(t)
	st.repo.GenerateData(ldspec.GHLDataSmall)
	install, loc := generatedLocation(t, st.repo)

	auth, err := st.client.SubmitOAuth(install.AuthCode)
	require.NoError(t, err)
	assert.Equal(t, install.CompanyId, *auth.CompanyId)
	assert.Equal(t, []string{install.LocationId}, *auth.ApprovedLocations)
	st.resolver.setTokens(*auth.AccessToken, "")

	installed, err := st.client.GetInstalledLocations(install.CompanyId)
	require.NoError(t, err)
	require.Len(t, *installed.Locations, 1)
	assert.Equal(t, loc.Installed.Name, (*installed.Locations)[0].Name)
	token, err := st.client.GetLocationToken(oauth.GetLocationAccessTokenFormdataRequestBody{CompanyId: install.CompanyId, LocationId: install.LocationId})
	require.NoError(t, err)
	st.resolver.setTokens(*auth.AccessToken, *token.AccessToken)

	pipelines, err := st.client.GetPipelines(install.LocationId)
	require.NoError(t, err)
	assert.Len(t, *pipelines.Pipelines, len(loc.Pipelines))
	opportunities, err := st.client.SearchOpportunities(ldspec.GHLSearchOpportunitiesFilter{LocationId: install.LocationId})
	require.NoError(t, err)
	assert.Len(t, opportunities, len(loc.Opportunities))
	found, err := st.client.SearchContacts(install.LocationId, nil)
	require.NoError(t, err)
	assert.Len(t, found, len(loc.Contacts))
	usrs, err := st.client.SearchUsers(install.CompanyId, install.LocationId)
	require.NoError(t, err)
	assert.Len(t, usrs, len(loc.Users))

	calls, err := st.client.ExportCalls(install.LocationId, nil, 10, nil)
	require.NoError(t, err)
	require.Len(t, calls.Messages, 10)
	assert.EqualValues(t, len(loc.Calls), calls.Total)
	assert.WithinDuration(t, time.Now(), mustParse(t, calls.Messages[0].DateAdded), 3*time.Minute, "the newest call is from now")

	fields, err := st.client.GetCustomFields(install.LocationId)
	require.NoError(t, err)
	var disposition string
	for _, field := range fields {
		if *field.Name == "Call Disposition" {
			disposition = *field.Id
		}
	}
	require.NotEmpty(t, disposition)
	_, err = st.client.UpdateContactCustomField(install.LocationId, *found[0].Id, disposition, "Interested")
	assert.NoError(t, err)
}
