package ldghl

import (
	"encoding/json"
	"errors"
	"fmt"
	ldghlapi "ld-backend/internal/impl/back/ghl/api"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	"ld-backend/internal/impl/back/ghl/api/conversations"
	"ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/opportunities"
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"log/slog"
	"strconv"
	"time"
)

type ghlLocationServiceCfg struct {
	companyId              string
	locationId             string
	conversationProviderId string
	ghlClient              ldghlapi.GHLApiClient
	auth                   ldspec.GHLAuthService
}

type ghlLocationServiceImpl struct {
	ghlClient              ldghlapi.GHLApiClient
	auth                   ldspec.GHLAuthService
	locationId             string
	companyId              string
	conversationProviderId string
}

func newGHLLocationServiceImpl(cfg ghlLocationServiceCfg) *ghlLocationServiceImpl {
	result := ghlLocationServiceImpl{
		companyId:              cfg.companyId,
		locationId:             cfg.locationId,
		ghlClient:              cfg.ghlClient,
		conversationProviderId: cfg.conversationProviderId,
		auth:                   cfg.auth,
	}
	return &result
}

func (ghl *ghlLocationServiceImpl) CompanyId() string {
	return ghl.companyId
}

func (ghl *ghlLocationServiceImpl) LocationId() string {
	return ghl.locationId
}

func (ghl *ghlLocationServiceImpl) GetPipelines() ([]*ldspec.GHLPipeline, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetPipelines()
}

func (ghl *ghlLocationServiceImpl) GetOpportunity(opportunityId string) (*ldspec.GHLOpportunity, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetOpportunity(opportunityId)
}

func (ghl *ghlLocationServiceImpl) GetOpportunities(filter ldspec.GHLSearchOpportunitiesFilter) ([]*ldspec.GHLOpportunity, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetOpportunities(filter)
}

func (ghl *ghlLocationServiceImpl) GetCall(messageId string) (*ldspec.GHLCall, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetCall(messageId)
}

func (ghl *ghlLocationServiceImpl) ExportCallsByContact(cursor *string, limit int, contactId string) ([]*ldspec.GHLCall, *string, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doExportCallsByContact(cursor, limit, contactId)
}

func (ghl *ghlLocationServiceImpl) ExportAllCalls(cursor *string, limit int) ([]*ldspec.GHLCall, *string, error) {
	return ghl.internalExportCalls(cursor, limit, nil)
}

func (ghl *ghlLocationServiceImpl) ExportLatestCalls(cursor *string, limit int, startDate time.Time) ([]*ldspec.GHLCall, *string, error) {
	startDateStr := startDate.Format(time.RFC3339)
	slog.Info(fmt.Sprintf("exporting latest GHL calls for location %s since %s", ghl.locationId, startDateStr), "module", "impl/back/ghl")
	return ghl.internalExportCalls(cursor, limit, &startDateStr)
}

func (ghl *ghlLocationServiceImpl) RegisterCall(call *ldspec.GHLCall, contact *ldspec.GHLContact, recordingUrl string) (string, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return "", fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	result, err := ghl.doRegisterCall(call, contact, recordingUrl)
	if err != nil {
		return "", fmt.Errorf("failed to register GHL call: %w", err)
	}
	return result, nil
}

func (ghl *ghlLocationServiceImpl) SearchUsers() ([]*ldspec.GHLUserData, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetUsers()
}

func (ghl *ghlLocationServiceImpl) GetContact(contactId string) (*ldspec.GHLContact, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetContact(contactId)
}

