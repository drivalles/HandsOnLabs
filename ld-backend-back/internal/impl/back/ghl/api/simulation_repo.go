package ldghlapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	locs "ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	opp "ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/impl/back/ghl/api/users"
	"ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const (
	// simulationTokenExpiresIn is the lifetime in seconds of the tokens the
	// simulation gives, as GHL does.
	simulationTokenExpiresIn = 86399
	// simulationContactsPage is the size of a contacts search page, the
	// pageLimit the client asks for.
	simulationContactsPage = 500
)

// ghlApiServerSimulationRepo is an in-memory GHL for the GHL api server. It
// is safe for concurrent use, as the server answers requests concurrently.
type ghlApiServerSimulationRepo struct {
	mu          sync.RWMutex
	credentials ldspec.GHLClientCredentials
	delay       time.Duration

	// companies are the known companies, with their installed location ids.
	companies map[string][]string
	// authCodes are the OAuth codes of the installations, to their company.
	authCodes map[string]string
	// agencyTokens and refreshTokens are the agency tokens, to their company.
	agencyTokens  map[string]string
	refreshTokens map[string]string
	// locationTokens are the location tokens, to their location.
	locationTokens map[string]string
	// locations hold the data of every location, by location id; a location
	// gets data before or without being installed.
	locations map[string]*GHLSimulatedLocation
	// generatedAt is when the data was generated or loaded; zero for data
	// added by hand.
	generatedAt time.Time
}

// NewGHLApiServerSimulationRepo creates an empty in-memory GHL.
func NewGHLApiServerSimulationRepo(cfg ldspec.GHLTestConfig) GHLApiServerSimulationRepo {
	result := &ghlApiServerSimulationRepo{
		credentials: cfg.ClientCredentials,
		delay:       cfg.SimulatorDelay,
	}
	result.ClearAll()
	return result
}

var _ GHLApiServerSimulationRepo = (*ghlApiServerSimulationRepo)(nil)

// ClearAll removes every company, token and location data.
func (r *ghlApiServerSimulationRepo) ClearAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.companies = map[string][]string{}
	r.authCodes = map[string]string{}
	r.agencyTokens = map[string]string{}
	r.refreshTokens = map[string]string{}
	r.locationTokens = map[string]string{}
	r.locations = map[string]*GHLSimulatedLocation{}
	r.generatedAt = time.Time{}
}

// ListCompanies returns the companies by company id, each with its install
// codes in order; a company without codes has an empty list. The locations of
// the companies are not listed, GetCompany returns them.
func (r *ghlApiServerSimulationRepo) ListCompanies() []GHLSimulatedCompany {
	r.mu.RLock()
	defer r.mu.RUnlock()
	codes := r.companyCodes()
	result := make([]GHLSimulatedCompany, 0, len(r.companies))
	for companyId := range r.companies {
		result = append(result, GHLSimulatedCompany{CompanyId: companyId, AuthCodes: codes[companyId]})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CompanyId < result[j].CompanyId })
	return result
}

// GetCompany returns the company with its install codes in order and a copy
// of the data of its installed locations, by location id; an empty company
// when it is unknown.
func (r *ghlApiServerSimulationRepo) GetCompany(companyId string) GHLSimulatedCompany {
	r.mu.RLock()
	defer r.mu.RUnlock()
	locationIds, ok := r.companies[companyId]
	if !ok {
		return GHLSimulatedCompany{}
	}
	result := GHLSimulatedCompany{
		CompanyId: companyId,
		AuthCodes: r.companyCodes()[companyId],
		Locations: make(map[string]GHLSimulatedLocation, len(locationIds)),
	}
	for _, locationId := range locationIds {
		result.Locations[locationId] = copyLocation(r.locations[locationId])
	}
	return result
}

// GetLocation returns a copy of the data of the location installed for the
// company; an empty location when it is unknown or installed for another
// company.
func (r *ghlApiServerSimulationRepo) GetLocation(companyId string, locationId string) GHLSimulatedLocation {
	r.mu.RLock()
	defer r.mu.RUnlock()
	loc, ok := r.locations[locationId]
	if !ok || companyId == "" || loc.CompanyId != companyId {
		return GHLSimulatedLocation{}
	}
	return copyLocation(loc)
}

// GetLocationCompany returns the company the location is installed for,
// without copying its data; empty when it is not installed.
func (r *ghlApiServerSimulationRepo) GetLocationCompany(locationId string) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if loc, ok := r.locations[locationId]; ok {
		return loc.CompanyId
	}
	return ""
}

