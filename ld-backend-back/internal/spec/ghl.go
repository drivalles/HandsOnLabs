package ldspec

import (
	"errors"
	"time"
)

// GHL_OFFICIAL_API_BASE_URL is the base url of the GoHighLevel (LeadConnector)
// API.
const GHL_OFFICIAL_API_BASE_URL = "https://services.leadconnectorhq.com"

var (
	// ErrGHLInvalidEncryptedData is returned when the user data sent by GHL
	// cannot be decrypted or parsed.
	ErrGHLInvalidEncryptedData = errors.New("invalid encrypted GHL data")
	// ErrGHLUnauthorized is returned when the GHL API answers 401 for the
	// token used.
	ErrGHLUnauthorized = errors.New("unauthorized access to GHL")
	// ErrGHLUnapprovedLocation is returned when the location is not one of
	// the installed locations of the company.
	ErrGHLUnapprovedLocation = errors.New("unapproved location for GHL")
)

type GHLInstallType string

const (
	GHLInstallTypeCompany  = "company"
	GHLInstallTypeLocation = "location"
)

type GHLCompany struct {
	CompanyId       string
	Name            string
	InstallAuthCode *string
	AccessToken     *string
	RefreshToken    *string
	UserId          *string
	ExpiresIn       *int64
	CreatedAt       time.Time
}

type GHLLocation struct {
	CompanyId       string
	LocationId      string
	Name            string
	AccessToken     *string
	RefreshToken    *string
	InstallType     GHLInstallType
	UserId          *string
	InstallAuthCode *string
	ExpiresIn       *int64
	CreatedAt       time.Time
}

type GHLInstallResponse struct {
	Location    *GHLLocation
	Company     *GHLCompany
	InstallType GHLInstallType
}

// GHLStage is a stage of a GHL pipeline.
type GHLStage struct {
	// Id is the GHL stage id.
	Id string
	// Name is the name of the stage.
	Name string
}

// GHLPipeline is a GHL opportunities pipeline.
type GHLPipeline struct {
	// Id is the GHL pipeline id.
	Id string `json:"id"`
	// LocationId is the GHL location of the pipeline.
	LocationId string `json:"locationId"`
	// Name is the name of the pipeline.
	Name string `json:"name"`
	// Stages are the stages of the pipeline, in the GHL order.
	Stages []GHLStage `json:"stages"`
}

// GHLCall is a call message of a GHL conversation.
type GHLCall struct {
	// Id is the GHL message id of the call.
	Id string
	// ContactId is the GHL contact of the call.
	ContactId string
	// Time is when the call was added in GHL.
	Time *time.Time
	// Duration is the length of the call in seconds.
	Duration int
	// UserId is the GHL user who made or took the call.
	UserId *string
	// From is the number that made the call.
	From *string
	// To is the number that was called.
	To *string
	// MessageType is the GHL message type, one of the call types.
	MessageType string
	// Outbound tells whether the call was made to the contact.
	Outbound bool
	// Status is the GHL call status, as completed.
	Status *string
}

// GHLOpportunity is a GHL opportunity, a contact placed in a pipeline stage.
type GHLOpportunity struct {
	// Id is the GHL opportunity id.
	Id string `json:"id"`
	// PipelineId is the GHL pipeline of the opportunity.
	PipelineId string `json:"pipelineId"`
	// Stage is the GHL stage id of the opportunity.
	Stage string `json:"stageId"`
	// AssignedTo is the GHL user who owns the opportunity.
	AssignedTo *string `json:"assignedTo"`
	// Status is the GHL status of the opportunity, as open or won.
	Status string `json:"status"`
	// Contact is the contact of the opportunity.
	Contact *GHLContact `json:"contact"`
	// CreatedAt is when the opportunity was created in GHL.
	CreatedAt *time.Time `json:"createdAt"`
}