func (ghl *ghlLocationServiceImpl) SearchContacts(searchAfter *ldspec.GHLContactSearchAfter) ([]*ldspec.GHLContact, *ldspec.GHLContactSearchAfter, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	resp, err := ghl.ghlClient.SearchContacts(ghl.locationId, searchAfter)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search contacts for location %s: %v", ghl.locationId, err)
	}
	if resp == nil {
		return nil, nil, nil
	}

	result := make([]*ldspec.GHLContact, 0, len(resp))
	var cursor *ldspec.GHLContactSearchAfter = nil
	for _, ghlContact := range resp {
		ct := &ldspec.GHLContact{
			Id:          getStr(ghlContact.Id),
			FirstName:   getStr(ghlContact.FirstName),
			PhoneNumber: getStr(ghlContact.Phone),
			LastName:    getStr(ghlContact.LastName),
			Tags:        getStrArr(ghlContact.Tags),
			DateAdded:   parseTime(ghlContact.DateAdded),
			DND:         ghl.findDnd(&ghlContact),
		}
		if ct != nil {
			result = append(result, ct)
		}
		if ghlContact.SearchAfter != nil {
			res := ldspec.GHLContactSearchAfter{}
			for _, val := range *ghlContact.SearchAfter {
				res = append(res, val)
			}
			cursor = &res
		} else {
			cursor = nil
		}
	}
	return result, cursor, nil
}

func (ghl *ghlLocationServiceImpl) GetCustomFields() ([]*ldspec.GHLCustomField, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doGetCustomFields()
}

func (ghl *ghlLocationServiceImpl) UpdateCustomField(contactId string, fieldId string, value string) error {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doUpdateCustomField(contactId, fieldId, value)
}

func (li *ghlLocationServiceImpl) findDnd(event *contacts.GetContectByIdSchema) *bool {
	return contactDnd(event)
}

// contactDnd tells whether the contact must not be called, by its do not
// disturb flag or an active call DND setting.
func contactDnd(event *contacts.GetContectByIdSchema) *bool {
	dndCall := false
	if event.DndSettings != nil && event.DndSettings.Call != nil {
		dndCall = event.DndSettings.Call.Status == "active"
	}
	if event.Dnd == nil {
		return &dndCall
	}
	dnd := *event.Dnd || dndCall
	return &dnd
}

func (ghl *ghlLocationServiceImpl) internalExportCalls(cursor *string, limit int, startDate *string) ([]*ldspec.GHLCall, *string, error) {
	if ghl.auth.LocationsJwtExpired(ghl.locationId) {
		err := ghl.auth.RefreshLocationJwt(ghl.locationId)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to refresh GHL JWT: %v", err)
		}
	}

	return ghl.doExportCalls(cursor, limit, startDate)
}

func (ghl *ghlLocationServiceImpl) doExportCalls(cursor *string, limit int, startDate *string) ([]*ldspec.GHLCall, *string, error) {
	slog.Info(fmt.Sprintf("exporting GHL calls for %s", ghl.locationId), "module", "impl/back/ghl")
	calls, err := ghl.ghlClient.ExportCalls(ghl.locationId, cursor, limit, startDate)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to export GHL calls for %s: %w", ghl.locationId, err)
	}
	slog.Info(fmt.Sprintf("returned %d GHL calls for location %s", len(calls.Messages), ghl.locationId), "module", "impl/back/ghl")

	lastId, firstDate, lastDate, result := ghl.parseCalls(startDate, calls)
	if len(calls.Messages) == 0 {
		slog.Info(fmt.Sprintf("GHL calls export returned no messages for location %s", ghl.locationId), "module", "impl/back/ghl")
		return result, nil, nil
	}
	// a page whose messages are all skipped still has the cursor of the next
	// page, as the calls may be on the next pages
	if calls.NextCursor == nil || *calls.NextCursor == "" {
		slog.Info(fmt.Sprintf("GHL calls export returned no next cursor, last id: %s, first date: %s, last date: %s, count: %d", lastId, firstDate, lastDate, len(result)), "module", "impl/back/ghl")
		return result, nil, nil
	}
	slog.Info(fmt.Sprintf("GHL calls returned next cursor %s, last id: %s, first date: %s, last date: %s, count: %d", *calls.NextCursor, lastId, firstDate, lastDate, len(result)), "module", "impl/back/ghl")
	return result, calls.NextCursor, nil
}

