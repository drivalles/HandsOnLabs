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
	lddata "ld-backend/internal/impl/core/data"
	ldutils "ld-backend/internal/impl/core/utils"
	ldspec "ld-backend/internal/spec"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// simulationDataVersion is the format of the generated data files.
const simulationDataVersion = 1

// dataSizeSpec is the amount of data GenerateData creates for a size.
type dataSizeSpec struct {
	companies           int
	locationsPerCompany int
	usersPerCompany     int
	pipelines           int
	contacts            int
	calls               int
	// callsHistory is how far back from now the calls of a location go.
	callsHistory time.Duration
	// contactsHistory is how far back the contacts were added.
	contactsHistory time.Duration
}

// dataSizes are the amounts per size; the counts of contacts and calls are
// per location.
var dataSizes = map[ldspec.GHLDataSize]dataSizeSpec{
	ldspec.GHLDataSmall: {
		companies: 1, locationsPerCompany: 1, usersPerCompany: 3, pipelines: 2,
		contacts: 30, calls: 40, callsHistory: 12 * time.Hour, contactsHistory: 30 * 24 * time.Hour,
	},
	ldspec.GHLDataMedium: {
		companies: 3, locationsPerCompany: 2, usersPerCompany: 6, pipelines: 3,
		contacts: 250, calls: 300, callsHistory: 3 * 24 * time.Hour, contactsHistory: 90 * 24 * time.Hour,
	},
	ldspec.GHLDataLarge: {
		companies: 10, locationsPerCompany: 3, usersPerCompany: 12, pipelines: 4,
		contacts: 1200, calls: 600, callsHistory: 7 * 24 * time.Hour, contactsHistory: 180 * 24 * time.Hour,
	},
}

// simulationData is the content of a generated data file.
type simulationData struct {
	Version        int                              `json:"version"`
	GeneratedAt    time.Time                        `json:"generatedAt"`
	Companies      map[string][]string              `json:"companies"`
	AuthCodes      map[string]string                `json:"authCodes"`
	AgencyTokens   map[string]string                `json:"agencyTokens"`
	RefreshTokens  map[string]string                `json:"refreshTokens"`
	LocationTokens map[string]string                `json:"locationTokens"`
	Locations      map[string]*GHLSimulatedLocation `json:"locations"`
}

// GenerateData replaces the simulation data with random companies, each
// with installed locations full of pipelines, contacts, opportunities,
// users, custom fields and calls. The calls go back from now over hours or
// days, depending on the size; every company gets an install code for the
// OAuth flow.
func (r *ghlApiServerSimulationRepo) GenerateData(size ldspec.GHLDataSize) {
	rng := rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	data := generateSimulationData(size, time.Now().UTC(), rng)
	r.replaceData(data)
}

// SaveGeneratedData writes all the simulation data, with the tokens, to the
// file as JSON.
func (r *ghlApiServerSimulationRepo) SaveGeneratedData(file string) error {
	r.mu.RLock()
	data := simulationData{
		Version:        simulationDataVersion,
		GeneratedAt:    r.generatedAt,
		Companies:      r.companies,
		AuthCodes:      r.authCodes,
		AgencyTokens:   r.agencyTokens,
		RefreshTokens:  r.refreshTokens,
		LocationTokens: r.locationTokens,
		Locations:      r.locations,
	}
	if data.GeneratedAt.IsZero() {
		data.GeneratedAt = time.Now().UTC()
	}
	raw, err := json.Marshal(data)
	r.mu.RUnlock()
	if err != nil {
		return fmt.Errorf("failed to serialize the simulation data: %w", err)
	}

	err = ldutils.CreateParent(file)
	if err != nil {
		return fmt.Errorf("failed to create the folder of %s: %w", file, err)
	}
	// write a temporary file first, so a failed save keeps the old file
	tmp, err := os.CreateTemp(filepath.Dir(file), filepath.Base(file)+".*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create the simulation data file: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(raw)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("failed to write the simulation data file: %w", err)
	}
	return os.Rename(tmp.Name(), file)
}

