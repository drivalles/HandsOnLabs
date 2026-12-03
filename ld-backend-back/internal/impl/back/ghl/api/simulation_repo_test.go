package ldghlapi_test

import (
	"fmt"
	ldghlapi "ld-backend/internal/impl/back/ghl/api"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	locs "ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	opp "ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/impl/back/ghl/api/users"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ===== setup =====

func TestSimulationSetupValidation(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	assert.Error(t, repo.AddAgencyCode("", "code"))
	assert.Error(t, repo.AddAgencyCode(sel.CompanyId, ""))
	assert.Error(t, repo.AddAgencyAuth(sel.CompanyId, ""))
	assert.Error(t, repo.AddLocationAuth(sel.CompanyId, "", "jwt"))
	assert.Error(t, repo.AddInstalledLocation(sel.CompanyId, oauth.InstalledLocationSchema{}))
	assert.Error(t, repo.AddPipeline(sel.LocationId, opp.PipelinesResponseSchema{}))
	assert.Error(t, repo.AddOpportunity(sel.LocationId, opp.SearchOpportunitiesResponseSchema{}))
	assert.Error(t, repo.AddCall(sel.LocationId, "", conv.GetMessageResponseDto{}))
	assert.Error(t, repo.AddContact(sel.LocationId, contacts.GetContectByIdSchema{}))
	assert.Error(t, repo.AddUser(sel.CompanyId, sel.LocationId, users.UserSchema{}))
	assert.Error(t, repo.AddCustomField(sel.LocationId, locs.CustomFieldSchema{}))
}

func TestSimulationOwnership(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)

	t.Run("auth code of another company", func(t *testing.T) {
		assert.ErrorContains(t, repo.AddAgencyCode("company2", sel.AuthCode), "already belongs")
	})

	t.Run("agency token of another company", func(t *testing.T) {
		require.NoError(t, repo.AddAgencyAuth(sel.CompanyId, "agency-jwt"))
		assert.ErrorContains(t, repo.AddAgencyAuth("company2", "agency-jwt"), "already belongs")
	})

	t.Run("location installed for another company", func(t *testing.T) {
		err := repo.AddInstalledLocation("company2", oauth.InstalledLocationSchema{UnderscoreId: sel.LocationId})
		assert.ErrorContains(t, err, "is installed for company "+sel.CompanyId)
	})

	t.Run("location token needs the location installed for the company", func(t *testing.T) {
		assert.Error(t, repo.AddLocationAuth("company2", sel.LocationId, "jwt"))
		assert.Error(t, repo.AddLocationAuth(sel.CompanyId, "not-installed", "jwt"))
		require.NoError(t, repo.AddLocationAuth(sel.CompanyId, sel.LocationId, "location-jwt"))
		require.NoError(t, repo.AddInstalledLocation(sel.CompanyId, oauth.InstalledLocationSchema{UnderscoreId: "location2"}))
		assert.ErrorContains(t, repo.AddLocationAuth(sel.CompanyId, "location2", "location-jwt"), "already belongs")
	})

	t.Run("user of another company", func(t *testing.T) {
		err := repo.AddUser("company2", sel.LocationId, users.UserSchema{Id: ldutils.Ptr("user1")})
		assert.ErrorContains(t, err, "belongs to company "+sel.CompanyId)
	})
}

func TestSimulationClearAll(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddAgencyAuth(sel.CompanyId, "agency-jwt"))
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))

	repo.ClearAll()

	assert.ErrorIs(t, repo.AgencyAuth("agency-jwt"), ldspec.ErrGHLUnauthorized)
	installed, err := repo.GetInstalledLocations(sel.CompanyId)
	require.NoError(t, err)
	assert.Empty(t, installed)
	_, err = repo.GetContactById(sel.LocationId, "c1")
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.GetAccessToken(codeGrant(sel.AuthCode))
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	assert.Empty(t, repo.ListCompanies())
	assert.Equal(t, ldghlapi.GHLSimulatedCompany{}, repo.GetCompany(sel.CompanyId))
	assert.Equal(t, ldghlapi.GHLSimulatedLocation{}, repo.GetLocation(sel.CompanyId, sel.LocationId))
}