func (ghl *ghlLocationServiceImpl) doExportCallsByContact(cursor *string, limit int, contactId string) ([]*ldspec.GHLCall, *string, error) {
	slog.Info(fmt.Sprintf("exporting GHL calls by contact %s for %s", contactId, ghl.locationId), "module", "impl/back/ghl")
	calls, err := ghl.ghlClient.ExportCallsByContactId(ghl.locationId, cursor, limit, contactId)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to export GHL calls for %s: %w", ghl.locationId, err)
	}
	slog.Info(fmt.Sprintf("returned %d GHL calls by contact %s for location %s", len(calls.Messages), contactId, ghl.locationId), "module", "impl/back/ghl")

	lastId, firstDate, lastDate, result := ghl.parseCalls(nil, calls)
	if len(calls.Messages) == 0 {
		slog.Info(fmt.Sprintf("GHL calls by contact %s returned no messages for location %s", contactId, ghl.locationId), "module", "impl/back/ghl")
		return result, nil, nil
	}
	// a page whose messages are all skipped still has the cursor of the next
	// page, as the calls may be on the next pages
	if calls.NextCursor == nil || *calls.NextCursor == "" {
		slog.Info(fmt.Sprintf("GHL calls by contact %s export returned no next cursor, last id: %s, first date: %s, last date: %s, count: %d", contactId, lastId, firstDate, lastDate, len(result)), "module", "impl/back/ghl")
		return result, nil, nil
	}
	slog.Info(fmt.Sprintf("GHL calls by contact %s returned next cursor %s, last id: %s, first date: %s, last date: %s, count: %d", contactId, *calls.NextCursor, lastId, firstDate, lastDate, len(result)), "module", "impl/back/ghl")
	return result, calls.NextCursor, nil
}

func (ghl *ghlLocationServiceImpl) doGetPipelines() ([]*ldspec.GHLPipeline, error) {
	pipelines, err := ghl.ghlClient.GetPipelines(ghl.locationId)
	if err != nil {
		return nil, fmt.Errorf("failed to get pipelines for location %s: %v", ghl.locationId, err)
	}
	if pipelines.Pipelines == nil {
		return nil, fmt.Errorf("GHL returned no pipelines for location %s", ghl.locationId)
	}
	result := make([]*ldspec.GHLPipeline, 0, len(*pipelines.Pipelines))
	for _, pipeline := range *pipelines.Pipelines {
		if pipeline.Id == nil {
			slog.Warn(fmt.Sprintf("skipping GHL pipeline without id for location %s", ghl.locationId), "module", "impl/back/ghl")
			continue
		}
		result = append(result, &ldspec.GHLPipeline{
			Id:         *pipeline.Id,
			Name:       getStr(pipeline.Name),
			LocationId: getStr(pipeline.LocationId),
			Stages:     copyStages(pipeline.Stages),
		})
	}
	return result, nil
}

func (ghl *ghlLocationServiceImpl) doGetOpportunity(opportunityId string) (*ldspec.GHLOpportunity, error) {
	resp, err := ghl.GetOpportunities(ldspec.GHLSearchOpportunitiesFilter{
		OpportunityId: &opportunityId,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get opportunity %s: %v", opportunityId, err)
	}
	if resp == nil || len(resp) == 0 {
		return nil, nil
	}
	return resp[0], nil
}

func (ghl *ghlLocationServiceImpl) doGetOpportunities(filter ldspec.GHLSearchOpportunitiesFilter) ([]*ldspec.GHLOpportunity, error) {
	if filter.LocationId == "" {
		filter.LocationId = ghl.locationId
	}

	if filter.LocationId != ghl.locationId {
		return nil, fmt.Errorf("location id %s does not match location id %s", filter.LocationId, ghl.locationId)
	}

	resp, err := ghl.ghlClient.SearchOpportunities(filter)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, nil
	}
	result := make([]*ldspec.GHLOpportunity, 0, len(resp))
	for _, opportunity := range resp {
		if opportunity.Id == nil || opportunity.PipelineId == nil || opportunity.PipelineStageId == nil || opportunity.Contact == nil {
			jsonOpp, _ := json.Marshal(opportunity)
			slog.Warn(fmt.Sprintf("skipping GHL opportunity with missing fields: %s", string(jsonOpp)), "module", "impl/back/ghl")
			continue
		}
		contact := parseContact(*opportunity.Contact)
		if contact == nil {
			continue
		}
		opportunityRes := parseOpportunity(opportunity, contact)
		result = append(result, opportunityRes)
	}

	return result, nil
}