// LoadGeneratedData replaces the simulation data with the content of the
// file. The dates are moved forward by the time since the data was
// generated, so the calls still reach the present.
func (r *ghlApiServerSimulationRepo) LoadGeneratedData(file string, shiftDates bool) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read the simulation data file: %w", err)
	}
	var data simulationData
	err = json.Unmarshal(raw, &data)
	if err != nil {
		return fmt.Errorf("failed to parse the simulation data file %s: %w", file, err)
	}
	if data.Version != simulationDataVersion {
		return fmt.Errorf("unsupported simulation data version %d in %s", data.Version, file)
	}
	if data.Locations == nil {
		return errors.New("the simulation data file has no locations")
	}

	if shiftDates {
		now := time.Now().UTC()
		if !data.GeneratedAt.IsZero() {
			delta := now.Sub(data.GeneratedAt)
			for _, loc := range data.Locations {
				loc.shiftDates(delta)
			}
		}
		data.GeneratedAt = now
	}
	r.replaceData(data)
	return nil
}

// replaceData sets the data as the whole simulation state.
func (r *ghlApiServerSimulationRepo) replaceData(data simulationData) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.companies = orEmpty(data.Companies)
	r.authCodes = orEmpty(data.AuthCodes)
	r.agencyTokens = orEmpty(data.AgencyTokens)
	r.refreshTokens = orEmpty(data.RefreshTokens)
	r.locationTokens = orEmpty(data.LocationTokens)
	r.locations = orEmpty(data.Locations)
	r.generatedAt = data.GeneratedAt
}

func orEmpty[K comparable, V any](values map[K]V) map[K]V {
	if values == nil {
		return map[K]V{}
	}
	return values
}

// shiftDates moves every date of the location by the delta.
func (loc *GHLSimulatedLocation) shiftDates(delta time.Duration) {
	if loc.Installed.InstalledAt != nil {
		shifted := loc.Installed.InstalledAt.Add(delta)
		loc.Installed.InstalledAt = &shifted
	}
	for i := range loc.Calls {
		loc.Calls[i].DateAdded = shiftDate(loc.Calls[i].DateAdded, delta)
	}
	for i := range loc.Contacts {
		contact := &loc.Contacts[i]
		contact.DateAdded = shiftDatePtr(contact.DateAdded, delta)
		contact.DateUpdated = shiftDatePtr(contact.DateUpdated, delta)
		contact.LastActivity = shiftDatePtr(contact.LastActivity, delta)
	}
	for i := range loc.Opportunities {
		o := &loc.Opportunities[i]
		o.CreatedAt = shiftDatePtr(o.CreatedAt, delta)
		o.UpdatedAt = shiftDatePtr(o.UpdatedAt, delta)
		o.LastStatusChangeAt = shiftDatePtr(o.LastStatusChangeAt, delta)
	}
}

// shiftDate moves an RFC 3339 date; another value is kept.
func shiftDate(value string, delta time.Duration) string {
	tm, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return value
	}
	return tm.Add(delta).Format(time.RFC3339)
}

func shiftDatePtr(value *string, delta time.Duration) *string {
	if value == nil {
		return nil
	}
	shifted := shiftDate(*value, delta)
	return &shifted
}

// ===== generation =====

// generator creates the data of a simulation with its random source.
type generator struct {
	fake *lddata.FakeData
	rng  *rand.Rand
	now  time.Time
	size dataSizeSpec
	data simulationData
}

// generateSimulationData creates the data of the size as of now.
func generateSimulationData(size ldspec.GHLDataSize, now time.Time, rng *rand.Rand) simulationData {
	sizeSpec, ok := dataSizes[size]
	if !ok {
		sizeSpec = dataSizes[ldspec.GHLDataSmall]
	}
	g := &generator{
		fake: lddata.NewFakeData(rng),
		rng:  rng,
		now:  now,
		size: sizeSpec,
		data: simulationData{
			Version:        simulationDataVersion,
			GeneratedAt:    now,
			Companies:      map[string][]string{},
			AuthCodes:      map[string]string{},
			AgencyTokens:   map[string]string{},
			RefreshTokens:  map[string]string{},
			LocationTokens: map[string]string{},
			Locations:      map[string]*GHLSimulatedLocation{},
		},
	}
	agencies := g.fake.Distinct(sizeSpec.companies, func() string { return g.fake.AgencyName() })
	for _, agency := range agencies {
		g.addCompany(agency)
	}
	return g.data
}

func (g *generator) addCompany(agency string) {
	companyId := g.ghlId()
	g.data.AuthCodes[g.code()] = companyId
	domain := lddata.DomainOf(agency)
	companyUsers := g.users(domain)

	locationIds := []string{}
	businesses := g.fake.Distinct(g.size.locationsPerCompany, func() string { return "" })
	for range businesses {
		city := g.fake.City()
		locationId := g.ghlId()
		locationIds = append(locationIds, locationId)
		g.data.Locations[locationId] = g.location(companyId, locationId, city, companyUsers)
	}
	g.data.Companies[companyId] = locationIds
}

