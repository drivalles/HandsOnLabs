package ldghl

import (
	"encoding/json"
	"fmt"
	ldghlapi "ld-backend/internal/impl/back/ghl/api"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	"ld-backend/internal/impl/back/ghl/api/conversations"
	"ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	"ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/impl/back/ghl/api/users"
	lddata "ld-backend/internal/impl/core/data"
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"log/slog"
	"math/rand/v2"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ghlServerSimulator is a GHL for the tests and the demos: the GHL api
// server answers from an in-memory simulation, which the simulator fills
// with the app types.
type ghlServerSimulator struct {
	apiServer     ldghlapi.GHLApiServer
	ipAddr        string
	port          int
	jwtKey        string
	ghlCredential *ldspec.GHLClientCredentials
	delay         time.Duration
	simRepo       ldghlapi.GHLApiServerSimulationRepo
	fake          *lddata.FakeData
	ghlCrypt      *lddata.AesCrypt
}

var _ ldspec.GHLServerSimulator = (*ghlServerSimulator)(nil)

func NewGHLServerSimulator(cfg ldspec.GHLTestConfig) ldspec.GHLServerSimulator {
	result := &ghlServerSimulator{
		ipAddr:        cfg.SimulatorIPAddr,
		port:          cfg.SimulatorPort,
		jwtKey:        cfg.SimulatorJWTKey,
		ghlCredential: &cfg.ClientCredentials,
		delay:         cfg.SimulatorDelay,
		fake:          lddata.NewRandomFakeData(),
		simRepo:       ldghlapi.NewGHLApiServerSimulationRepo(cfg),
		ghlCrypt:      lddata.NewAesCrypt(cfg.SimulatorSharedKey),
	}
	result.apiServer = ldghlapi.NewGHLApiServer(cfg, result.simRepo, result.EncryptGHLUserData)
	return result
}

func (gs *ghlServerSimulator) StartRunning() error {
	slog.Info("starting simulation server "+gs.ipAddr+":"+strconv.Itoa(gs.port), "module", "impl/back/ghl/sim")
	go func() {
		err := gs.apiServer.Start()
		if err != nil {
			slog.Error(fmt.Sprintf("failed to start simulation server: %v", err), "module", "impl/back/ghl/sim")
		}
	}()
	return nil
}

func (gs *ghlServerSimulator) IsRunning() bool {
	return gs.apiServer.IsRunning()
}

func (gs *ghlServerSimulator) IsShuttingDown() bool {
	return false
}

func (gs *ghlServerSimulator) Shutdown() error {
	slog.Info("closing server", "module", "impl/back/ghl/sim")
	return gs.apiServer.Close()
}

func (gs *ghlServerSimulator) AwaitShutdown() error {
	for gs.IsRunning() {
		time.Sleep(1 * time.Second)
	}
	return nil
}

func (gs *ghlServerSimulator) GHLCredential() ldspec.GHLClientCredentials {
	return *gs.ghlCredential
}

func (gs *ghlServerSimulator) BaseURL() string {
	return "http://" + net.JoinHostPort(gs.ipAddr, strconv.Itoa(gs.port))
}

// ===== simulation data =====

func (gs *ghlServerSimulator) ClearAll() {
	gs.simRepo.ClearAll()
}

// SelectFirstRecords returns the first records of the simulation that
// belong together: the first company by id with an installed location, its
// first install code, its first location by id, and the first pipeline,
// stage, contact and user of the location; empty without data.
func (gs *ghlServerSimulator) SelectFirstRecords() ldspec.GHLTestSelection {
	return gs.selectRecords(firstRecord)
}

// SelectSecondRecords returns the second record of each kind, as
// SelectFirstRecords does with the first; a kind with only one record gives
// it, so the records still belong together.
func (gs *ghlServerSimulator) SelectSecondRecords() ldspec.GHLTestSelection {
	return gs.selectRecords(secondRecord)
}

// SelectRandomRecords returns a random record of each kind; the location is
// of the company, the pipeline, contact and user are of the location, and
// the stage is of the pipeline.
func (gs *ghlServerSimulator) SelectRandomRecords() ldspec.GHLTestSelection {
	return gs.selectRecords(randomRecord)
}

func (gs *ghlServerSimulator) GetAllSelections() []ldspec.GHLTestSelection {
	companies := gs.ListCompanies()
	selections := make([]ldspec.GHLTestSelection, 0, len(companies))
	for _, companyId := range companies {
		company := gs.simRepo.GetCompany(companyId)
		for locationId := range company.Locations {
			for userRec := range company.Locations[locationId].Users {
				loc := company.Locations[locationId]
				pipeline := toGHLPipeline(loc.Pipelines[0])
				contact := toGHLContact(loc.Contacts[0])
				user := toGHLUserData(companyId, locationId, loc.Users[userRec])
				result := ldspec.GHLTestSelection{
					CompanyId:  company.CompanyId,
					AuthCode:   company.AuthCodes[0],
					LocationId: locationId,
					Pipeline:   &pipeline,
					Stage:      &pipeline.Stages[0],
					Contact:    &contact,
					User:       &user,
				}
				selections = append(selections, result)
			}
		}
	}
	return selections
}

// recordPicker chooses the index of a record among count records, which is
// at least one.
type recordPicker func(count int) int

func firstRecord(int) int {
	return 0
}

// secondRecord picks the second record, or the first when there is only one.
func secondRecord(count int) int {
	return min(1, count-1)
}

func randomRecord(count int) int {
	return rand.IntN(count)
}

// selectRecords picks with the picker a company with installed locations,
// one of its locations and the records of the location, from a copy of the
// simulation data; the install code is always the first one of the company.
func (gs *ghlServerSimulator) selectRecords(pick recordPicker) ldspec.GHLTestSelection {
	companies := []ldghlapi.GHLSimulatedCompany{}
	for _, listed := range gs.simRepo.ListCompanies() {
		company := gs.simRepo.GetCompany(listed.CompanyId)
		if len(company.Locations) > 0 {
			companies = append(companies, company)
		}
	}
	if len(companies) == 0 {
		return ldspec.GHLTestSelection{}
	}
	company := companies[pick(len(companies))]
	locationIds := make([]string, 0, len(company.Locations))
	for locationId := range company.Locations {
		locationIds = append(locationIds, locationId)
	}
	sort.Strings(locationIds)
	locationId := locationIds[pick(len(locationIds))]
	loc := company.Locations[locationId]

	result := ldspec.GHLTestSelection{
		CompanyId:  company.CompanyId,
		LocationId: locationId,
	}
	if len(company.AuthCodes) > 0 {
		result.AuthCode = company.AuthCodes[0]
	}
	if len(loc.Pipelines) > 0 {
		pipeline := toGHLPipeline(loc.Pipelines[pick(len(loc.Pipelines))])
		result.Pipeline = &pipeline
		if len(pipeline.Stages) > 0 {
			stage := pipeline.Stages[pick(len(pipeline.Stages))]
			result.Stage = &stage
		}
	}
	if len(loc.Contacts) > 0 {
		contact := toGHLContact(loc.Contacts[pick(len(loc.Contacts))])
		result.Contact = &contact
	}
	if len(loc.Users) > 0 {
		user := toGHLUserData(company.CompanyId, locationId, loc.Users[pick(len(loc.Users))])
		result.User = &user
	}
	return result
}

func (gs *ghlServerSimulator) EncryptGHLUserData(data *ldspec.GHLUserData) (string, error) {
	dataStr, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return gs.ghlCrypt.Encrypt(string(dataStr))
}

// ListCompanies returns the ids of the companies of the simulation, in
// order.
func (gs *ghlServerSimulator) ListCompanies() []string {
	companies := gs.simRepo.ListCompanies()
	result := make([]string, 0, len(companies))
	for _, company := range companies {
		result = append(result, company.CompanyId)
	}
	return result
}

// GetCompanyAuthCodes returns the install codes of the company, in order;
// empty for an unknown company.
func (gs *ghlServerSimulator) GetCompanyAuthCodes(companyId string) []string {
	for _, company := range gs.simRepo.ListCompanies() {
		if company.CompanyId == companyId {
			return company.AuthCodes
		}
	}
	return []string{}
}

// GetCompanyLocations returns the ids of the installed locations of the
// company, in order; empty for an unknown company.
func (gs *ghlServerSimulator) GetCompanyLocations(companyId string) []string {
	company := gs.simRepo.GetCompany(companyId)
	result := make([]string, 0, len(company.Locations))
	for locationId := range company.Locations {
		result = append(result, locationId)
	}
	sort.Strings(result)
	return result
}

// GetCompanyPipelines returns the pipelines of the installed location, as
// the location service returns them; empty for a location that is not
// installed.
func (gs *ghlServerSimulator) GetCompanyPipelines(locationId string) []*ldspec.GHLPipeline {
	pipelines := gs.locationData(locationId).Pipelines
	result := make([]*ldspec.GHLPipeline, 0, len(pipelines))
	for _, pipeline := range pipelines {
		converted := toGHLPipeline(pipeline)
		result = append(result, &converted)
	}
	return result
}

// GetLocationUsers returns the users of the installed location, with the
// company of the location; empty for a location that is not installed.
func (gs *ghlServerSimulator) GetLocationUsers(locationId string) []*ldspec.GHLUserData {
	loc := gs.locationData(locationId)
	result := make([]*ldspec.GHLUserData, 0, len(loc.Users))
	for _, user := range loc.Users {
		converted := toGHLUserData(loc.CompanyId, locationId, user)
		result = append(result, &converted)
	}
	return result
}

// GetLocationContacts returns the contacts of the installed location, in the
// order they were added; empty for a location that is not installed.
func (gs *ghlServerSimulator) GetLocationContacts(locationId string) []*ldspec.GHLContact {
	loc := gs.locationData(locationId)
	result := make([]*ldspec.GHLContact, 0, len(loc.Contacts))
	for _, contact := range loc.Contacts {
		converted := toGHLContact(contact)
		result = append(result, &converted)
	}
	return result
}

// GetLocationOpportunities returns the opportunities of the installed
// location, as the location service returns them; opportunities without
// id, pipeline, stage or contact are skipped, as the service does. Empty for a location that is not installed.
func (gs *ghlServerSimulator) GetLocationOpportunities(locationId string) []*ldspec.GHLOpportunity {
	loc := gs.locationData(locationId)
	result := make([]*ldspec.GHLOpportunity, 0, len(loc.Opportunities))
	for _, opportunity := range loc.Opportunities {
		if opportunity.Id == nil || opportunity.PipelineId == nil || opportunity.PipelineStageId == nil || opportunity.Contact == nil {
			continue
		}
		contact := parseContact(*opportunity.Contact)
		if contact == nil {
			continue
		}
		result = append(result, parseOpportunity(opportunity, contact))
	}
	return result
}

// GetLocationCalls returns the call messages of the installed location in
// the order of the simulation, with the messages of other types added as
// calls, which have their message type; empty for a location that is not
// installed.
func (gs *ghlServerSimulator) GetLocationCalls(locationId string) []*ldspec.GHLCall {
	calls := gs.locationData(locationId).Calls
	result := make([]*ldspec.GHLCall, 0, len(calls))
	for _, call := range calls {
		result = append(result, parseCall(call))
	}
	return result
}

// GetLocationCustomFields returns the custom fields of the installed
// location; empty for a location that is not installed.
func (gs *ghlServerSimulator) GetLocationCustomFields(locationId string) []*ldspec.GHLCustomField {
	fields := gs.locationData(locationId).CustomFields
	result := make([]*ldspec.GHLCustomField, 0, len(fields))
	for _, field := range fields {
		result = append(result, parseCustomField(field))
	}
	return result
}

// locationData is a copy of the data of the installed location; empty when
// it is not installed.
func (gs *ghlServerSimulator) locationData(locationId string) ldghlapi.GHLSimulatedLocation {
	return gs.simRepo.GetLocation(gs.simRepo.GetLocationCompany(locationId), locationId)
}

// GenerateData replaces the simulation data with random companies and
// locations of the size, with calls up to now; Repo().ListCompanies() gives
// their install codes.
func (gs *ghlServerSimulator) GenerateData(size ldspec.GHLDataSize) {
	slog.Info(fmt.Sprintf("generating simulation data of size %d", size), "module", "impl/back/ghl/sim")
	gs.simRepo.GenerateData(size)
}

// SaveData writes all the simulation data, with the tokens, to the file.
func (gs *ghlServerSimulator) SaveData(file string) error {
	slog.Info(fmt.Sprintf("saving simulation data to %s", file), "module", "impl/back/ghl/sim")
	err := gs.simRepo.SaveGeneratedData(file)
	if err != nil {
		return fmt.Errorf("failed to save the simulation data: %w", err)
	}
	return nil
}

// LoadData replaces the simulation data with the content of the file; with
// shiftDates the dates move forward by the time since the data was
// generated, so the calls still reach the present.
func (gs *ghlServerSimulator) LoadData(file string, shiftDates bool) error {
	slog.Info(fmt.Sprintf("loading simulation data from %s", file), "module", "impl/back/ghl/sim")
	err := gs.simRepo.LoadGeneratedData(file, shiftDates)
	if err != nil {
		return fmt.Errorf("failed to load the simulation data: %w", err)
	}
	return nil
}

// ===== GHL api =====

func (gs *ghlServerSimulator) AgencyAuth(jwt string) error {
	return gs.simRepo.AgencyAuth(jwt)
}

func (gs *ghlServerSimulator) LocationAuth(jwt string) (string, error) {
	return gs.simRepo.LocationAuth(jwt)
}

// ===== simulation setup =====

// RegisterAgencyJwt makes the token authorize the company.
func (gs *ghlServerSimulator) RegisterAgencyJwt(companyId string, token string) {
	err := gs.simRepo.AddAgencyAuth(companyId, token)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to register agency jwt for company %s: %v", companyId, err), "module", "impl/back/ghl/sim")
	}
}

