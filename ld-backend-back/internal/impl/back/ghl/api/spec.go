package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/contacts"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	locs "ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	opp "ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/impl/back/ghl/api/users"
	"ld-backend/internal/spec"
)

type JwtResolver interface {
	AgencyJwt(companyId string) string
	LocationJwt(locationId string) string
}

// GHLApiClient calls the GHL REST API. Each request runs with the timeout of
// GHLApiClientConfig, which also bounds its wait on the rate limiter. The
// requests of a company or a location wait on a rate limiter of their own (5
// per second, bursts of 8), are authorized with the token the JwtResolver
// gives for it, and have their time recorded in the GHL request metrics. A 401 answer returns
// spec.ErrGHLUnauthorized; other failures return an error with the status
// and the GHL message.
type GHLApiClient interface {
	// RefreshToken exchanges the refresh token of the company for a new
	// access token of the user type.
	RefreshToken(companyId string, refreshToken string, uType oauth.GetAccessCodebodyDtoUserType) (*oauth.GetAccessCodeSuccessfulResponseDto, error)
	// SubmitOAuth exchanges the OAuth code of a new installation for an
	// access token of the user type; it waits on the general rate limiter.
	SubmitOAuth(code string) (*oauth.GetAccessCodeSuccessfulResponseDto, error)
	// GetInstalledLocations returns the locations of the company where the
	// app is installed, with the agency token.
	GetInstalledLocations(companyId string) (*oauth.GetInstalledLocationsSuccessfulResponseDto, error)
	// GetLocationToken gets a token for the location of the body with the
	// agency token of its company.
	GetLocationToken(body oauth.GetLocationAccessTokenFormdataRequestBody) (*oauth.GetLocationAccessTokenSuccessfulResponseDto, error)
	// GetPipelines returns the opportunities pipelines of the location.
	GetPipelines(locationId string) (*opp.GetPipelinesSuccessfulResponseDto, error)
	// SearchOpportunities returns all the opportunities of the filter
	// location that match the filter, reading every page of 500; each page
	// has its own timeout and waits on the location rate limiter, and the
	// requests are not recorded in the metrics.
	SearchOpportunities(filters ldspec.GHLSearchOpportunitiesFilter) ([]opp.SearchOpportunitiesResponseSchema, error)
	// GetCall returns the conversation message with the id, which may not
	// be a call.
	GetCall(locationId string, messageId string) (*conv.GetMessageResponseDto, error)
	// ExportCalls returns up to limit call messages of the location after
	// the cursor, nil for the first page, newest updated first; a start date
	// in RFC 3339 returns only the messages from it.
	ExportCalls(locationId string, cursor *string, limit int, startDate *string) (*conv.ExportMessagesResponseDto, error)
	// ExportCallsByContactId is ExportCalls for the call messages of the
	// contact, without a start date.
	ExportCallsByContactId(locationId string, cursor *string, limit int, contactId string) (*conv.ExportMessagesResponseDto, error)
	// AddOutboundCall adds the outbound message of the body, as a call, to
	// the contact conversation.
	AddOutboundCall(locationId string, body conv.AddAnOutboundMessageJSONRequestBody) (*conv.ProcessMessageResponseDto, error)
	// UploadFile uploads the attachment urls of the request to the contact
	// conversation and returns the GHL urls of the files.
	UploadFile(locationId string, req conv.UploadFilesDto) (*conv.UploadFilesResponseDto, error)
	// GetContactById returns the contact with the id.
	GetContactById(locationId string, contactId string) (*contacts.GetContectByIdSchema, error)
	// UpdateContactCustomField sets the custom field of the contact to the
	// value and returns the updated contact.
	UpdateContactCustomField(locationId string, contactId string, fieldId string, value interface{}) (*contacts.GetContectByIdSchema, error)
	// SearchContacts returns a page of up to 500 contacts of the location
	// after the cursor, nil for the first page.
	SearchContacts(locationId string, searchAfter *ldspec.GHLContactSearchAfter) ([]contacts.GetContectByIdSchema, error)
	// SearchUsers returns the users of the location in the company.
	SearchUsers(companyId string, locationId string) ([]users.UserSchema, error)
	// GetUserById returns the user with the id, with the location token.
	GetUserById(locationId string, userId string) (*users.UserSuccessfulResponseDto, error)
	// GetCustomFields returns the custom fields of every model of the
	// location; empty when there are none.
	GetCustomFields(locationId string) ([]locs.CustomFieldSchema, error)
}