func TestSimulationListCompanies(t *testing.T) {
	repo := newSimRepo(t)
	assert.NotNil(t, repo.ListCompanies())
	assert.Empty(t, repo.ListCompanies())

	require.NoError(t, repo.AddAgencyCode("company-b", "code-2"))
	require.NoError(t, repo.AddAgencyCode("company-b", "code-1"))
	require.NoError(t, repo.AddAgencyCode("company-a", "code-3"))
	// a company known only by its token has no codes
	require.NoError(t, repo.AddAgencyAuth("company-c", "agency-jwt"))

	expected := []ldghlapi.GHLSimulatedCompany{
		{CompanyId: "company-a", AuthCodes: []string{"code-3"}},
		{CompanyId: "company-b", AuthCodes: []string{"code-1", "code-2"}},
		{CompanyId: "company-c", AuthCodes: []string{}},
	}
	assert.Equal(t, expected, repo.ListCompanies(), "sorted by company, with sorted codes")

	// the list is a copy
	listed := repo.ListCompanies()
	listed[1].AuthCodes[0] = "changed"
	assert.Equal(t, expected, repo.ListCompanies())

	repo.ClearAll()
	assert.Empty(t, repo.ListCompanies())
}

// ===== simulation data =====

func TestSimulationGetCompany(t *testing.T) {
	repo := newSimRepo(t)
	assert.Equal(t, ldghlapi.GHLSimulatedCompany{}, repo.GetCompany("company-a"), "an unknown company is empty")

	require.NoError(t, repo.AddAgencyCode("company-a", "code-2"))
	require.NoError(t, repo.AddAgencyCode("company-a", "code-1"))
	require.NoError(t, repo.AddInstalledLocation("company-a", oauth.InstalledLocationSchema{UnderscoreId: "location-1", Name: "Location 1"}))
	require.NoError(t, repo.AddInstalledLocation("company-a", oauth.InstalledLocationSchema{UnderscoreId: "location-2", Name: "Location 2"}))
	require.NoError(t, repo.AddPipeline("location-1", opp.PipelinesResponseSchema{Id: ldutils.Ptr("pipeline-1")}))
	require.NoError(t, repo.AddInstalledLocation("company-b", oauth.InstalledLocationSchema{UnderscoreId: "location-3"}))
	// a location with data but not installed is not of the company
	require.NoError(t, repo.AddPipeline("location-4", opp.PipelinesResponseSchema{Id: ldutils.Ptr("pipeline-4")}))

	company := repo.GetCompany("company-a")
	assert.Equal(t, "company-a", company.CompanyId)
	assert.Equal(t, []string{"code-1", "code-2"}, company.AuthCodes)
	require.Len(t, company.Locations, 2)
	assert.Equal(t, "Location 1", company.Locations["location-1"].Installed.Name)
	assert.Equal(t, "company-a", company.Locations["location-1"].CompanyId)
	require.Len(t, company.Locations["location-1"].Pipelines, 1)
	assert.Equal(t, "pipeline-1", *company.Locations["location-1"].Pipelines[0].Id)
	assert.Equal(t, "Location 2", company.Locations["location-2"].Installed.Name)

	t.Run("a company without codes or locations", func(t *testing.T) {
		require.NoError(t, repo.AddAgencyAuth("company-c", "agency-jwt"))
		company := repo.GetCompany("company-c")
		assert.Equal(t, "company-c", company.CompanyId)
		assert.Equal(t, []string{}, company.AuthCodes)
		assert.Empty(t, company.Locations)
	})

	t.Run("the company is a copy", func(t *testing.T) {
		company := repo.GetCompany("company-a")
		company.AuthCodes[0] = "changed"
		*company.Locations["location-1"].Pipelines[0].Id = "changed"
		again := repo.GetCompany("company-a")
		assert.Equal(t, "code-1", again.AuthCodes[0])
		assert.Equal(t, "pipeline-1", *again.Locations["location-1"].Pipelines[0].Id)
	})
}

func TestSimulationGetLocationCompany(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	assert.Equal(t, sel.CompanyId, repo.GetLocationCompany(sel.LocationId))
	assert.Empty(t, repo.GetLocationCompany("unknown"))

	// a location with data but not installed has no company
	require.NoError(t, repo.AddContact("not-installed", simContact("c1")))
	assert.Empty(t, repo.GetLocationCompany("not-installed"))

	repo.ClearAll()
	assert.Empty(t, repo.GetLocationCompany(sel.LocationId))
}