// location creates an installed location of a business in the city, with
// all its data.
func (g *generator) location(companyId string, locationId string, city lddata.City, companyUsers []users.UserSchema) *GHLSimulatedLocation {
	business := g.fake.BusinessName(city)
	installedAt := g.now.Add(-g.fake.Between(30*24*time.Hour, 365*24*time.Hour)).Truncate(time.Second)
	loc := &GHLSimulatedLocation{
		CompanyId: companyId,
		Installed: oauth.InstalledLocationSchema{
			UnderscoreId: locationId,
			Name:         business,
			Address:      fmt.Sprintf("%s, %s, %s %s", g.fake.Street(), city.Name, city.State, g.fake.PostalCode(city)),
			IsInstalled:  ldutils.Ptr(true),
			InstalledAt:  &installedAt,
			VersionId:    ldutils.Ptr(g.ghlId()),
		},
	}

	for _, user := range companyUsers {
		user.Roles = &users.RoleSchema{
			Role: user.Roles.Role, Type: user.Roles.Type,
			LocationIds: &[]string{locationId},
		}
		loc.Users = append(loc.Users, user)
	}
	loc.CustomFields = g.customFields(locationId)
	loc.Pipelines = g.pipelines(locationId)
	loc.Contacts = g.contacts(locationId, city, loc.Users, loc.CustomFields)
	loc.Opportunities = g.opportunities(locationId, loc.Pipelines, loc.Contacts, loc.Users)
	loc.Calls = g.calls(locationId, city, loc.Contacts, loc.Users)
	return loc
}

// users creates the team of an agency, with emails of its domain.
func (g *generator) users(domain string) []users.UserSchema {
	result := []users.UserSchema{}
	names := g.fake.Distinct(g.size.usersPerCompany, func() string { return g.fake.FirstName() + " " + g.fake.LastName() })
	for i, name := range names {
		first, last, _ := strings.Cut(name, " ")
		role := "user"
		if i == 0 {
			role = "admin"
		}
		result = append(result, users.UserSchema{
			Id:        ldutils.Ptr(g.ghlId()),
			Name:      ldutils.Ptr(name),
			FirstName: ldutils.Ptr(first),
			LastName:  ldutils.Ptr(last),
			Email:     ldutils.Ptr(g.fake.WorkEmail(first, last, domain)),
			Phone:     ldutils.Ptr(g.fake.Phone(g.fake.City())),
			Extension: ldutils.Ptr(strconv.Itoa(100 + i)),
			Deleted:   ldutils.Ptr(false),
			Roles:     &users.RoleSchema{Role: ldutils.Ptr(role), Type: ldutils.Ptr("account")},
		})
	}
	return result
}

func (g *generator) customFields(locationId string) []locs.CustomFieldSchema {
	model := locs.CustomFieldSchemaModelContact
	result := []locs.CustomFieldSchema{}
	for i, field := range customFieldTemplates {
		item := locs.CustomFieldSchema{
			Id:          ldutils.Ptr(g.ghlId()),
			Name:        ldutils.Ptr(field.name),
			FieldKey:    ldutils.Ptr("contact." + field.key),
			DataType:    ldutils.Ptr(field.dataType),
			Placeholder: ldutils.Ptr(field.placeholder),
			Position:    ldutils.Ptr(float32(i * 50)),
			Model:       &model,
			LocationId:  &locationId,
		}
		if len(field.options) > 0 {
			item.PicklistOptions = &field.options
		}
		result = append(result, item)
	}
	return result
}

func (g *generator) pipelines(locationId string) []opp.PipelinesResponseSchema {
	result := []opp.PipelinesResponseSchema{}
	templates := g.rng.Perm(len(pipelineTemplates))
	for _, index := range templates[:min(g.size.pipelines, len(templates))] {
		template := pipelineTemplates[index]
		stages := []opp.PipelineStageResponseSchema{}
		for position, name := range template.stages {
			stages = append(stages, opp.PipelineStageResponseSchema{
				Id: ldutils.Ptr(g.fake.UUID()), Name: ldutils.Ptr(name), Position: ldutils.Ptr(float32(position)),
			})
		}
		result = append(result, opp.PipelinesResponseSchema{
			Id:             ldutils.Ptr(g.ghlId()),
			Name:           ldutils.Ptr(template.name),
			LocationId:     &locationId,
			Stages:         &stages,
			ShowInFunnel:   ldutils.Ptr(true),
			ShowInPieChart: ldutils.Ptr(true),
		})
	}
	return result
}