// RegisterLocationJwt makes the token authorize the location, which must be
// installed.
func (gs *ghlServerSimulator) RegisterLocationJwt(locationId string, token string) {
	err := gs.simRepo.AddLocationAuth(gs.companyOf(locationId), locationId, token)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to register location jwt for location %s: %v", locationId, err), "module", "impl/back/ghl/sim")
	}
}

// AddCompany adds the company with the code it installs the app with.
func (gs *ghlServerSimulator) AddCompany(companyId string, authCode string) {
	slog.Info(fmt.Sprintf("adding company %s", companyId), "module", "impl/back/ghl/sim")
	err := gs.simRepo.AddAgencyCode(companyId, authCode)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add company %s: %v", companyId, err), "module", "impl/back/ghl/sim")
	}
}

// AddLocation installs the location in its company, which must be added
// first.
func (gs *ghlServerSimulator) AddLocation(location ldspec.GHLLocation) error {
	slog.Info(fmt.Sprintf("adding location %s of company %s", location.LocationId, location.CompanyId), "module", "impl/back/ghl/sim")
	if !gs.companyExists(location.CompanyId) {
		return fmt.Errorf("invalid company id %s", location.CompanyId)
	}
	return gs.simRepo.AddInstalledLocation(location.CompanyId, oauth.InstalledLocationSchema{
		UnderscoreId: location.LocationId,
		Name:         location.Name,
		Address:      "",
		IsInstalled:  ldutils.Ptr(true),
		InstalledAt:  ldutils.Ptr(time.Now()),
		VersionId:    ldutils.Ptr("v3"),
	})
}