func TestSimulationGetLocation(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))
	require.NoError(t, repo.AddPipeline(sel.LocationId, opp.PipelinesResponseSchema{Id: ldutils.Ptr("p1")}))
	require.NoError(t, repo.AddCall(sel.LocationId, "m1", simCall("c1", time.Now())))
	require.NoError(t, repo.AddUser(sel.CompanyId, sel.LocationId, users.UserSchema{Id: ldutils.Ptr("u1")}))
	require.NoError(t, repo.AddCustomField(sel.LocationId, locs.CustomFieldSchema{Id: ldutils.Ptr("f1")}))
	require.NoError(t, repo.AddOpportunity(sel.LocationId, opp.SearchOpportunitiesResponseSchema{Id: ldutils.Ptr("o1")}))

	loc := repo.GetLocation(sel.CompanyId, sel.LocationId)
	assert.Equal(t, sel.CompanyId, loc.CompanyId)
	assert.Equal(t, sel.LocationId, loc.Installed.UnderscoreId)
	require.Len(t, loc.Contacts, 1)
	assert.Equal(t, "Name c1", *loc.Contacts[0].FirstName)
	assert.Len(t, loc.Pipelines, 1)
	assert.Len(t, loc.Calls, 1)
	assert.Len(t, loc.Users, 1)
	assert.Len(t, loc.CustomFields, 1)
	assert.Len(t, loc.Opportunities, 1)

	t.Run("the location is a copy", func(t *testing.T) {
		*loc.Contacts[0].FirstName = "changed"
		loc.Pipelines = nil
		again := repo.GetLocation(sel.CompanyId, sel.LocationId)
		assert.Equal(t, "Name c1", *again.Contacts[0].FirstName)
		assert.Len(t, again.Pipelines, 1)
	})

	t.Run("follows the changes of the simulation", func(t *testing.T) {
		replaced := simContact("c1")
		replaced.FirstName = ldutils.Ptr("Bea")
		require.NoError(t, repo.AddContact(sel.LocationId, replaced))
		_, err := repo.AddOutboundCall(sel.LocationId, conv.AddAnOutboundMessageJSONRequestBody{
			Type: conv.ProcessOutboundMessageBodyDtoTypeCall, ContactId: ldutils.Ptr("c1"),
		})
		require.NoError(t, err)
		again := repo.GetLocation(sel.CompanyId, sel.LocationId)
		assert.Equal(t, "Bea", *again.Contacts[0].FirstName)
		assert.Len(t, again.Calls, 2)
	})

	tests := []struct {
		name       string
		companyId  string
		locationId string
	}{
		{name: "unknown location", companyId: sel.CompanyId, locationId: "missing"},
		{name: "location of another company", companyId: "other-company", locationId: sel.LocationId},
		{name: "no company", companyId: "", locationId: sel.LocationId},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, ldghlapi.GHLSimulatedLocation{}, repo.GetLocation(tt.companyId, tt.locationId))
		})
	}

	t.Run("data of a location not installed", func(t *testing.T) {
		require.NoError(t, repo.AddPipeline("location-x", opp.PipelinesResponseSchema{Id: ldutils.Ptr("pipeline-x")}))
		assert.Equal(t, ldghlapi.GHLSimulatedLocation{}, repo.GetLocation(sel.CompanyId, "location-x"))
	})
}

// ===== auth and oauth =====

func TestSimulationAuth(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddAgencyAuth(sel.CompanyId, "agency-jwt"))
	require.NoError(t, repo.AddLocationAuth(sel.CompanyId, sel.LocationId, "location-jwt"))

	assert.NoError(t, repo.AgencyAuth("agency-jwt"))
	assert.ErrorIs(t, repo.AgencyAuth("location-jwt"), ldspec.ErrGHLUnauthorized)

	locationId, err := repo.LocationAuth("location-jwt")
	require.NoError(t, err)
	assert.Equal(t, sel.LocationId, locationId)
	_, err = repo.LocationAuth("agency-jwt")
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
}