// contacts creates the leads of the location; a tenth of them were added in
// the last day, as new leads.
func (g *generator) contacts(locationId string, city lddata.City, team []users.UserSchema, fields []locs.CustomFieldSchema) []contacts.GetContectByIdSchema {
	result := make([]contacts.GetContectByIdSchema, 0, g.size.contacts)
	for range g.size.contacts {
		first := g.fake.FirstName()
		last := g.fake.LastName()
		name := first + " " + last
		contactCity := city
		if g.fake.Chance(0.2) {
			contactCity = g.fake.City()
		}
		var added time.Time
		if g.fake.Chance(0.1) {
			added = g.now.Add(-g.fake.Between(10*time.Minute, 24*time.Hour))
		} else {
			added = g.now.Add(-g.fake.Between(24*time.Hour, g.size.contactsHistory))
		}
		updated := added.Add(g.fake.Between(0, g.now.Sub(added)))
		contact := contacts.GetContectByIdSchema{
			Id:                 ldutils.Ptr(g.ghlId()),
			LocationId:         &locationId,
			FirstName:          ldutils.Ptr(first),
			LastName:           ldutils.Ptr(last),
			Name:               ldutils.Ptr(name),
			FirstNameLowerCase: ldutils.Ptr(strings.ToLower(first)),
			LastNameLowerCase:  ldutils.Ptr(strings.ToLower(last)),
			FullNameLowerCase:  ldutils.Ptr(strings.ToLower(name)),
			Email:              ldutils.Ptr(g.fake.PersonalEmail(first, last)),
			Phone:              ldutils.Ptr(g.fake.Phone(contactCity)),
			Address1:           ldutils.Ptr(g.fake.Street()),
			City:               ldutils.Ptr(contactCity.Name),
			State:              ldutils.Ptr(contactCity.State),
			PostalCode:         ldutils.Ptr(g.fake.PostalCode(contactCity)),
			Country:            ldutils.Ptr("US"),
			Timezone:           ldutils.Ptr(contactCity.Timezone),
			Source:             ldutils.Ptr(g.fake.LeadSource()),
			Type:               ldutils.Ptr("lead"),
			Tags:               ldutils.Ptr(g.fake.Tags(3)),
			Dnd:                ldutils.Ptr(g.fake.Chance(0.05)),
			DateAdded:          ldutils.Ptr(added.Format(time.RFC3339)),
			DateUpdated:        ldutils.Ptr(updated.Format(time.RFC3339)),
			CustomFields:       g.contactFieldValues(fields),
		}
		if g.fake.Chance(0.6) && len(team) > 0 {
			contact.AssignedTo = lddata.Pick(g.rng, team).Id
		}
		if g.fake.Chance(0.15) {
			contact.CompanyName = ldutils.Ptr(g.fake.CompanyName(last))
		}
		result = append(result, contact)
	}
	return result
}

// contactFieldValues sets the lead source and the best time to call of the
// contact, as the GHL forms do.
func (g *generator) contactFieldValues(fields []locs.CustomFieldSchema) []map[string]interface{} {
	result := []map[string]interface{}{}
	for _, field := range fields {
		if field.PicklistOptions == nil || *field.Name == "Call Disposition" || !g.fake.Chance(0.7) {
			continue
		}
		result = append(result, map[string]interface{}{"id": *field.Id, "value": lddata.Pick(g.rng, *field.PicklistOptions)})
	}
	return result
}