// GHLContact is a GHL contact, the lead to call.
type GHLContact struct {
	// Id is the GHL contact id.
	Id string `json:"contactId"`
	// PhoneNumber is the phone of the contact as GHL sends it.
	PhoneNumber string `json:"phoneNumber"`
	// FirstName is the first name of the contact.
	FirstName string `json:"firstName"`
	// LastName is the last name of the contact.
	LastName string `json:"lastName"`
	// Tags are the GHL tags of the contact.
	Tags []string `json:"tags"`
	// DateAdded is when the contact was added in GHL.
	DateAdded *time.Time `json:"dateAdded"`
	// DND tells whether the contact must not be called, by its do not
	// disturb flag or an active call DND setting.
	DND *bool `json:"dnd"`
}

// GHLCustomField is a custom field of a GHL location.
type GHLCustomField struct {
	// Id is the GHL custom field id.
	Id *string `json:"id"`
	// Name is the display name of the field.
	Name *string `json:"name"`
	// Model is the GHL object the field belongs to, as contact or
	// opportunity.
	Model *string `json:"model"`
	// FieldKey is the key of the field used in the GHL templates.
	FieldKey *string `json:"fieldKey"`
	// Placeholder is the placeholder text of the field.
	Placeholder *string `json:"placeholder"`
	// DataType is the GHL data type of the field, as TEXT or SINGLE_OPTIONS.
	DataType *string `json:"dataType"`
	// Position is the order of the field in the GHL forms.
	Position *int `json:"position"`
	// DocumentType is the GHL document type of the field.
	DocumentType *string `json:"documentType"`
	// ParentId is the GHL folder of the field.
	ParentId *string `json:"parentId"`
	// LocationId is the GHL location of the field.
	LocationId *string `json:"locationId"`
	// DateAdded is when the field was created.
	DateAdded *time.Time `json:"dateAdded"`
	// Standard tells whether the field is a GHL standard field.
	Standard *bool `json:"standard"`
	// Scopes are the GHL scopes of the field.
	Scopes *[]interface{} `json:"scopes"`
	// PicklistOptions are the options of a list field.
	PicklistOptions *[]string `json:"picklistOptions"`
}

// GHLUserData is a GHL user, from the encrypted data GHL sends to the app
// pages or from a users search.
type GHLUserData struct {
	// ActiveLocation is the location the user has open in GHL.
	ActiveLocation *string `json:"activeLocation"`
	// CompanyId is the GHL company (agency) of the user.
	CompanyId *string `json:"companyId"`
	// Email is the email of the user.
	Email *string `json:"email"`
	// IsAgencyOwner tells whether the user owns the agency.
	IsAgencyOwner *bool `json:"isAgencyOwner"`
	// Role is the GHL role of the user, as admin or user.
	Role *string `json:"role"`
	// Type is the GHL type of the user, as agency or account.
	Type *string `json:"type"`
	// UserId is the GHL user id.
	UserId *string `json:"userId"`
	// UserName is the display name of the user.
	UserName *string `json:"userName"`
	// VersionId is the app version the user has.
	VersionId *string `json:"versionId"`
}

// GHLSearchOpportunitiesFilter selects the opportunities to search; nil
// fields are not filtered.
type GHLSearchOpportunitiesFilter struct {
	// LocationId is the location to search; empty means the location of the
	// service, and another location is an error.
	LocationId string `json:"locationId"`
	// PipelineId selects the opportunities of the pipeline.
	PipelineId *string `json:"pipelineId"`
	// StageId selects the opportunities in the stage.
	StageId *string `json:"stageId"`
	// AssignedTo selects the opportunities of the GHL user.
	AssignedTo *string `json:"assignedTo"`
	// ContactId selects the opportunities of the contact.
	ContactId *string `json:"contactId"`
	// OpportunityId selects a single opportunity.
	OpportunityId *string `json:"opportunityId"`
}