func (ghl *ghlLocationServiceImpl) doGetCall(messageId string) (*ldspec.GHLCall, error) {
	resp, err := ghl.ghlClient.GetCall(ghl.locationId, messageId)
	if err != nil {
		return nil, fmt.Errorf("failed to get call %s for location %s: %v", messageId, ghl.locationId, err)
	}
	if resp == nil {
		return nil, nil
	}
	if resp.MessageType == "" {
		return nil, nil
	}
	if resp.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECALL &&
		resp.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECAMPAIGNCALL &&
		resp.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECAMPAIGNMANUALCALL &&
		resp.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECUSTOMCALL &&
		resp.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPEIVRCALL {
		slog.Warn(fmt.Sprintf("GHL call %s is not a call, type: %s", messageId, resp.MessageType), "module", "impl/back/ghl")
		return nil, nil
	}
	return parseCall(*resp), nil
}

func (ghl *ghlLocationServiceImpl) doRegisterCall(call *ldspec.GHLCall, contact *ldspec.GHLContact, recordingUrl string) (string, error) {
	attachments := make([]string, 0)
	if recordingUrl != "" {
		slog.Info(fmt.Sprintf("registering call recording for location %s, contact %s, upload url: %s", ghl.locationId, contact.Id, recordingUrl), "module", "impl/back/ghl")
		upload := conversations.UploadFilesDto{
			LocationId:     ghl.locationId,
			ContactId:      contact.Id,
			AttachmentUrls: []string{recordingUrl},
		}
		r, err := ghl.ghlClient.UploadFile(ghl.locationId, upload)
		if err != nil || r == nil || len(r.UploadedFiles) == 0 {
			slog.Error(fmt.Sprintf("failed to upload call recording for location %s, contact %s: %v", ghl.locationId, contact.Id, err), "module", "impl/back/ghl")
		} else {
			for name, file := range r.UploadedFiles {
				url, ok := file.(string)
				if !ok {
					slog.Warn(fmt.Sprintf("unexpected uploaded file value for %s: %v", name, file), "module", "impl/back/ghl")
					continue
				}
				attachments = append(attachments, url)
			}
		}
	}

	status := conversations.CallDataDTOStatusCompleted
	msg := conversations.AddAnOutboundMessageJSONRequestBody{
		Call: &conversations.CallDataDTO{
			To:     call.To,
			From:   call.From,
			Status: &status,
		},
		ContactId:              &contact.Id,
		ConversationProviderId: ghl.conversationProviderId,
		Type:                   conversations.ProcessOutboundMessageBodyDtoTypeCall,
		Date:                   call.Time,
		Attachments:            &attachments,
	}
	resp, err := ghl.ghlClient.AddOutboundCall(ghl.locationId, msg)
	if err != nil {
		return "", fmt.Errorf("failed to register GHL call: %w", err)
	}
	if !resp.Success {
		return "", errors.New("GHL call API returned error")
	}
	return resp.MessageId, nil
}

func (ghl *ghlLocationServiceImpl) doGetContact(contactId string) (*ldspec.GHLContact, error) {
	contact, err := ghl.ghlClient.GetContactById(ghl.locationId, contactId)
	if err != nil {
		return nil, fmt.Errorf("failed to get contact from GHL %s: %v", contactId, err)
	}
	if contact == nil || contact.Id == nil || contact.Phone == nil {
		var jsonContact string
		marshal, err := json.Marshal(contact)
		if err == nil {
			jsonContact = string(marshal)
		}
		return nil, fmt.Errorf("invalid contact data returned from GHL API: %s", jsonContact)
	}
	ghlContact := &ldspec.GHLContact{
		Id:          getStr(contact.Id),
		FirstName:   getStr(contact.FirstName),
		PhoneNumber: getStr(contact.Phone),
		LastName:    getStr(contact.LastName),
		Tags:        getStrArr(contact.Tags),
		DateAdded:   parseTime(contact.DateAdded),
		DND:         ghl.findDnd(contact),
	}
	return ghlContact, nil
}