func TestSimulationAuthorizationCodeGrant(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)

	resp, err := repo.GetAccessToken(codeGrant(sel.AuthCode))
	require.NoError(t, err)
	assert.Equal(t, sel.CompanyId, *resp.CompanyId)
	assert.Equal(t, []string{sel.LocationId}, *resp.ApprovedLocations)
	assert.EqualValues(t, 86399, *resp.ExpiresIn)
	assert.Equal(t, "Bearer", *resp.TokenType)
	assert.Equal(t, "Company", *resp.UserType)
	require.NotEmpty(t, *resp.AccessToken)
	require.NotEmpty(t, *resp.RefreshToken)
	assert.NoError(t, repo.AgencyAuth(*resp.AccessToken), "the new token must authenticate")

	second, err := repo.GetAccessToken(codeGrant(sel.AuthCode))
	require.NoError(t, err)
	assert.NotEqual(t, *resp.AccessToken, *second.AccessToken, "every grant gives a new token")
}

func TestSimulationRefreshTokenGrant(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	first, err := repo.GetAccessToken(codeGrant(sel.AuthCode))
	require.NoError(t, err)

	refreshed, err := repo.GetAccessToken(refreshGrant(*first.RefreshToken))
	require.NoError(t, err)
	assert.Equal(t, sel.CompanyId, *refreshed.CompanyId)
	assert.NotEqual(t, *first.RefreshToken, *refreshed.RefreshToken)
	assert.NoError(t, repo.AgencyAuth(*refreshed.AccessToken))

	_, err = repo.GetAccessToken(refreshGrant(*first.RefreshToken))
	assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized, "a used refresh token is replaced")
	_, err = repo.GetAccessToken(refreshGrant(*refreshed.RefreshToken))
	assert.NoError(t, err)
}

func TestSimulationAccessTokenErrors(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)

	t.Run("wrong client secret", func(t *testing.T) {
		dto := codeGrant(sel.AuthCode)
		dto.ClientSecret = "wrong"
		_, err := repo.GetAccessToken(dto)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})

	t.Run("wrong client id", func(t *testing.T) {
		dto := codeGrant(sel.AuthCode)
		dto.ClientId = "wrong"
		_, err := repo.GetAccessToken(dto)
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})

	t.Run("unknown code", func(t *testing.T) {
		_, err := repo.GetAccessToken(codeGrant("unknown"))
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})

	t.Run("missing code", func(t *testing.T) {
		dto := codeGrant("")
		_, err := repo.GetAccessToken(dto)
		assertStatus(t, err, http.StatusBadRequest)
	})

	t.Run("unknown refresh token", func(t *testing.T) {
		_, err := repo.GetAccessToken(refreshGrant("unknown"))
		assert.ErrorIs(t, err, ldspec.ErrGHLUnauthorized)
	})

	t.Run("unsupported grant", func(t *testing.T) {
		dto := codeGrant(sel.AuthCode)
		dto.GrantType = oauth.ClientCredentials
		_, err := repo.GetAccessToken(dto)
		assertStatus(t, err, http.StatusBadRequest)
	})
}

func TestSimulationInstalledLocations(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddInstalledLocation(sel.CompanyId, oauth.InstalledLocationSchema{UnderscoreId: "location2", Name: "Two"}))
	require.NoError(t, repo.AddInstalledLocation("company2", oauth.InstalledLocationSchema{UnderscoreId: "location3"}))
	// installing again replaces the location
	require.NoError(t, repo.AddInstalledLocation(sel.CompanyId, oauth.InstalledLocationSchema{UnderscoreId: "location2", Name: "Renamed"}))

	result, err := repo.GetInstalledLocations(sel.CompanyId)
	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, sel.LocationId, result[0].UnderscoreId)
	assert.Equal(t, "Renamed", result[1].Name)

	unknown, err := repo.GetInstalledLocations("unknown")
	require.NoError(t, err)
	assert.Empty(t, unknown)
}

func TestSimulationLocationAccessToken(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)

	token, err := repo.GetLocationAccessToken(oauth.GetLocationAccessCodeBodyDto{CompanyId: sel.CompanyId, LocationId: sel.LocationId})
	require.NoError(t, err)
	locationId, err := repo.LocationAuth(token)
	require.NoError(t, err)
	assert.Equal(t, sel.LocationId, locationId)

	_, err = repo.GetLocationAccessToken(oauth.GetLocationAccessCodeBodyDto{CompanyId: "company2", LocationId: sel.LocationId})
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.GetLocationAccessToken(oauth.GetLocationAccessCodeBodyDto{CompanyId: sel.CompanyId, LocationId: "unknown"})
	assertStatus(t, err, http.StatusBadRequest)
}

// ===== opportunities =====