// AddPipeline adds the pipeline to its location, with the stages in order.
func (gs *ghlServerSimulator) AddPipeline(pipeline *ldspec.GHLPipeline) {
	stages := make([]opportunities.PipelineStageResponseSchema, 0, len(pipeline.Stages))
	for i, stage := range pipeline.Stages {
		stages = append(stages, opportunities.PipelineStageResponseSchema{
			Id:       ldutils.Ptr(stage.Id),
			Name:     ldutils.Ptr(stage.Name),
			Position: ldutils.Ptr(float32(i)),
		})
	}
	err := gs.simRepo.AddPipeline(pipeline.LocationId, opportunities.PipelinesResponseSchema{
		Id:         ldutils.Ptr(pipeline.Id),
		Name:       ldutils.Ptr(pipeline.Name),
		LocationId: ldutils.Ptr(pipeline.LocationId),
		Stages:     &stages,
	})
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add pipeline %s: %v", pipeline.Id, err), "module", "impl/back/ghl/sim")
	}
}

// AddUser adds the user to the location and returns its id; a user without
// id gets a new one, and without company it belongs to the company of the
// location.
func (gs *ghlServerSimulator) AddUser(locationId string, user ldspec.GHLUserData) string {
	userId := gs.fake.Id(20)
	if user.UserId != nil && *user.UserId != "" {
		userId = *user.UserId
	}
	companyId := gs.companyOf(locationId)
	if user.CompanyId != nil && *user.CompanyId != "" {
		companyId = *user.CompanyId
	}
	name := ""
	if user.UserName != nil {
		name = *user.UserName
	}
	first, last, _ := strings.Cut(name, " ")
	err := gs.simRepo.AddUser(companyId, locationId, users.UserSchema{
		Id:        &userId,
		Name:      ldutils.Ptr(name),
		FirstName: ldutils.Ptr(first),
		LastName:  ldutils.Ptr(last),
		Email:     user.Email,
		Deleted:   ldutils.Ptr(false),
		Roles: &users.RoleSchema{
			Role:        user.Role,
			Type:        user.Type,
			LocationIds: &[]string{locationId},
		},
	})
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add user %s to location %s: %v", userId, locationId, err), "module", "impl/back/ghl/sim")
	}
	return userId
}