// opportunities puts most of the contacts in a stage of a pipeline.
func (g *generator) opportunities(locationId string, pipelines []opp.PipelinesResponseSchema, leads []contacts.GetContectByIdSchema, team []users.UserSchema) []opp.SearchOpportunitiesResponseSchema {
	result := []opp.SearchOpportunitiesResponseSchema{}
	if len(pipelines) == 0 {
		return result
	}
	for _, contact := range leads {
		if !g.fake.Chance(0.85) {
			continue
		}
		pipeline := lddata.Pick(g.rng, pipelines)
		stage := lddata.Pick(g.rng, *pipeline.Stages)
		created, _ := time.Parse(time.RFC3339, *contact.DateAdded)
		changed := created.Add(g.fake.Between(0, g.now.Sub(created)))
		o := opp.SearchOpportunitiesResponseSchema{
			Id:                 ldutils.Ptr(g.ghlId()),
			Name:               contact.Name,
			LocationId:         &locationId,
			PipelineId:         pipeline.Id,
			PipelineStageId:    stage.Id,
			ContactId:          contact.Id,
			Status:             ldutils.Ptr(stageStatus(*stage.Name)),
			Source:             contact.Source,
			MonetaryValue:      ldutils.Ptr(float32(g.rng.IntN(60)+1) * 250),
			CreatedAt:          ldutils.Ptr(created.Format(time.RFC3339)),
			UpdatedAt:          ldutils.Ptr(changed.Format(time.RFC3339)),
			LastStatusChangeAt: ldutils.Ptr(changed.Format(time.RFC3339)),
			AssignedTo:         contact.AssignedTo,
			Contact: &opp.SearchOpportunitiesContactResponseSchema{
				Id:          contact.Id,
				Name:        contact.Name,
				Email:       contact.Email,
				Phone:       contact.Phone,
				Tags:        contact.Tags,
				CompanyName: contact.CompanyName,
			},
		}
		if o.AssignedTo == nil && g.fake.Chance(0.5) && len(team) > 0 {
			o.AssignedTo = lddata.Pick(g.rng, team).Id
		}
		result = append(result, o)
	}
	return result
}

// calls creates the calls of the location, from now back over the history;
// the contacts called get their last activity.
func (g *generator) calls(locationId string, city lddata.City, leads []contacts.GetContectByIdSchema, team []users.UserSchema) []conv.GetMessageResponseDto {
	result := make([]conv.GetMessageResponseDto, 0, g.size.calls)
	if len(leads) == 0 {
		return result
	}
	dids := []string{}
	for range 3 + g.rng.IntN(4) {
		dids = append(dids, g.fake.Phone(city))
	}
	conversations := map[string]string{}
	lastActivity := map[int]time.Time{}

	gap := g.size.callsHistory / time.Duration(g.size.calls)
	at := g.now.Add(-g.fake.Between(0, 2*time.Minute))
	for range g.size.calls {
		index := g.rng.IntN(len(leads))
		contact := leads[index]
		if _, ok := conversations[*contact.Id]; !ok {
			conversations[*contact.Id] = g.ghlId()
		}
		call := g.call(locationId, at, contact, conversations[*contact.Id], lddata.Pick(g.rng, dids), team)
		result = append(result, call)
		if _, ok := lastActivity[index]; !ok {
			lastActivity[index] = at
		}
		at = at.Add(-time.Duration(float64(gap) * (0.3 + 1.4*g.rng.Float64())))
	}
	for index, tm := range lastActivity {
		leads[index].LastActivity = ldutils.Ptr(tm.Format(time.RFC3339))
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].DateAdded < result[j].DateAdded })
	return result
}

func (g *generator) call(locationId string, at time.Time, contact contacts.GetContectByIdSchema, conversationId string, did string, team []users.UserSchema) conv.GetMessageResponseDto {
	outbound := g.fake.Chance(0.75)
	status := lddata.PickWeighted(g.rng, inboundStatuses)
	direction := conv.GetMessageResponseDtoDirectionInbound
	from, to := *contact.Phone, did
	if outbound {
		status = lddata.PickWeighted(g.rng, outboundStatuses)
		direction = conv.GetMessageResponseDtoDirectionOutbound
		from, to = did, *contact.Phone
	}
	duration := 0
	switch status {
	case conv.MessageMetaCallStatusCompleted:
		// most calls are short, a few are long conversations
		duration = 15 + int(900*g.rng.Float64()*g.rng.Float64())
	case conv.MessageMetaCallStatusVoicemail:
		duration = 20 + g.rng.IntN(40)
	}
	messageType := conv.GetMessageResponseDtoMessageTypeTYPECALL
	if !outbound && g.fake.Chance(0.1) {
		messageType = conv.GetMessageResponseDtoMessageTypeTYPEIVRCALL
	}
	call := conv.GetMessageResponseDto{
		Id:             g.ghlId(),
		LocationId:     locationId,
		ContactId:      *contact.Id,
		ConversationId: conversationId,
		DateAdded:      at.Format(time.RFC3339),
		Direction:      direction,
		MessageType:    messageType,
		ContentType:    "text/plain",
		From:           &from,
		To:             &to,
		Meta: &conv.MessageMeta{
			CallStatus:   &status,
			CallDuration: ldutils.Ptr(strconv.Itoa(duration)),
			Call:         &conv.MessageMetaCall{Status: &status, Duration: ldutils.Ptr(int64(duration))},
		},
	}
	if len(team) > 0 && (outbound || g.fake.Chance(0.7)) {
		call.UserId = lddata.Pick(g.rng, team).Id
	}
	if duration > 0 && g.fake.Chance(0.8) {
		call.Attachments = &[]string{fmt.Sprintf("https://simulation.ghl/%s/recordings/%s.wav", locationId, call.Id)}
	}
	return call
}