// GHLContactEvent is the webhook GHL sends when a contact is created,
// updated or deleted, or its tags or DND change.
type GHLContactEvent struct {
	// AppId is the id of the marketplace app.
	AppId *string `json:"appId,omitempty"`
	// Address is the street address of the contact.
	Address string `json:"address"`
	// City is the city of the contact.
	City string `json:"city"`
	// CompanyName is the business name of the contact.
	CompanyName string `json:"companyName"`
	// Source is where the contact came from.
	Source string `json:"source"`
	//DateOfBirth      string                 `json:"dateOfBirth"`
	// DND tells whether the contact has do not disturb on.
	DND bool `json:"dnd"`
	// Email is the email of the contact.
	Email string `json:"email"`
	// Name is the full name of the contact.
	Name string `json:"name"`
	// PostalCode is the postal code of the contact.
	PostalCode string `json:"postalCode"`
	// State is the state of the contact.
	State string `json:"state"`
	// Website is the website of the contact.
	Website string `json:"website"`
	// Attachments are the files of the contact.
	Attachments []interface{} `json:"attachments"`
	// AssignedTo is the GHL user who owns the contact.
	AssignedTo string `json:"assignedTo"`
	// DateAdded is when the contact was added, in RFC 3339.
	DateAdded *string `json:"dateAdded,omitempty"`
	// Country is the country of the contact.
	Country *string `json:"country,omitempty"`
	// FirstName is the first name of the contact.
	FirstName *string `json:"firstName,omitempty"`
	// Id is the GHL contact id.
	Id *string `json:"id,omitempty"`
	// LastName is the last name of the contact.
	LastName *string `json:"lastName,omitempty"`
	// LocationId is the GHL location of the contact.
	LocationId *string `json:"locationId,omitempty"`
	// Phone is the phone of the contact.
	Phone *string `json:"phone,omitempty"`
	// PhoneLabel is the label of the phone, as mobile.
	PhoneLabel *string `json:"phoneLabel,omitempty"`
	// Tags are the GHL tags of the contact.
	Tags *[]string `json:"tags,omitempty"`
	// Timestamp is when GHL sent the event.
	Timestamp *string `json:"timestamp,omitempty"`
	// Type is the GHL event type, as ContactCreate.
	Type *string `json:"type,omitempty"`
	// VersionId is the app version of the location.
	VersionId *string `json:"versionId,omitempty"`
	// WebhookId is the id of the webhook delivery.
	WebhookId *string `json:"webhookId,omitempty"`
	// DndSettings are the DND settings per channel, as Call.
	DndSettings map[string]interface{} `json:"dndSettings,omitempty"`
	// Event is the event name.
	Event *string `json:"event,omitempty"`
	// AdditionalPhones are the other phones of the contact.
	AdditionalPhones []interface{} `json:"additionalPhones,omitempty"`
}

// GHLOpportunityEvent is the webhook GHL sends when an opportunity is
// created, updated, deleted, or its stage, status, owner or value change.
type GHLOpportunityEvent struct {
	// AppId is the id of the marketplace app.
	AppId *string `json:"appId,omitempty"`
	// ContactId is the GHL contact of the opportunity.
	ContactId *string `json:"contactId,omitempty"`
	// DateAdded is when the opportunity was added, in RFC 3339.
	DateAdded *string `json:"dateAdded,omitempty"`
	// Event is the event name.
	Event *string `json:"event,omitempty"`
	// Id is the GHL opportunity id.
	Id *string `json:"id,omitempty"`
	// LocationId is the GHL location of the opportunity.
	LocationId *string `json:"locationId,omitempty"`
	// MonetaryValue is the value of the opportunity.
	MonetaryValue *float64 `json:"monetaryValue,omitempty"`
	// Name is the name of the opportunity.
	Name *string `json:"name,omitempty"`
	// PipelineId is the GHL pipeline of the opportunity.
	PipelineId *string `json:"pipelineId,omitempty"`
	// PipelineStageId is the GHL stage of the opportunity.
	PipelineStageId *string `json:"pipelineStageId,omitempty"`
	// Status is the GHL status of the opportunity, as open or won.
	Status *string `json:"status,omitempty"`
	// Timestamp is when GHL sent the event.
	Timestamp *string `json:"timestamp,omitempty"`
	// Type is the GHL event type, as OpportunityCreate.
	Type *string `json:"type,omitempty"`
	// VersionId is the app version of the location.
	VersionId *string `json:"versionId,omitempty"`
	// WebhookId is the id of the webhook delivery.
	WebhookId *string `json:"webhookId,omitempty"`
}