func TestSimulationPipelines(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddPipeline(sel.LocationId, opp.PipelinesResponseSchema{Id: ldutils.Ptr("p1"), Name: ldutils.Ptr("Sales")}))
	require.NoError(t, repo.AddPipeline(sel.LocationId, opp.PipelinesResponseSchema{Id: ldutils.Ptr("p1"), Name: ldutils.Ptr("Renamed")}))
	require.NoError(t, repo.AddPipeline("location2", opp.PipelinesResponseSchema{Id: ldutils.Ptr("p2")}))

	result, err := repo.GetPipelines(sel.LocationId)
	require.NoError(t, err)
	require.Len(t, result, 1)
	assert.Equal(t, "Renamed", *result[0].Name)
	assert.Equal(t, sel.LocationId, *result[0].LocationId, "the location is set on the pipeline")

	empty, err := repo.GetPipelines("unknown")
	require.NoError(t, err)
	assert.NotNil(t, empty)
	assert.Empty(t, empty)
}

func TestSimulationSearchOpportunitiesFilter(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	add := func(id, pipeline, stage string, assignedTo *string, contactId string) {
		require.NoError(t, repo.AddOpportunity(sel.LocationId, opp.SearchOpportunitiesResponseSchema{
			Id: &id, PipelineId: &pipeline, PipelineStageId: &stage, AssignedTo: assignedTo,
			Contact: &opp.SearchOpportunitiesContactResponseSchema{Id: &contactId},
		}))
	}
	add("o1", "p1", "s1", ldutils.Ptr("u1"), "c1")
	add("o2", "p1", "s2", nil, "c2")
	add("o3", "p2", "s1", ldutils.Ptr("u2"), "c1")
	require.NoError(t, repo.AddOpportunity("location2", opp.SearchOpportunitiesResponseSchema{Id: ldutils.Ptr("o4")}))

	tests := []struct {
		name   string
		filter ldspec.GHLSearchOpportunitiesFilter
		ids    []string
	}{
		{name: "location only", filter: ldspec.GHLSearchOpportunitiesFilter{}, ids: []string{"o1", "o2", "o3"}},
		{name: "pipeline", filter: ldspec.GHLSearchOpportunitiesFilter{PipelineId: ldutils.Ptr("p1")}, ids: []string{"o1", "o2"}},
		{name: "pipeline and stage", filter: ldspec.GHLSearchOpportunitiesFilter{PipelineId: ldutils.Ptr("p1"), StageId: ldutils.Ptr("s2")}, ids: []string{"o2"}},
		{name: "assigned to, skipping unassigned", filter: ldspec.GHLSearchOpportunitiesFilter{AssignedTo: ldutils.Ptr("u1")}, ids: []string{"o1"}},
		{name: "contact from the contact field", filter: ldspec.GHLSearchOpportunitiesFilter{ContactId: ldutils.Ptr("c1")}, ids: []string{"o1", "o3"}},
		{name: "opportunity id", filter: ldspec.GHLSearchOpportunitiesFilter{OpportunityId: ldutils.Ptr("o3")}, ids: []string{"o3"}},
		{name: "no match", filter: ldspec.GHLSearchOpportunitiesFilter{StageId: ldutils.Ptr("missing")}, ids: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filter.LocationId = sel.LocationId
			resp, err := repo.SearchOpportunities(tt.filter, 0, 500)
			require.NoError(t, err)
			ids := []string{}
			for _, o := range *resp.Opportunities {
				ids = append(ids, *o.Id)
			}
			assert.Equal(t, tt.ids, ids)
			assert.EqualValues(t, len(tt.ids), resp.Total)
		})
	}
}

func TestSimulationSearchOpportunitiesPages(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	for i := range 7 {
		require.NoError(t, repo.AddOpportunity(sel.LocationId, opp.SearchOpportunitiesResponseSchema{Id: ldutils.Ptr(fmt.Sprintf("o%d", i))}))
	}
	filter := ldspec.GHLSearchOpportunitiesFilter{LocationId: sel.LocationId}

	sizes := []int{}
	for page := range 4 {
		resp, err := repo.SearchOpportunities(filter, page, 3)
		require.NoError(t, err)
		assert.EqualValues(t, 7, resp.Total, "the total counts every match")
		sizes = append(sizes, len(*resp.Opportunities))
	}
	assert.Equal(t, []int{3, 3, 1, 0}, sizes)

	_, err := repo.SearchOpportunities(filter, -1, 3)
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.SearchOpportunities(filter, 0, 0)
	assertStatus(t, err, http.StatusBadRequest)
}