func (gs *ghlServerSimulator) AddContact(locationId string, contact ldspec.GHLContact) string {
	result, err := gs.addContact(locationId, contact)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add contact %s to location %s: %v", contact.Id, locationId, err), "module", "impl/back/ghl/sim")
	}
	return *result.Id
}

// AddOpportunity adds the contact to the location of the pipeline and an
// opportunity of it in the stage, and returns the opportunity id. The
// opportunity was created when the contact was added, or in the last days
// when that is unknown.
func (gs *ghlServerSimulator) AddOpportunity(pipeline *ldspec.GHLPipeline, stageId string, contact ldspec.GHLContact, assignedTo *string) string {
	locationId := pipeline.LocationId
	contactSchema, err := gs.addContact(locationId, contact)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add contact %s: %v", contact.Id, err), "module", "impl/back/ghl/sim")
	}

	opportunityId := gs.fake.Id(20)
	err = gs.simRepo.AddOpportunity(locationId, opportunities.SearchOpportunitiesResponseSchema{
		Id:              &opportunityId,
		Name:            contactSchema.Name,
		PipelineId:      ldutils.Ptr(pipeline.Id),
		PipelineStageId: &stageId,
		ContactId:       ldutils.Ptr(contact.Id),
		AssignedTo:      assignedTo,
		Status:          ldutils.Ptr("open"),
		CreatedAt:       contactSchema.DateAdded,
		UpdatedAt:       contactSchema.DateAdded,
		Contact: &opportunities.SearchOpportunitiesContactResponseSchema{
			Id:    ldutils.Ptr(contact.Id),
			Name:  contactSchema.Name,
			Phone: ldutils.Ptr(contact.PhoneNumber),
			Tags:  contactSchema.Tags,
		},
	})
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add opportunity of contact %s: %v", contact.Id, err), "module", "impl/back/ghl/sim")
	}
	return opportunityId
}