// GHLOutboundMessageEvent is the webhook GHL sends when a message, as a
// call, is sent from a conversation.
type GHLOutboundMessageEvent struct {
	// AppId is the id of the marketplace app.
	AppId *string `json:"appId,omitempty"`
	// Attachments are the urls of the message files, as a call recording.
	Attachments []string `json:"attachments,omitempty"`
	// CallDuration is the length of a call in seconds.
	CallDuration *int `json:"callDuration,omitempty"`
	// CallStatus is the GHL status of a call, as completed.
	CallStatus *string `json:"callStatus,omitempty"`
	// ContactId is the GHL contact of the message.
	ContactId *string `json:"contactId,omitempty"`
	// ConversationId is the GHL conversation of the message.
	ConversationId *string `json:"conversationId,omitempty"`
	// DateAdded is when the message was added, in RFC 3339.
	DateAdded *string `json:"dateAdded,omitempty"`
	// Direction is outbound or inbound.
	Direction *string `json:"direction,omitempty"`
	// Event is the event name.
	Event *string `json:"event,omitempty"`
	// From is the number that sent the message.
	From *string `json:"from,omitempty"`
	// LocationId is the GHL location of the message.
	LocationId *string `json:"locationId,omitempty"`
	// MessageId is the GHL message id.
	MessageId *string `json:"messageId,omitempty"`
	// MessageType is the GHL message type, as CALL or SMS.
	MessageType *string `json:"messageType,omitempty"`
	// MessageTypeId is the numeric GHL message type.
	MessageTypeId *int `json:"messageTypeId,omitempty"`
	// MessageTypeString is the GHL message type name, as TYPE_CALL.
	MessageTypeString *string `json:"messageTypeString,omitempty"`
	// Source is where the message was sent from.
	Source *string `json:"source,omitempty"`
	// Status is the delivery status of the message.
	Status *string `json:"status,omitempty"`
	// Timestamp is when GHL sent the event.
	Timestamp *string `json:"timestamp,omitempty"`
	// To is the number the message was sent to.
	To *string `json:"to,omitempty"`
	// Type is the GHL event type, as OutboundMessage.
	Type *string `json:"type,omitempty"`
	// UserId is the GHL user who sent the message.
	UserId *string `json:"userId,omitempty"`
	// VersionId is the app version of the location.
	VersionId *string `json:"versionId,omitempty"`
	// WebhookId is the id of the webhook delivery.
	WebhookId *string `json:"webhookId,omitempty"`
}

// GHLContactSearchAfter is the cursor of a contacts search, the sort values
// of the last contact returned.
type GHLContactSearchAfter []interface{}