// ===== conversations =====

func TestSimulationExportCalls(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	base := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	for i := range 5 {
		contactId := "c1"
		if i%2 == 1 {
			contactId = "c2"
		}
		require.NoError(t, repo.AddCall(sel.LocationId, fmt.Sprintf("m%d", i), simCall(contactId, base.Add(time.Duration(i)*time.Hour))))
	}

	ids := func(resp *conv.ExportMessagesResponseDto) []string {
		result := []string{}
		for _, m := range resp.Messages {
			result = append(result, m.Id)
		}
		return result
	}

	t.Run("pages newest first", func(t *testing.T) {
		page1, err := repo.ExportCalls(sel.LocationId, nil, 2, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, []string{"m4", "m3"}, ids(page1))
		assert.EqualValues(t, 5, page1.Total)
		require.NotNil(t, page1.NextCursor)

		page2, err := repo.ExportCalls(sel.LocationId, page1.NextCursor, 2, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, []string{"m2", "m1"}, ids(page2))

		page3, err := repo.ExportCalls(sel.LocationId, page2.NextCursor, 2, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, []string{"m0"}, ids(page3))
		assert.Nil(t, page3.NextCursor, "no cursor after the last call")
	})

	t.Run("by contact, the limit counts only its calls", func(t *testing.T) {
		resp, err := repo.ExportCalls(sel.LocationId, nil, 2, nil, ldutils.Ptr("c1"))
		require.NoError(t, err)
		assert.Equal(t, []string{"m4", "m2"}, ids(resp))
		assert.EqualValues(t, 3, resp.Total)
		assert.NotNil(t, resp.NextCursor)
	})

	t.Run("from a start date", func(t *testing.T) {
		start := base.Add(3 * time.Hour).Format(time.RFC3339)
		resp, err := repo.ExportCalls(sel.LocationId, nil, 10, &start, nil)
		require.NoError(t, err)
		assert.Equal(t, []string{"m4", "m3"}, ids(resp))
	})

	t.Run("invalid parameters", func(t *testing.T) {
		_, err := repo.ExportCalls(sel.LocationId, ldutils.Ptr("abc"), 10, nil, nil)
		assertStatus(t, err, http.StatusBadRequest)
		_, err = repo.ExportCalls(sel.LocationId, nil, 10, ldutils.Ptr("yesterday"), nil)
		assertStatus(t, err, http.StatusBadRequest)
		_, err = repo.ExportCalls(sel.LocationId, nil, 0, nil, nil)
		assertStatus(t, err, http.StatusBadRequest)
	})
}

func TestSimulationGetCall(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddCall(sel.LocationId, "m1", simCall("c1", time.Now())))

	call, err := repo.GetCall(sel.LocationId, "m1")
	require.NoError(t, err)
	assert.Equal(t, "m1", call.Id)
	assert.Equal(t, sel.LocationId, call.LocationId)
	assert.Equal(t, conv.GetMessageResponseDtoMessageTypeTYPECALL, call.MessageType, "a call gets the call type by default")

	_, err = repo.GetCall("location2", "m1")
	assertStatus(t, err, http.StatusBadRequest)
}

func TestSimulationAddOutboundCall(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))
	date := time.Date(2026, 10, 20, 9, 30, 0, 0, time.UTC)
	status := conv.CallDataDTOStatusCompleted

	resp, err := repo.AddOutboundCall(sel.LocationId, conv.AddAnOutboundMessageJSONRequestBody{
		Type:                   conv.ProcessOutboundMessageBodyDtoTypeCall,
		ContactId:              ldutils.Ptr("c1"),
		ConversationProviderId: "provider1",
		Date:                   &date,
		Attachments:            &[]string{"https://simulation.ghl/rec.wav"},
		Call:                   &conv.CallDataDTO{From: ldutils.Ptr("+1000"), To: ldutils.Ptr("+2000"), Status: &status},
	})
	require.NoError(t, err)
	assert.True(t, resp.Success)

	call, err := repo.GetCall(sel.LocationId, resp.MessageId)
	require.NoError(t, err)
	assert.Equal(t, "c1", call.ContactId)
	assert.Equal(t, conv.GetMessageResponseDtoDirectionOutbound, call.Direction)
	assert.Equal(t, date.Format(time.RFC3339), call.DateAdded)
	assert.Equal(t, "+1000", *call.From)
	assert.Equal(t, "+2000", *call.To)
	assert.Equal(t, conv.MessageMetaCallStatusCompleted, *call.Meta.CallStatus)
	assert.Equal(t, "provider1", *call.ConversationProviderId)
	assert.Equal(t, []string{"https://simulation.ghl/rec.wav"}, *call.Attachments)

	exported, err := repo.ExportCalls(sel.LocationId, nil, 10, nil, ldutils.Ptr("c1"))
	require.NoError(t, err)
	assert.Len(t, exported.Messages, 1, "the registered call is exported")
}