// ===== GHL values =====

// ghlId is an id like the GHL ones, 20 letters and digits.
func (g *generator) ghlId() string {
	return g.fake.Id(20)
}

// code is an OAuth install code.
func (g *generator) code() string {
	return g.fake.Hex(32)
}

// stageStatus is the GHL status of an opportunity in the stage.
func stageStatus(stage string) string {
	lower := strings.ToLower(stage)
	switch {
	case strings.Contains(lower, "lost"), strings.Contains(lower, "not interested"), strings.Contains(lower, "no show"):
		return "lost"
	case strings.Contains(lower, "won"), strings.Contains(lower, "sold"), strings.Contains(lower, "booked"), strings.Contains(lower, "showed"):
		return "won"
	case strings.Contains(lower, "abandoned"):
		return "abandoned"
	}
	return "open"
}

// ===== realistic GHL values =====

type pipelineTemplate struct {
	name   string
	stages []string
}

var pipelineTemplates = []pipelineTemplate{
	{"Sales Pipeline", []string{"New Lead", "Contacted", "Qualified", "Appointment Set", "Proposal Sent", "Closed Won", "Closed Lost"}},
	{"Inbound Leads", []string{"New Inquiry", "Attempted Contact", "Connected", "Follow Up", "Booked", "Not Interested"}},
	{"Appointments", []string{"Requested", "Confirmed", "Reminder Sent", "Showed", "No Show", "Rescheduled"}},
	{"Reactivation Campaign", []string{"Dormant", "Reached Out", "Re-engaged", "Booked", "Lost"}},
	{"Referral Program", []string{"Referral Received", "Contacted", "Consultation", "Sold", "Lost"}},
	{"Insurance Quotes", []string{"Quote Requested", "Quote Sent", "Negotiation", "Policy Won", "Lost to Competitor"}},
}

type customFieldTemplate struct {
	name        string
	key         string
	dataType    string
	placeholder string
	options     []string
}

var customFieldTemplates = []customFieldTemplate{
	{"Call Disposition", "call_disposition", "SINGLE_OPTIONS", "Select a disposition",
		[]string{"Interested", "Not Interested", "Call Back", "Left Voicemail", "Wrong Number", "Do Not Call", "Appointment Set"}},
	{"Lead Source Detail", "lead_source_detail", "SINGLE_OPTIONS", "Where did the lead come from",
		[]string{"Facebook", "Google", "Website", "Referral", "Event"}},
	{"Best Time to Call", "best_time_to_call", "SINGLE_OPTIONS", "Preferred time",
		[]string{"Morning", "Afternoon", "Evening"}},
	{"Budget", "budget", "MONETORY", "Expected budget", nil},
	{"Call Notes", "call_notes", "LARGE_TEXT", "Notes from the last call", nil},
}

var outboundStatuses = []lddata.Weighted[conv.MessageMetaCallStatus]{
	{Value: conv.MessageMetaCallStatusCompleted, Weight: 45},
	{Value: conv.MessageMetaCallStatusNoAnswer, Weight: 25},
	{Value: conv.MessageMetaCallStatusVoicemail, Weight: 15},
	{Value: conv.MessageMetaCallStatusBusy, Weight: 8},
	{Value: conv.MessageMetaCallStatusFailed, Weight: 4},
	{Value: conv.MessageMetaCallStatusCanceled, Weight: 3},
}

var inboundStatuses = []lddata.Weighted[conv.MessageMetaCallStatus]{
	{Value: conv.MessageMetaCallStatusCompleted, Weight: 75},
	{Value: conv.MessageMetaCallStatusVoicemail, Weight: 15},
	{Value: conv.MessageMetaCallStatusNoAnswer, Weight: 10},
}