// GHLLocationService calls the GHL API for a location. Each call first
// refreshes the location token when it expired.
type GHLLocationService interface {
	// CompanyId is the GHL company (agency) of the location.
	CompanyId() string
	// LocationId is the GHL location of the service.
	LocationId() string
	// GetPipelines returns the pipelines of the location with their stages;
	// pipelines and stages without an id are skipped.
	GetPipelines() ([]*GHLPipeline, error)
	// GetOpportunities returns the opportunities that match the filter;
	// opportunities without an id, pipeline, stage or contact are skipped.
	GetOpportunities(filter GHLSearchOpportunitiesFilter) ([]*GHLOpportunity, error)
	// GetOpportunity returns the opportunity with the id; nil when there is
	// none.
	GetOpportunity(opportunityId string) (*GHLOpportunity, error)
	// GetContact returns the contact with the id; a contact without a phone
	// is an error.
	GetContact(contactId string) (*GHLContact, error)
	// SearchUsers returns the users of the location; nil when there are
	// none.
	SearchUsers() ([]*GHLUserData, error)
	// SearchContacts returns a page of the contacts after the cursor, nil
	// for the first page, and the cursor of the next page; a nil cursor
	// means there are no more pages.
	SearchContacts(searchAfter *GHLContactSearchAfter) ([]*GHLContact, *GHLContactSearchAfter, error)
	// ExportAllCalls returns up to limit calls after the cursor, nil for the
	// first page, and the cursor of the next page; a nil cursor means there
	// are no more pages. Messages that are not calls are skipped, so a page
	// may have no calls while the cursor is not nil.
	ExportAllCalls(cursor *string, limit int) ([]*GHLCall, *string, error)
	// ExportLatestCalls is ExportAllCalls for the calls added after the
	// start date.
	ExportLatestCalls(cursor *string, limit int, statDate time.Time) ([]*GHLCall, *string, error)
	// ExportCallsByContact is ExportAllCalls for the calls of the contact.
	ExportCallsByContact(cursor *string, limit int, contactId string) ([]*GHLCall, *string, error)
	// GetCall returns the call with the message id; nil when the message is
	// not a call.
	GetCall(messageId string) (*GHLCall, error)
	// RegisterCall adds the call to the contact conversation as a completed
	// outbound call and returns its GHL message id. A recording url is
	// uploaded and attached; a failed upload registers the call without it.
	RegisterCall(call *GHLCall, contact *GHLContact, recordingUrl string) (string, error)
	// GetCustomFields returns the custom fields of the location; fields
	// without an id are skipped.
	GetCustomFields() ([]*GHLCustomField, error)
	// UpdateCustomField sets the custom field of the contact to the value.
	UpdateCustomField(contactId string, fieldId string, value string) error
}

// GHLService is the entry point to GHL: the app installation, the user data
// GHL sends to the app pages, and the location services.
type GHLService interface {
	AppInstalled(code string) (*GHLInstallResponse, error)
	// DecryptGHLUserData decrypts the user data GHL sends to the app pages
	// with the shared secret; it returns ErrGHLInvalidEncryptedData when the
	// data is not valid.
	DecryptGHLUserData(encryptedData string) (*GHLUserData, error)
	EncryptGHLUserData(userData *GHLUserData) (string, error)
	// GetLocation returns the service of the location; the location must be
	// installed.
	GetLocation(locationId string) (GHLLocationService, error)
	// GetLocations returns the saved installed locations of the
	// company.
	GetLocations(companyId string) ([]*GHLLocation, error)
	// IsValidLocation tells whether the location is installed for the
	// company; false on error.
	IsValidLocation(companyId string, locationId string) bool
}

// GHLAuthService manages the GHL tokens of the agencies and the locations.
// The tokens are considered expired 6 hours before GHL expires them.
type GHLAuthService interface {
	// AppInstalled exchanges the OAuth code of a new installation for the
	// agency token, saves it and saves the installed locations.
	AppInstalled(code string) (*GHLInstallResponse, error)
	// AgencyJwtExpired tells whether the agency token of the company is
	// missing or expired.
	AgencyJwtExpired(companyId string) bool
	// GetLocations returns the saved installed locations of the
	// company.
	GetLocations(companyId string) ([]*GHLLocation, error)
	// GetCompanyId returns the company of the installed location.
	GetCompanyId(locationId string) (string, error)
	// LocationsJwtExpired tells whether the token of the location is missing
	// or expired.
	LocationsJwtExpired(locationId string) bool
	// RefreshAgencyJwt gets a new agency token with the refresh token when
	// it expired, and saves it.
	RefreshAgencyJwt(companyId string) error
	// RefreshLocationJwt gets a new location token when it expired, first
	// refreshing the agency token when needed, and saves it.
	RefreshLocationJwt(locationId string) error
	// AgencyJwt returns the agency token of the company; empty when there is
	// none.
	AgencyJwt(companyId string) string
	// LocationJwt returns the token of the location; empty when there is
	// none.
	LocationJwt(locationId string) string
}