func TestSimulationAddOutboundCallErrors(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))

	_, err := repo.AddOutboundCall(sel.LocationId, conv.AddAnOutboundMessageJSONRequestBody{Type: conv.ProcessOutboundMessageBodyDtoTypeCall})
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.AddOutboundCall(sel.LocationId, conv.AddAnOutboundMessageJSONRequestBody{Type: conv.ProcessOutboundMessageBodyDtoTypeCall, ContactId: ldutils.Ptr("unknown")})
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.AddOutboundCall(sel.LocationId, conv.AddAnOutboundMessageJSONRequestBody{Type: conv.ProcessOutboundMessageBodyDtoType("SMS"), ContactId: ldutils.Ptr("c1")})
	assertStatus(t, err, http.StatusBadRequest)
}

func TestSimulationUploadFiles(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	resp, err := repo.UploadFiles(sel.LocationId, conv.UploadFilesDto{
		ContactId: "c1", LocationId: sel.LocationId,
		AttachmentUrls: []string{"https://recorder/a.wav", "b.wav"},
	})
	require.NoError(t, err)
	require.Len(t, resp.UploadedFiles, 2)
	assert.Contains(t, resp.UploadedFiles["a.wav"], "https://simulation.ghl/"+sel.LocationId+"/")
	assert.Contains(t, resp.UploadedFiles["b.wav"], "/b.wav")

	_, err = repo.UploadFiles(sel.LocationId, conv.UploadFilesDto{ContactId: "c1"})
	assertStatus(t, err, http.StatusBadRequest)
}

// ===== contacts =====

func TestSimulationGetContactById(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))

	contact, err := repo.GetContactById(sel.LocationId, "c1")
	require.NoError(t, err)
	assert.Equal(t, "Name c1", *contact.FirstName)
	assert.Equal(t, sel.LocationId, *contact.LocationId)

	_, err = repo.GetContactById("location2", "c1")
	assertStatus(t, err, http.StatusBadRequest)
}

func TestSimulationSearchContacts(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	for i := range 1001 {
		require.NoError(t, repo.AddContact(sel.LocationId, simContact(fmt.Sprintf("c%d", i))))
	}

	total := 0
	pages := 0
	var cursor *ldspec.GHLContactSearchAfter
	for {
		page, err := repo.SearchContacts(sel.LocationId, cursor)
		require.NoError(t, err)
		if len(page) == 0 {
			break
		}
		if pages == 0 {
			assert.Equal(t, "c0", *page[0].Id)
		}
		total += len(page)
		pages++
		last := ldspec.GHLContactSearchAfter(*page[len(page)-1].SearchAfter)
		cursor = &last
	}
	assert.Equal(t, 1001, total)
	assert.Equal(t, 3, pages, "pages of 500")

	_, err := repo.SearchContacts(sel.LocationId, &ldspec.GHLContactSearchAfter{float64(1), "unknown"})
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.SearchContacts(sel.LocationId, &ldspec.GHLContactSearchAfter{})
	assertStatus(t, err, http.StatusBadRequest)
}