// GHLApiServerHandler answers the requests of the GHL API server, as a mock
// of GHL in the tests. An *echo.HTTPError keeps its status and body,
// spec.ErrGHLUnauthorized is answered with 401 and any other error with 500.
type GHLApiServerHandler interface {
	AgencyAuth(jwt string) error
	LocationAuth(jwt string) (string, error)
	GetInstalledLocations(companyId string) ([]oauth.InstalledLocationSchema, error)
	GetLocationAccessToken(dto oauth.GetLocationAccessCodeBodyDto) (string, error)
	GetAccessToken(dto oauth.GetAccessCodebodyDto) (*oauth.GetAccessCodeSuccessfulResponseDto, error)
	GetPipelines(locationId string) ([]opp.PipelinesResponseSchema, error)
	SearchOpportunities(filter ldspec.GHLSearchOpportunitiesFilter, page int, limit int) (*opp.PostSearchSuccessfulResponseDto, error)
	ExportCalls(locationId string, cursor *string, limit int, startDate *string, contactId *string) (*conv.ExportMessagesResponseDto, error)
	AddOutboundCall(locationId string, body conv.AddAnOutboundMessageJSONRequestBody) (*conv.ProcessMessageResponseDto, error)
	UploadFiles(locationId string, req conv.UploadFilesDto) (*conv.UploadFilesResponseDto, error)
	GetCall(locationId string, messageId string) (*conv.GetMessageResponseDto, error)
	SearchContacts(locationId string, searchAfter *ldspec.GHLContactSearchAfter) ([]contacts.GetContectByIdSchema, error)
	GetContactById(locationId string, contactId string) (*contacts.GetContectByIdSchema, error)
	UpdateContact(locationId string, contactId string, body contacts.UpdateContactJSONRequestBody) (*contacts.GetContectByIdSchema, error)
	SearchUsers(companyId string, locationId string) (*users.SearchUserSuccessfulResponseDto, error)
	GetUserById(locationId string, userId string) (*users.UserSuccessfulResponseDto, error)
	GetCustomFields(locationId string) ([]locs.CustomFieldSchema, error)
}

// GHLSimulatedCompany is a company of the simulation with the OAuth codes
// it installs the app with.
type GHLSimulatedCompany struct {
	CompanyId string
	AuthCodes []string
	// Locations are the installed locations of the company, by location id;
	// only GetCompany fills them.
	Locations map[string]GHLSimulatedLocation
}

// GHLSimulatedLocation is a location of the simulation with its data; it is
// saved as is in the generated data files.
type GHLSimulatedLocation struct {
	CompanyId     string                                  `json:"companyId,omitempty"`
	Installed     oauth.InstalledLocationSchema           `json:"installed"`
	Pipelines     []opp.PipelinesResponseSchema           `json:"pipelines,omitempty"`
	Opportunities []opp.SearchOpportunitiesResponseSchema `json:"opportunities,omitempty"`
	Calls         []conv.GetMessageResponseDto            `json:"calls,omitempty"`
	Contacts      []contacts.GetContectByIdSchema         `json:"contacts,omitempty"`
	Users         []users.UserSchema                      `json:"users,omitempty"`
	CustomFields  []locs.CustomFieldSchema                `json:"customFields,omitempty"`
}

type GHLApiServerSimulationRepo interface {
	GHLApiServerHandler
	ClearAll()
	GenerateData(size ldspec.GHLDataSize)
	// ListCompanies returns the companies of the simulation, generated or
	// added, by company id, with their install codes.
	ListCompanies() []GHLSimulatedCompany
	// GetCompany returns the company with its install codes and a copy of
	// its installed locations; an empty company when it is unknown.
	GetCompany(companyId string) GHLSimulatedCompany
	// GetLocation returns a copy of the location installed for the company;
	// an empty location when it is unknown or of another company.
	GetLocation(companyId string, locationId string) GHLSimulatedLocation
	// GetLocationCompany returns the company the location is installed for;
	// empty when it is not installed.
	GetLocationCompany(locationId string) string
	SaveGeneratedData(file string) error
	LoadGeneratedData(file string, shiftDates bool) error
	AddAgencyCode(companyId string, authCode string) error
	AddAgencyAuth(companyId string, jwt string) error
	AddLocationAuth(companyId string, locationId string, jwt string) error
	AddInstalledLocation(companyId string, locations oauth.InstalledLocationSchema) error
	AddPipeline(locationId string, pipeline opp.PipelinesResponseSchema) error
	AddOpportunity(locationId string, opportunity opp.SearchOpportunitiesResponseSchema) error
	AddCall(locationId string, messageId string, call conv.GetMessageResponseDto) error
	AddContact(locationId string, contact contacts.GetContectByIdSchema) error
	AddUser(companyId string, locationId string, user users.UserSchema) error
	AddCustomField(locationId string, field locs.CustomFieldSchema) error
}

// GHLUserDataEncrypter encrypts the GHL user data as GHL gives it to the app
// pages.
type GHLUserDataEncrypter func(data *ldspec.GHLUserData) (string, error)

type GHLApiServer interface {
	Start() error
	IsRunning() bool
	Close() error
}