// GHLAuthProvider stores the GHL installations and tokens for the
// GHLAuthService.
// This object is basically the database access needed for the GHLAuthService implementation.
type GHLAuthProvider interface {
	FindCompanies() ([]*GHLCompany, error)
	FindCompany(companyId string) (*GHLCompany, error)
	SaveCompanyAppInstall(authCode string, company *GHLCompany) (*GHLCompany, error)
	SaveCompany(company *GHLCompany) error
	FindLocations(companyId string) ([]*GHLLocation, error)
	FindLocation(locationId string) (*GHLLocation, error)
	SaveLocation(location *GHLLocation) error
	SaveLocationAppInstall(authCode string, location *GHLLocation) (*GHLLocation, error)
}

// GHLTestSelection are records of the GHL simulation that belong together,
// chosen by a GHLServerSimulator for a test: a company, one of its install
// codes and locations, and records of the location. The records the location
// does not have are nil.
type GHLTestSelection struct {
	// CompanyId is the id of a company with installed locations.
	CompanyId string
	// AuthCode is the first code the company installed the app with.
	AuthCode string
	// LocationId is the id of an installed location of the company.
	LocationId string
	// Pipeline is a pipeline of the location.
	Pipeline *GHLPipeline
	// Stage is a stage of the pipeline.
	Stage *GHLStage
	// Contact is a contact of the location.
	Contact *GHLContact
	// User is a user of the location, with its company and the location as
	// its active location.
	User *GHLUserData
}