// AddCall adds the call to the location as GHL keeps it; a call without id
// gets a new one, without time it happened now and without status it was
// completed.
func (gs *ghlServerSimulator) AddCall(locationId string, call *ldspec.GHLCall) {
	messageId := call.Id
	if messageId == "" {
		messageId = gs.fake.Id(20)
	}
	at := time.Now().UTC()
	if call.Time != nil {
		at = call.Time.UTC()
	}
	status := conversations.MessageMetaCallStatusCompleted
	if call.Status != nil && *call.Status != "" {
		status = conversations.MessageMetaCallStatus(*call.Status)
	}
	messageType := conversations.GetMessageResponseDtoMessageTypeTYPECALL
	if call.MessageType != "" {
		messageType = conversations.GetMessageResponseDtoMessageType(call.MessageType)
	}
	direction := conversations.GetMessageResponseDtoDirectionInbound
	if call.Outbound {
		direction = conversations.GetMessageResponseDtoDirectionOutbound
	}
	err := gs.simRepo.AddCall(locationId, messageId, conversations.GetMessageResponseDto{
		ContactId:   call.ContactId,
		DateAdded:   at.Format(time.RFC3339),
		Direction:   direction,
		MessageType: messageType,
		From:        call.From,
		To:          call.To,
		UserId:      call.UserId,
		Meta: &conversations.MessageMeta{
			CallStatus:   &status,
			CallDuration: ldutils.Ptr(strconv.Itoa(call.Duration)),
		},
	})
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add call %s to location %s: %v", messageId, locationId, err), "module", "impl/back/ghl/sim")
	}
}

// AddCustomField adds the custom field to the location, replacing one with
// its id; a field without id gets a new one.
func (gs *ghlServerSimulator) AddCustomField(locationId string, field ldspec.GHLCustomField) {
	err := gs.simRepo.AddCustomField(locationId, gs.toCustomFieldSchema(field))
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add custom field to location %s: %v", locationId, err), "module", "impl/back/ghl/sim")
	}
}