// companyCodes returns the install codes of every company in order, an
// empty list for a company without codes; the read lock must be held.
func (r *ghlApiServerSimulationRepo) companyCodes() map[string][]string {
	codes := make(map[string][]string, len(r.companies))
	for companyId := range r.companies {
		codes[companyId] = []string{}
	}
	for code, companyId := range r.authCodes {
		codes[companyId] = append(codes[companyId], code)
	}
	for _, companyCodes := range codes {
		sort.Strings(companyCodes)
	}
	return codes
}

// copyLocation returns a deep copy of the location, so the caller can use it
// while the simulation changes; the records hold pointers, so the copy goes
// through the JSON form the data files save.
func copyLocation(loc *GHLSimulatedLocation) GHLSimulatedLocation {
	var result GHLSimulatedLocation
	if loc == nil {
		return result
	}
	raw, err := json.Marshal(loc)
	if err != nil {
		panic(fmt.Sprintf("failed to copy the simulated location: %v", err))
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		panic(fmt.Sprintf("failed to copy the simulated location: %v", err))
	}
	return result
}

// ===== simulation setup =====

// AddAgencyCode registers the OAuth code a company installs the app with.
func (r *ghlApiServerSimulationRepo) AddAgencyCode(companyId string, authCode string) error {
	if companyId == "" || authCode == "" {
		return errors.New("company id and auth code are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if owner, ok := r.authCodes[authCode]; ok && owner != companyId {
		return fmt.Errorf("auth code already belongs to company %s", owner)
	}
	r.ensureCompany(companyId)
	r.authCodes[authCode] = companyId
	return nil
}

// AddAgencyAuth registers an agency token of the company.
func (r *ghlApiServerSimulationRepo) AddAgencyAuth(companyId string, jwt string) error {
	if companyId == "" || jwt == "" {
		return errors.New("company id and jwt are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if owner, ok := r.agencyTokens[jwt]; ok && owner != companyId {
		return fmt.Errorf("agency jwt already belongs to company %s", owner)
	}
	r.ensureCompany(companyId)
	r.agencyTokens[jwt] = companyId
	return nil
}

// AddLocationAuth registers a token of a location installed for the company.
func (r *ghlApiServerSimulationRepo) AddLocationAuth(companyId string, locationId string, jwt string) error {
	if companyId == "" || locationId == "" || jwt == "" {
		return errors.New("company id, location id and jwt are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	loc, ok := r.locations[locationId]
	if !ok || loc.CompanyId != companyId {
		return fmt.Errorf("location %s is not installed for company %s", locationId, companyId)
	}
	if owner, ok := r.locationTokens[jwt]; ok && owner != locationId {
		return fmt.Errorf("location jwt already belongs to location %s", owner)
	}
	r.locationTokens[jwt] = locationId
	return nil
}

// AddInstalledLocation installs the location for the company; an installed
// location of the company is replaced.
func (r *ghlApiServerSimulationRepo) AddInstalledLocation(companyId string, location oauth.InstalledLocationSchema) error {
	if companyId == "" || location.UnderscoreId == "" {
		return errors.New("company id and location id are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(location.UnderscoreId)
	if loc.CompanyId != "" && loc.CompanyId != companyId {
		return fmt.Errorf("location %s is installed for company %s", location.UnderscoreId, loc.CompanyId)
	}
	r.ensureCompany(companyId)
	if loc.CompanyId == "" {
		r.companies[companyId] = append(r.companies[companyId], location.UnderscoreId)
	}
	loc.CompanyId = companyId
	loc.Installed = location
	return nil
}

// AddPipeline adds the pipeline to the location, replacing one with its id.
func (r *ghlApiServerSimulationRepo) AddPipeline(locationId string, pipeline opp.PipelinesResponseSchema) error {
	if locationId == "" || isEmpty(pipeline.Id) {
		return errors.New("location id and pipeline id are required")
	}
	pipeline.LocationId = &locationId
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	loc.Pipelines = upsert(loc.Pipelines, pipeline, func(p opp.PipelinesResponseSchema) string { return *p.Id })
	return nil
}

// AddOpportunity adds the opportunity to the location, replacing one with
// its id; the contact id is taken from the contact when missing.
func (r *ghlApiServerSimulationRepo) AddOpportunity(locationId string, opportunity opp.SearchOpportunitiesResponseSchema) error {
	if locationId == "" || isEmpty(opportunity.Id) {
		return errors.New("location id and opportunity id are required")
	}
	opportunity.LocationId = &locationId
	if opportunity.ContactId == nil && opportunity.Contact != nil {
		opportunity.ContactId = opportunity.Contact.Id
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	loc.Opportunities = upsert(loc.Opportunities, opportunity, func(o opp.SearchOpportunitiesResponseSchema) string { return *o.Id })
	return nil
}

// AddCall adds the call message to the location, replacing one with its id.
func (r *ghlApiServerSimulationRepo) AddCall(locationId string, messageId string, call conv.GetMessageResponseDto) error {
	if locationId == "" || messageId == "" {
		return errors.New("location id and message id are required")
	}
	call.Id = messageId
	call.LocationId = locationId
	if call.MessageType == "" {
		call.MessageType = conv.GetMessageResponseDtoMessageTypeTYPECALL
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	loc.Calls = upsert(loc.Calls, call, func(c conv.GetMessageResponseDto) string { return c.Id })
	return nil
}

// AddContact adds the contact to the location, replacing one with its id.
func (r *ghlApiServerSimulationRepo) AddContact(locationId string, contact contacts.GetContectByIdSchema) error {
	if locationId == "" || isEmpty(contact.Id) {
		return errors.New("location id and contact id are required")
	}
	contact.LocationId = &locationId
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	loc.Contacts = upsert(loc.Contacts, contact, func(c contacts.GetContectByIdSchema) string { return *c.Id })
	return nil
}

// AddUser adds the user of the company to the location, replacing one with
// its id.
func (r *ghlApiServerSimulationRepo) AddUser(companyId string, locationId string, user users.UserSchema) error {
	if companyId == "" || locationId == "" || isEmpty(user.Id) {
		return errors.New("company id, location id and user id are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ensureCompany(companyId)
	loc := r.location(locationId)
	if loc.CompanyId != "" && loc.CompanyId != companyId {
		return fmt.Errorf("location %s belongs to company %s", locationId, loc.CompanyId)
	}
	loc.Users = upsert(loc.Users, user, func(u users.UserSchema) string { return *u.Id })
	return nil
}

// AddCustomField adds the custom field to the location, replacing one with
// its id.
func (r *ghlApiServerSimulationRepo) AddCustomField(locationId string, field locs.CustomFieldSchema) error {
	if locationId == "" || isEmpty(field.Id) {
		return errors.New("location id and custom field id are required")
	}
	field.LocationId = &locationId
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	loc.CustomFields = upsert(loc.CustomFields, field, func(f locs.CustomFieldSchema) string { return *f.Id })
	return nil
}

// ===== authentication =====

func (r *ghlApiServerSimulationRepo) AgencyAuth(jwt string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.agencyTokens[jwt]; !ok {
		return fmt.Errorf("%w: unknown agency token", ldspec.ErrGHLUnauthorized)
	}
	return nil
}

func (r *ghlApiServerSimulationRepo) LocationAuth(jwt string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	locationId, ok := r.locationTokens[jwt]
	if !ok {
		return "", fmt.Errorf("%w: unknown location token", ldspec.ErrGHLUnauthorized)
	}
	return locationId, nil
}

// ===== oauth =====

// GetAccessToken gives an agency token for an installation code or a
// refresh token; a used refresh token is replaced by the new one, as GHL
// does.
func (r *ghlApiServerSimulationRepo) GetAccessToken(dto oauth.GetAccessCodebodyDto) (*oauth.GetAccessCodeSuccessfulResponseDto, error) {
	r.wait()
	if dto.ClientId != r.credentials.ClientId || dto.ClientSecret != r.credentials.ClientSecret {
		return nil, fmt.Errorf("%w: invalid client id or secret", ldspec.ErrGHLUnauthorized)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	var companyId string
	switch dto.GrantType {
	case oauth.AuthorizationCode:
		if isEmpty(dto.Code) {
			return nil, badRequest("code is required")
		}
		owner, ok := r.authCodes[*dto.Code]
		if !ok {
			return nil, fmt.Errorf("%w: invalid authorization code", ldspec.ErrGHLUnauthorized)
		}
		companyId = owner
	case oauth.RefreshToken:
		if isEmpty(dto.RefreshToken) {
			return nil, badRequest("refresh_token is required")
		}
		owner, ok := r.refreshTokens[*dto.RefreshToken]
		if !ok {
			return nil, fmt.Errorf("%w: invalid refresh token", ldspec.ErrGHLUnauthorized)
		}
		delete(r.refreshTokens, *dto.RefreshToken)
		companyId = owner
	default:
		return nil, badRequest(fmt.Sprintf("unsupported grant type %q", dto.GrantType))
	}

	accessToken := "sim-agency-" + uuid.NewString()
	refreshToken := "sim-refresh-" + uuid.NewString()
	r.agencyTokens[accessToken] = companyId
	r.refreshTokens[refreshToken] = companyId

	approved := append([]string{}, r.companies[companyId]...)
	userType := string(oauth.Company)
	return &oauth.GetAccessCodeSuccessfulResponseDto{
		AccessToken:       &accessToken,
		RefreshToken:      &refreshToken,
		CompanyId:         &companyId,
		ApprovedLocations: &approved,
		ExpiresIn:         ldutils.Ptr(float32(simulationTokenExpiresIn)),
		TokenType:         ldutils.Ptr("Bearer"),
		UserType:          &userType,
		UserId:            "sim-user-" + companyId,
	}, nil
}

func (r *ghlApiServerSimulationRepo) GetInstalledLocations(companyId string) ([]oauth.InstalledLocationSchema, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]oauth.InstalledLocationSchema, 0)
	for _, locationId := range r.companies[companyId] {
		result = append(result, r.locations[locationId].Installed)
	}
	return result, nil
}

// GetLocationAccessToken gives a token for a location installed for the
// company.
func (r *ghlApiServerSimulationRepo) GetLocationAccessToken(dto oauth.GetLocationAccessCodeBodyDto) (string, error) {
	r.wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	loc, ok := r.locations[dto.LocationId]
	if !ok || loc.CompanyId == "" || loc.CompanyId != dto.CompanyId {
		return "", badRequest(fmt.Sprintf("location %s is not installed for company %s", dto.LocationId, dto.CompanyId))
	}
	token := "sim-location-" + uuid.NewString()
	r.locationTokens[token] = dto.LocationId
	return token, nil
}

// ===== opportunities =====

func (r *ghlApiServerSimulationRepo) GetPipelines(locationId string) ([]opp.PipelinesResponseSchema, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	return copyOf(r.locationData(locationId).Pipelines), nil
}

// SearchOpportunities returns the page of the opportunities of the filter
// location that match the filter, with the count of all of them.
func (r *ghlApiServerSimulationRepo) SearchOpportunities(filter ldspec.GHLSearchOpportunitiesFilter, page int, limit int) (*opp.PostSearchSuccessfulResponseDto, error) {
	r.wait()
	if page < 0 || limit <= 0 {
		return nil, badRequest("page must not be negative and limit must be positive")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	matches := make([]opp.SearchOpportunitiesResponseSchema, 0)
	for _, opportunity := range r.locationData(filter.LocationId).Opportunities {
		if matchesFilter(opportunity, filter) {
			matches = append(matches, opportunity)
		}
	}
	pageItems := copyOf(pageOf(matches, page*limit, limit))
	return &opp.PostSearchSuccessfulResponseDto{
		Opportunities: &pageItems,
		Total:         float32(len(matches)),
	}, nil
}

// ===== conversations =====

// ExportCalls returns up to limit calls of the location after the cursor,
// newest first; the cursor is the position of the next call, nil after the
// last one.
func (r *ghlApiServerSimulationRepo) ExportCalls(locationId string, cursor *string, limit int, startDate *string, contactId *string) (*conv.ExportMessagesResponseDto, error) {
	r.wait()
	if limit <= 0 {
		return nil, badRequest("limit must be positive")
	}
	start := 0
	if !isEmpty(cursor) {
		value, err := strconv.Atoi(*cursor)
		if err != nil || value < 0 {
			return nil, badRequest(fmt.Sprintf("invalid cursor %q", *cursor))
		}
		start = value
	}
	var since *time.Time
	if !isEmpty(startDate) {
		value, err := time.Parse(time.RFC3339, *startDate)
		if err != nil {
			return nil, badRequest(fmt.Sprintf("invalid startDate %q", *startDate))
		}
		since = &value
	}

	r.mu.RLock()
	matches := make([]conv.GetMessageResponseDto, 0)
	for _, call := range r.locationData(locationId).Calls {
		if contactId != nil && call.ContactId != *contactId {
			continue
		}
		if since != nil && !callAddedSince(call, *since) {
			continue
		}
		matches = append(matches, call)
	}
	r.mu.RUnlock()

	sort.SliceStable(matches, func(i, j int) bool { return matches[i].DateAdded > matches[j].DateAdded })
	result := &conv.ExportMessagesResponseDto{
		Messages: copyOf(pageOf(matches, start, limit)),
		Total:    float32(len(matches)),
	}
	if next := start + limit; next < len(matches) {
		result.NextCursor = ldutils.Ptr(strconv.Itoa(next))
	}
	return result, nil
}

// AddOutboundCall adds the call of the body to the conversation of the
// contact, which must be a contact of the location.
func (r *ghlApiServerSimulationRepo) AddOutboundCall(locationId string, body conv.AddAnOutboundMessageJSONRequestBody) (*conv.ProcessMessageResponseDto, error) {
	r.wait()
	if body.Type != conv.ProcessOutboundMessageBodyDtoTypeCall {
		return nil, badRequest(fmt.Sprintf("unsupported message type %q", body.Type))
	}
	if isEmpty(body.ContactId) {
		return nil, badRequest("contactId is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	if _, ok := findBy(loc.Contacts, *body.ContactId, func(c contacts.GetContectByIdSchema) string { return *c.Id }); !ok {
		return nil, badRequest(fmt.Sprintf("contact %s not found", *body.ContactId))
	}

	date := time.Now().UTC()
	if body.Date != nil {
		date = *body.Date
	}
	call := conv.GetMessageResponseDto{
		Id:                     "sim-msg-" + uuid.NewString(),
		LocationId:             locationId,
		ContactId:              *body.ContactId,
		ConversationId:         body.ConversationId,
		ConversationProviderId: &body.ConversationProviderId,
		DateAdded:              date.Format(time.RFC3339),
		Direction:              conv.GetMessageResponseDtoDirectionOutbound,
		MessageType:            conv.GetMessageResponseDtoMessageTypeTYPECALL,
		Attachments:            body.Attachments,
		Meta:                   &conv.MessageMeta{CallDuration: ldutils.Ptr("0")},
	}
	if body.Call != nil {
		call.From = body.Call.From
		call.To = body.Call.To
		if body.Call.Status != nil {
			status := conv.MessageMetaCallStatus(*body.Call.Status)
			call.Meta.CallStatus = &status
		}
	}
	loc.Calls = append(loc.Calls, call)

	return &conv.ProcessMessageResponseDto{
		Success:        true,
		MessageId:      call.Id,
		ContactId:      body.ContactId,
		ConversationId: body.ConversationId,
		DateAdded:      &date,
	}, nil
}

// UploadFiles gives a GHL url for every attachment url of the request.
func (r *ghlApiServerSimulationRepo) UploadFiles(locationId string, req conv.UploadFilesDto) (*conv.UploadFilesResponseDto, error) {
	r.wait()
	if len(req.AttachmentUrls) == 0 {
		return nil, badRequest("attachmentUrls is required")
	}
	files := map[string]interface{}{}
	for _, url := range req.AttachmentUrls {
		name := url[strings.LastIndex(url, "/")+1:]
		files[name] = fmt.Sprintf("https://simulation.ghl/%s/%s/%s", locationId, uuid.NewString(), name)
	}
	return &conv.UploadFilesResponseDto{UploadedFiles: files}, nil
}

func (r *ghlApiServerSimulationRepo) GetCall(locationId string, messageId string) (*conv.GetMessageResponseDto, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	call, ok := findBy(r.locationData(locationId).Calls, messageId, func(c conv.GetMessageResponseDto) string { return c.Id })
	if !ok {
		return nil, badRequest(fmt.Sprintf("message %s not found", messageId))
	}
	return &call, nil
}

// ===== contacts =====

// SearchContacts returns the page of the contacts of the location after the
// cursor, in the order they were added; every contact has the cursor of the
// next page in its searchAfter.
func (r *ghlApiServerSimulationRepo) SearchContacts(locationId string, searchAfter *ldspec.GHLContactSearchAfter) ([]contacts.GetContectByIdSchema, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := r.locationData(locationId).Contacts
	start := 0
	if searchAfter != nil {
		position, err := searchAfterPosition(*searchAfter, all)
		if err != nil {
			return nil, badRequest(err.Error())
		}
		start = position + 1
	}
	result := copyOf(pageOf(all, start, simulationContactsPage))
	for i := range result {
		cursor := []interface{}{float64(start + i), *result[i].Id}
		result[i].SearchAfter = &cursor
	}
	return result, nil
}

func (r *ghlApiServerSimulationRepo) GetContactById(locationId string, contactId string) (*contacts.GetContectByIdSchema, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	contact, ok := findBy(r.locationData(locationId).Contacts, contactId, func(c contacts.GetContectByIdSchema) string { return *c.Id })
	if !ok {
		return nil, badRequest(fmt.Sprintf("contact %s not found", contactId))
	}
	return &contact, nil
}

// UpdateContact sets the custom fields of the body on the contact; the
// fields must be custom fields of the location.
func (r *ghlApiServerSimulationRepo) UpdateContact(locationId string, contactId string, body contacts.UpdateContactJSONRequestBody) (*contacts.GetContectByIdSchema, error) {
	r.wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	loc := r.location(locationId)
	idOf := func(c contacts.GetContectByIdSchema) string { return *c.Id }
	contact, ok := findBy(loc.Contacts, contactId, idOf)
	if !ok {
		return nil, badRequest(fmt.Sprintf("contact %s not found", contactId))
	}
	if body.CustomFields != nil {
		fields, err := mergeCustomFields(contact.CustomFields, *body.CustomFields, loc.CustomFields)
		if err != nil {
			return nil, badRequest(err.Error())
		}
		contact.CustomFields = fields
	}
	loc.Contacts = upsert(loc.Contacts, contact, idOf)
	return &contact, nil
}

// ===== users =====

func (r *ghlApiServerSimulationRepo) SearchUsers(companyId string, locationId string) (*users.SearchUserSuccessfulResponseDto, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	loc := r.locationData(locationId)
	result := make([]users.UserSchema, 0)
	if loc.CompanyId == "" || loc.CompanyId == companyId {
		result = copyOf(loc.Users)
	}
	count := float32(len(result))
	return &users.SearchUserSuccessfulResponseDto{Users: &result, Count: &count}, nil
}

func (r *ghlApiServerSimulationRepo) GetUserById(locationId string, userId string) (*users.UserSuccessfulResponseDto, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := findBy(r.locationData(locationId).Users, userId, func(u users.UserSchema) string { return *u.Id })
	if !ok {
		return nil, badRequest(fmt.Sprintf("user %s not found", userId))
	}
	return &users.UserSuccessfulResponseDto{
		Id:          user.Id,
		Name:        user.Name,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		Email:       user.Email,
		Phone:       user.Phone,
		Extension:   user.Extension,
		LcPhone:     user.LcPhone,
		Permissions: user.Permissions,
		Roles:       user.Roles,
	}, nil
}

// ===== locations =====

func (r *ghlApiServerSimulationRepo) GetCustomFields(locationId string) ([]locs.CustomFieldSchema, error) {
	r.wait()
	r.mu.RLock()
	defer r.mu.RUnlock()
	return copyOf(r.locationData(locationId).CustomFields), nil
}

// ===== helpers =====

// wait adds the configured delay to an answer.
func (r *ghlApiServerSimulationRepo) wait() {
	if r.delay > 0 {
		time.Sleep(r.delay)
	}
}

// ensureCompany registers the company; the lock must be held.
func (r *ghlApiServerSimulationRepo) ensureCompany(companyId string) {
	if _, ok := r.companies[companyId]; !ok {
		r.companies[companyId] = []string{}
	}
}

// location returns the data of the location, creating it; the write lock
// must be held.
func (r *ghlApiServerSimulationRepo) location(locationId string) *GHLSimulatedLocation {
	loc, ok := r.locations[locationId]
	if !ok {
		loc = &GHLSimulatedLocation{}
		r.locations[locationId] = loc
	}
	return loc
}

// locationData returns the data of the location, empty when it has none;
// the read lock must be held.
func (r *ghlApiServerSimulationRepo) locationData(locationId string) *GHLSimulatedLocation {
	if loc, ok := r.locations[locationId]; ok {
		return loc
	}
	return &GHLSimulatedLocation{}
}

func isEmpty(value *string) bool {
	return value == nil || *value == ""
}

// badRequest is a GHL 400 answer with the message.
func badRequest(message string) error {
	return echo.NewHTTPError(http.StatusBadRequest, map[string]any{"message": message, "statusCode": http.StatusBadRequest})
}

func matchesFilter(o opp.SearchOpportunitiesResponseSchema, filter ldspec.GHLSearchOpportunitiesFilter) bool {
	return matchesValue(filter.PipelineId, o.PipelineId) &&
		matchesValue(filter.StageId, o.PipelineStageId) &&
		matchesValue(filter.AssignedTo, o.AssignedTo) &&
		matchesValue(filter.ContactId, o.ContactId) &&
		matchesValue(filter.OpportunityId, o.Id)
}

// matchesValue tells whether the value matches the filter; a nil filter
// matches anything and a nil value matches no filter.
func matchesValue(filter *string, value *string) bool {
	if filter == nil {
		return true
	}
	return value != nil && *value == *filter
}

// callAddedSince tells whether the call was added at or after the time; a
// call without a valid date is not.
func callAddedSince(call conv.GetMessageResponseDto, since time.Time) bool {
	added, err := time.Parse(time.RFC3339, call.DateAdded)
	return err == nil && !added.Before(since)
}

// searchAfterPosition finds the contact the cursor points to, by the id in
// its last element.
func searchAfterPosition(searchAfter ldspec.GHLContactSearchAfter, all []contacts.GetContectByIdSchema) (int, error) {
	if len(searchAfter) == 0 {
		return 0, errors.New("invalid searchAfter: empty cursor")
	}
	id, ok := searchAfter[len(searchAfter)-1].(string)
	if !ok {
		return 0, fmt.Errorf("invalid searchAfter: %v", searchAfter)
	}
	for i, contact := range all {
		if *contact.Id == id {
			return i, nil
		}
	}
	return 0, fmt.Errorf("invalid searchAfter: unknown contact %s", id)
}

// mergeCustomFields upserts the updated custom fields, by id, into the
// current fields of the contact, stored as GHL returns them:
// [{"id": "...", "value": ...}]. The fields must be custom fields of the
// location.
func mergeCustomFields(current interface{}, updates []contacts.UpdateContactDto_CustomFields_Item, known []locs.CustomFieldSchema) ([]map[string]interface{}, error) {
	result := currentCustomFields(current)
	for _, update := range updates {
		raw, err := update.MarshalJSON()
		if err != nil {
			return nil, err
		}
		field := map[string]interface{}{}
		err = json.Unmarshal(raw, &field)
		if err != nil {
			return nil, err
		}
		id, _ := field["id"].(string)
		if id == "" {
			return nil, errors.New("custom field id is required")
		}
		if _, ok := findBy(known, id, func(f locs.CustomFieldSchema) string { return *f.Id }); !ok {
			return nil, fmt.Errorf("custom field %s not found", id)
		}
		item := map[string]interface{}{"id": id, "value": field["value"]}
		result = upsert(result, item, func(f map[string]interface{}) string { id, _ := f["id"].(string); return id })
	}
	return result, nil
}

// currentCustomFields reads the custom fields of a contact, which are maps
// when set by the simulation and a list of objects when loaded from JSON.
func currentCustomFields(current interface{}) []map[string]interface{} {
	switch fields := current.(type) {
	case []map[string]interface{}:
		return copyOf(fields)
	case []interface{}:
		result := make([]map[string]interface{}, 0, len(fields))
		for _, field := range fields {
			if item, ok := field.(map[string]interface{}); ok {
				result = append(result, item)
			}
		}
		return result
	}
	return []map[string]interface{}{}
}

// upsert replaces the item with the id of the new one, or appends it.
func upsert[T any](items []T, item T, id func(T) string) []T {
	for i, existing := range items {
		if id(existing) == id(item) {
			items[i] = item
			return items
		}
	}
	return append(items, item)
}

func findBy[T any](items []T, wanted string, id func(T) string) (T, bool) {
	for _, item := range items {
		if id(item) == wanted {
			return item, true
		}
	}
	var zero T
	return zero, false
}

// pageOf returns up to limit items from the start, empty past the end.
func pageOf[T any](items []T, start int, limit int) []T {
	start = min(start, len(items))
	end := min(start+limit, len(items))
	return items[start:end]
}

// copyOf copies the slice, so the answer does not share the stored one.
func copyOf[T any](items []T) []T {
	return append(make([]T, 0, len(items)), items...)
}