func (ghl *ghlLocationServiceImpl) doGetCustomFields() ([]*ldspec.GHLCustomField, error) {
	fields, err := ghl.ghlClient.GetCustomFields(ghl.locationId)
	if err != nil {
		return nil, fmt.Errorf("failed to get custom fields for location %s: %v", ghl.locationId, err)
	}
	result := make([]*ldspec.GHLCustomField, 0, len(fields))
	for _, field := range fields {
		if field.Id == nil {
			slog.Warn(fmt.Sprintf("skipping GHL custom field without id for location %s", ghl.locationId), "module", "impl/back/ghl")
			continue
		}
		result = append(result, parseCustomField(field))
	}
	return result, nil
}

func (ghl *ghlLocationServiceImpl) doUpdateCustomField(contactId string, fieldId string, value string) error {
	_, err := ghl.ghlClient.UpdateContactCustomField(ghl.locationId, contactId, fieldId, value)
	if err != nil {
		return fmt.Errorf("failed to update custom field %s for contact %s in location %s: %w", fieldId, contactId, ghl.locationId, err)
	}
	return nil
}

func (ghl *ghlLocationServiceImpl) doGetUsers() ([]*ldspec.GHLUserData, error) {
	users, err := ghl.ghlClient.SearchUsers(ghl.companyId, ghl.locationId)
	if err != nil {
		return nil, fmt.Errorf("failed to get users from GHL: %v", err)
	}
	if len(users) == 0 {
		return nil, nil
	}
	result := make([]*ldspec.GHLUserData, 0, len(users))
	for _, user := range users {
		result = append(result, &ldspec.GHLUserData{
			CompanyId: &ghl.companyId,
			UserId:    user.Id,
			UserName:  user.Name,
			Email:     user.Email,
		})
	}
	return result, nil
}

func parseCall(call conversations.GetMessageResponseDto) *ldspec.GHLCall {
	var err error
	duration := 0
	if call.Meta != nil && call.Meta.CallDuration != nil {
		duration, err = strconv.Atoi(*call.Meta.CallDuration)
		if err != nil {
			slog.Warn(fmt.Sprintf("failed to parse GHL call duration %v: %v", call.Meta.CallDuration, err), "module", "impl/back/ghl")
		}
	} else if call.Meta != nil && call.Meta.Call != nil && call.Meta.Call.Duration != nil {
		duration = int(*call.Meta.Call.Duration)
	}

	var tm time.Time
	tm, err = time.Parse(time.RFC3339, call.DateAdded)
	if err != nil {
		slog.Warn(fmt.Sprintf("failed to parse GHL call time %s: %v", call.DateAdded, err), "module", "impl/back/ghl")
	}
	var st *string = nil
	if call.Status != nil {
		st = ldutils.Ptr(string(*call.Status))
	} else if call.Meta != nil && call.Meta.Call != nil && call.Meta.Call.Status != nil {
		st = ldutils.Ptr(string(*call.Meta.Call.Status))
	} else if call.Meta != nil && call.Meta.CallStatus != nil {
		st = ldutils.Ptr(string(*call.Meta.CallStatus))
	}

	resultCall := &ldspec.GHLCall{
		Id:          call.Id,
		ContactId:   call.ContactId,
		Time:        &tm,
		Duration:    duration,
		UserId:      call.UserId,
		From:        call.From,
		To:          call.To,
		Status:      st,
		MessageType: string(call.MessageType),
		Outbound:    call.Direction == conversations.GetMessageResponseDtoDirectionOutbound,
	}
	return resultCall
}