func TestSimulationUpdateContact(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))
	require.NoError(t, repo.AddCustomField(sel.LocationId, locs.CustomFieldSchema{Id: ldutils.Ptr("disposition")}))
	require.NoError(t, repo.AddCustomField(sel.LocationId, locs.CustomFieldSchema{Id: ldutils.Ptr("notes")}))

	update := func(fieldId string, value string) (*contacts.GetContectByIdSchema, error) {
		return repo.UpdateContact(sel.LocationId, "c1", customFieldUpdate(t, fieldId, value))
	}

	_, err := update("disposition", "Interested")
	require.NoError(t, err)
	_, err = update("notes", "call back")
	require.NoError(t, err)
	updated, err := update("disposition", "Sold")
	require.NoError(t, err)

	expected := []map[string]interface{}{
		{"id": "disposition", "value": "Sold"},
		{"id": "notes", "value": "call back"},
	}
	assert.Equal(t, expected, updated.CustomFields)
	stored, err := repo.GetContactById(sel.LocationId, "c1")
	require.NoError(t, err)
	assert.Equal(t, expected, stored.CustomFields, "the update is stored")

	_, err = update("unknown-field", "x")
	assertStatus(t, err, http.StatusBadRequest)
	_, err = repo.UpdateContact(sel.LocationId, "unknown", contacts.UpdateContactJSONRequestBody{})
	assertStatus(t, err, http.StatusBadRequest)

	t.Run("only the custom fields are updated", func(t *testing.T) {
		_, err := repo.UpdateContact(sel.LocationId, "c1", contacts.UpdateContactJSONRequestBody{FirstName: ldutils.Ptr("Changed")})
		require.NoError(t, err)
		stored, err := repo.GetContactById(sel.LocationId, "c1")
		require.NoError(t, err)
		assert.Equal(t, "Name c1", *stored.FirstName)
	})
}

// ===== users and custom fields =====

func TestSimulationUsers(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddUser(sel.CompanyId, sel.LocationId, users.UserSchema{Id: ldutils.Ptr("u1"), Name: ldutils.Ptr("One"), Email: ldutils.Ptr("one@test.com")}))
	require.NoError(t, repo.AddUser(sel.CompanyId, sel.LocationId, users.UserSchema{Id: ldutils.Ptr("u2"), Name: ldutils.Ptr("Two")}))

	resp, err := repo.SearchUsers(sel.CompanyId, sel.LocationId)
	require.NoError(t, err)
	require.Len(t, *resp.Users, 2)
	assert.EqualValues(t, 2, *resp.Count)

	other, err := repo.SearchUsers("company2", sel.LocationId)
	require.NoError(t, err)
	assert.Empty(t, *other.Users, "the users of a location are only found with its company")

	user, err := repo.GetUserById(sel.LocationId, "u1")
	require.NoError(t, err)
	assert.Equal(t, "One", *user.Name)
	assert.Equal(t, "one@test.com", *user.Email)

	_, err = repo.GetUserById(sel.LocationId, "unknown")
	assertStatus(t, err, http.StatusBadRequest)
}

func TestSimulationCustomFields(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddCustomField(sel.LocationId, locs.CustomFieldSchema{Id: ldutils.Ptr("f1"), Name: ldutils.Ptr("Disposition")}))

	fields, err := repo.GetCustomFields(sel.LocationId)
	require.NoError(t, err)
	require.Len(t, fields, 1)
	assert.Equal(t, sel.LocationId, *fields[0].LocationId)

	fields[0].Name = ldutils.Ptr("changed by the caller")
	again, err := repo.GetCustomFields(sel.LocationId)
	require.NoError(t, err)
	assert.Equal(t, "Disposition", *again[0].Name, "answers do not share the stored data")
}

// ===== behavior =====

func TestSimulationDelay(t *testing.T) {
	cfg := simTestConfig()
	cfg.SimulatorDelay = 50 * time.Millisecond
	repo := ldghlapi.NewGHLApiServerSimulationRepo(cfg)
	sel := installSim(t, repo)
	start := time.Now()
	_, err := repo.GetPipelines(sel.LocationId)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, time.Since(start), 50*time.Millisecond)

	start = time.Now()
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))
	assert.Less(t, time.Since(start), 50*time.Millisecond, "the setup has no delay")
}

func TestSimulationConcurrentUse(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = repo.AddContact(sel.LocationId, simContact(fmt.Sprintf("x%d", i)))
			_, _ = repo.SearchContacts(sel.LocationId, nil)
			_, _ = repo.AddOutboundCall(sel.LocationId, conv.AddAnOutboundMessageJSONRequestBody{
				Type: conv.ProcessOutboundMessageBodyDtoTypeCall, ContactId: ldutils.Ptr("c1"),
			})
			_, _ = repo.GetAccessToken(codeGrant(sel.AuthCode))
		}()
	}
	wg.Wait()
	exported, err := repo.ExportCalls(sel.LocationId, nil, 100, nil, nil)
	require.NoError(t, err)
	assert.Len(t, exported.Messages, 20)
}