// toCustomFieldSchema is the field as GHL keeps it, the reverse of
// parseCustomField.
func (gs *ghlServerSimulator) toCustomFieldSchema(field ldspec.GHLCustomField) locations.CustomFieldSchema {
	id := field.Id
	if id == nil || *id == "" {
		id = ldutils.Ptr(gs.fake.Id(20))
	}
	result := locations.CustomFieldSchema{
		Id:          id,
		Name:        field.Name,
		FieldKey:    field.FieldKey,
		Placeholder: field.Placeholder,
		DataType:    field.DataType,
	}
	if field.Model != nil {
		model := locations.CustomFieldSchemaModel(*field.Model)
		result.Model = &model
	}
	if field.Position != nil {
		result.Position = ldutils.Ptr(float32(*field.Position))
	}
	if field.PicklistOptions != nil {
		options := append([]string{}, *field.PicklistOptions...)
		result.PicklistOptions = &options
	}
	return result
}

// ===== helpers =====

// companyOf is the company the location is installed in; empty when it is
// not installed. It reads the simulation data, so the setup does not wait
// the delay of the GHL api answers.
func (gs *ghlServerSimulator) companyOf(locationId string) string {
	return gs.simRepo.GetLocationCompany(locationId)
}

func (gs *ghlServerSimulator) companyExists(companyId string) bool {
	for _, company := range gs.simRepo.ListCompanies() {
		if company.CompanyId == companyId {
			return true
		}
	}
	return false
}

func (gs *ghlServerSimulator) addContact(locationId string, contact ldspec.GHLContact) (contacts.GetContectByIdSchema, error) {
	created := time.Now().UTC().Add(-gs.fake.Between(time.Hour, 10*24*time.Hour)).Truncate(time.Second)
	if contact.DateAdded != nil {
		created = contact.DateAdded.UTC()
	}
	createdAt := created.Format(time.RFC3339)
	name := strings.TrimSpace(contact.FirstName + " " + contact.LastName)
	tags := append([]string{}, contact.Tags...)

	result := contacts.GetContectByIdSchema{
		Id:         ldutils.Ptr(contact.Id),
		FirstName:  ldutils.Ptr(contact.FirstName),
		LastName:   ldutils.Ptr(contact.LastName),
		Name:       &name,
		Phone:      ldutils.Ptr(contact.PhoneNumber),
		Tags:       &tags,
		Dnd:        contact.DND,
		DateAdded:  &createdAt,
		BusinessId: ldutils.Ptr(gs.companyOf(locationId)),
		AssignedTo: nil,
	}
	err := gs.simRepo.AddContact(locationId, result)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to add contact %s: %v", contact.Id, err), "module", "impl/back/ghl/sim")
	}
	return result, nil
}

// ===== conversions =====

// toGHLPipeline is the pipeline as the location service returns it, with
// the stages in the GHL order.
func toGHLPipeline(pipeline opportunities.PipelinesResponseSchema) ldspec.GHLPipeline {
	return ldspec.GHLPipeline{
		Id:         getStr(pipeline.Id),
		Name:       getStr(pipeline.Name),
		LocationId: getStr(pipeline.LocationId),
		Stages:     copyStages(pipeline.Stages),
	}
}

// toGHLContact is the contact as the location service returns it.
func toGHLContact(contact contacts.GetContectByIdSchema) ldspec.GHLContact {
	return ldspec.GHLContact{
		Id:          getStr(contact.Id),
		FirstName:   getStr(contact.FirstName),
		LastName:    getStr(contact.LastName),
		PhoneNumber: getStr(contact.Phone),
		Tags:        append([]string{}, getStrArr(contact.Tags)...),
		DateAdded:   parseTime(contact.DateAdded),
		DND:         contactDnd(&contact),
	}
}

// toGHLUserData is the user of the company working in the location, with
// its GHL role.
func toGHLUserData(companyId string, locationId string, user users.UserSchema) ldspec.GHLUserData {
	result := ldspec.GHLUserData{
		UserId:         user.Id,
		UserName:       user.Name,
		Email:          user.Email,
		CompanyId:      &companyId,
		ActiveLocation: &locationId,
	}
	if user.Roles != nil {
		result.Role = user.Roles.Role
		result.Type = user.Roles.Type
	}
	return result
}