func parseContact(schema opportunities.SearchOpportunitiesContactResponseSchema) *ldspec.GHLContact {
	if getStr(schema.Id) == "" {
		jsonSchema, _ := json.Marshal(schema)
		slog.Warn(fmt.Sprintf("GHL contact has invalid schema: %v", string(jsonSchema)), "module", "impl/back/ghl")
		return nil
	}
	tags := make([]string, 0)
	if schema.Tags != nil {
		tags = *schema.Tags
	}
	return &ldspec.GHLContact{
		Id:          getStr(schema.Id),
		FirstName:   getStr(schema.Name),
		PhoneNumber: getStr(schema.Phone),
		LastName:    "",
		Tags:        tags,
	}
}

func parseCustomField(field locations.CustomFieldSchema) *ldspec.GHLCustomField {
	var model *string = nil
	if field.Model != nil {
		model = ldutils.Ptr(string(*field.Model))
	}
	var position *int = nil
	if field.Position != nil {
		pos := int(*field.Position)
		position = &pos
	}
	return &ldspec.GHLCustomField{
		Id:              field.Id,
		Name:            field.Name,
		Model:           model,
		FieldKey:        field.FieldKey,
		Placeholder:     field.Placeholder,
		DataType:        field.DataType,
		Position:        position,
		LocationId:      field.LocationId,
		PicklistOptions: field.PicklistOptions,
	}
}

func copyStages(stages *[]opportunities.PipelineStageResponseSchema) []ldspec.GHLStage {
	if stages == nil {
		return []ldspec.GHLStage{}
	}
	ret := make([]ldspec.GHLStage, 0, len(*stages))
	for _, s := range *stages {
		if s.Id == nil {
			continue
		}
		ret = append(ret, ldspec.GHLStage{
			Id:   *s.Id,
			Name: getStr(s.Name),
		})
	}
	return ret
}

func parseTime(val *string) *time.Time {
	str := getStr(val)
	if str == "" {
		return nil
	}
	tm, err := time.Parse(time.RFC3339, str)
	if err != nil {
		slog.Warn(fmt.Sprintf("failed to parse GHL time %s: %v", str, err), "module", "impl/back/ghl")
		return nil
	}
	return &tm
}

func getStr(val *string) string {
	if val == nil {
		return ""
	}
	return *val
}

func getStrArr(val *[]string) []string {
	if val == nil {
		return []string{}
	}
	return *val
}

func parseOpportunity(opportunity opportunities.SearchOpportunitiesResponseSchema, contact *ldspec.GHLContact) *ldspec.GHLOpportunity {
	return &ldspec.GHLOpportunity{
		Id:         *opportunity.Id,
		AssignedTo: opportunity.AssignedTo,
		PipelineId: *opportunity.PipelineId,
		Stage:      *opportunity.PipelineStageId,
		Status:     getStr(opportunity.Status),
		CreatedAt:  parseTime(opportunity.CreatedAt),
		Contact:    contact,
	}
}

func (ghl *ghlLocationServiceImpl) parseCalls(startDate *string, calls *conversations.ExportMessagesResponseDto) (string, string, string, []*ldspec.GHLCall) {
	result := make([]*ldspec.GHLCall, 0, len(calls.Messages))
	lastId := ""
	firstDate := ""
	lastDate := ""
	msgTypes := make(map[string]bool)
	for _, call := range calls.Messages {
		if call.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECALL &&
			call.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECAMPAIGNCALL &&
			call.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECAMPAIGNMANUALCALL &&
			call.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPECUSTOMCALL &&
			call.MessageType != conversations.GetMessageResponseDtoMessageTypeTYPEIVRCALL {
			msgTypes[string(call.MessageType)] = true
			continue
		}
		resultCall := parseCall(call)
		if call.DateAdded != "" {
			if firstDate == "" {
				firstDate = call.DateAdded
			}
			lastDate = call.DateAdded
		}
		lastId = resultCall.Id
		if startDate != nil {
			tm, err := time.Parse(time.RFC3339, call.DateAdded)
			start, err := time.Parse(time.RFC3339, *startDate)
			if err == nil && tm.After(start) {
				result = append(result, resultCall)
			}
		} else {
			result = append(result, resultCall)
		}
	}
	slog.Info(fmt.Sprintf("GHL calls message types: %v", msgTypes), "module", "impl/back/ghl")
	return lastId, firstDate, lastDate, result
}