// GHLServerSimulator is a GoHighLevel for the tests and the demos: an HTTP
// server answering the GHL API the application uses, as the oauth, locations,
// users, contacts, opportunities and conversations, from an in-memory
// simulation of the GHL data, so the application runs without reaching GHL.
// The answers wait the delay of the configuration, as GHL takes time to
// answer.
//
// The simulation holds companies, the agencies that install the app, with the
// codes they installed it with and their installed locations; each location
// has its users, pipelines, contacts, opportunities, calls and custom fields.
// It is filled with generated random data, with data loaded from a file, or
// record by record with the Add methods, and read back with the Get and
// Select methods to check what the application does. The data is passed as
// the GHL types of the application, as the GHL service returns them.
type GHLServerSimulator interface {
	LDServer
	// ClearAll removes all the simulation data: the companies, their
	// locations and data, and the tokens.
	ClearAll()
	// SelectFirstRecords returns the first records of the simulation that
	// belong together: the first company by id with installed locations, its
	// first location by id, and the first pipeline, stage, contact and user
	// of the location; empty without data.
	SelectFirstRecords() GHLTestSelection
	// SelectSecondRecords returns the second record of each kind, as
	// SelectFirstRecords does with the first; a kind with only one record
	// gives that one, so the records still belong together.
	SelectSecondRecords() GHLTestSelection
	// SelectRandomRecords returns a random record of each kind that still
	// belong together; empty without data.
	SelectRandomRecords() GHLTestSelection
	GetAllSelections() []GHLTestSelection

	// GenerateData replaces the simulation data with random companies and
	// locations of the size, with calls up to now.
	GenerateData(size GHLDataSize)
	// SaveData writes all the simulation data, with the tokens, to the file.
	SaveData(file string) error
	// LoadData replaces the simulation data with the content of a file saved
	// with SaveData; with shiftDates the dates move forward by the time since
	// the data was generated, so the calls still reach the present.
	LoadData(file string, shiftDates bool) error

	// GHLCredential returns the client id and secret of the marketplace app
	// the simulator accepts in the oauth requests.
	GHLCredential() GHLClientCredentials
	// AgencyAuth checks the agency token of a request; it returns an error
	// wrapping ErrGHLUnauthorized for an unknown token.
	AgencyAuth(jwt string) error
	// LocationAuth checks the location token of a request and returns the id
	// of its location; it returns an error wrapping ErrGHLUnauthorized for an
	// unknown token.
	LocationAuth(jwt string) (string, error)
	// RegisterAgencyJwt makes the token authorize the requests of the
	// company.
	RegisterAgencyJwt(companyId string, token string)
	// RegisterLocationJwt makes the token authorize the requests of the
	// location, which must be installed.
	RegisterLocationJwt(locationId string, token string)

	// AddCompany adds the company with a code it installed the app with,
	// which the application exchanges for its tokens.
	AddCompany(companyId string, authCode string)
	// AddLocation installs the location in its company, which must be added
	// first.
	AddLocation(location GHLLocation) error
	// AddPipeline adds the pipeline to its location, with the stages in
	// order.
	AddPipeline(pipeline *GHLPipeline)
	// AddUser adds the user to the location and returns its id; a user
	// without id gets a new one, and one without company belongs to the
	// company of the location.
	AddUser(locationId string, user GHLUserData) string
	// AddOpportunity adds the contact to the location of the pipeline and an
	// opportunity of it in the stage, assigned to the user with the id when
	// it is not nil, and returns the id of the opportunity.
	AddOpportunity(pipeline *GHLPipeline, stageId string, contact GHLContact, assignedTo *string) string
	// AddContact adds the contact to the location and returns its id; a
	// contact without the date it was added was added in the last days.
	AddContact(locationId string, contact GHLContact) string
	// AddCall adds the call to the location as a GHL message; a call without
	// id gets a new one, without time it happened now, and without status it
	// was completed.
	AddCall(locationId string, call *GHLCall)
	// AddCustomField adds the custom field to the location, replacing the one
	// with its id; a field without id gets a new one.
	AddCustomField(locationId string, field GHLCustomField)
	// EncryptGHLUserData encrypts the user data with the shared key, as GHL
	// sends it to the pages of the app embedded in GHL.
	EncryptGHLUserData(data *GHLUserData) (string, error)

	// ListCompanies returns the ids of the companies, in order.
	ListCompanies() []string
	// GetCompanyAuthCodes returns the install codes of the company, in order;
	// empty for an unknown company.
	GetCompanyAuthCodes(companyId string) []string
	// GetCompanyLocations returns the ids of the installed locations of the
	// company, in order; empty for an unknown company.
	GetCompanyLocations(companyId string) []string
	// GetCompanyPipelines returns the pipelines of the installed location,
	// as the GHL service returns them; empty for a location that is not
	// installed.
	GetCompanyPipelines(locationId string) []*GHLPipeline
	// GetLocationUsers returns the users of the installed location, with the
	// company of the location; empty for a location that is not installed.
	GetLocationUsers(locationId string) []*GHLUserData
	// GetLocationContacts returns the contacts of the installed location, in
	// the order they were added; empty for a location that is not installed.
	GetLocationContacts(locationId string) []*GHLContact
	// GetLocationOpportunities returns the opportunities of the installed
	// location with their status, as the GHL service returns them, skipping
	// those without id, pipeline, stage or contact; empty for a location that
	// is not installed.
	GetLocationOpportunities(locationId string) []*GHLOpportunity
	// GetLocationCalls returns the call messages of the installed location,
	// with the messages of other types as calls of their message type; empty
	// for a location that is not installed.
	GetLocationCalls(locationId string) []*GHLCall
	// GetLocationCustomFields returns the custom fields of the installed
	// location; empty for a location that is not installed.
	GetLocationCustomFields(locationId string) []*GHLCustomField

	// BaseURL returns the url of the simulated GHL API, as
	// http://host:port, to configure the GHL service with.
	BaseURL() string
}
