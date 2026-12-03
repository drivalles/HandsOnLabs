package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/contacts"
	ldspec "ld-backend/internal/spec"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ghlApiServer) GetContacts(ctx echo.Context, params contacts.GetContactsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateContact(ctx echo.Context, params contacts.CreateContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddRemoveContactFromBusiness(ctx echo.Context, params contacts.AddRemoveContactFromBusinessParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateAssociation(ctx echo.Context, pType string, params contacts.CreateAssociationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetContactsByBusinessId(ctx echo.Context, businessId string, params contacts.GetContactsByBusinessIdParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) SearchContactsAdvanced(ctx echo.Context, params contacts.SearchContactsAdvancedParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	body := contacts.SearchContactsAdvancedJSONRequestBody{}
	err = ctx.Bind(&body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	// the cursor is decoded from JSON as a plain list
	var searchAfter *ldspec.GHLContactSearchAfter
	if raw, ok := body["searchAfter"].([]interface{}); ok {
		cursor := ldspec.GHLContactSearchAfter(raw)
		searchAfter = &cursor
	}
	result, err := s.listener.SearchContacts(locationId, searchAfter)
	if err != nil {
		return handlerError(err)
	}
	answer := contacts.SearchAdvancedSucessfullResponseDto{
		Contacts: &result,
	}
	return ctx.JSON(http.StatusOK, answer)
}

func (s *ghlApiServer) GetDuplicateContact(ctx echo.Context, params contacts.GetDuplicateContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpsertContact(ctx echo.Context, params contacts.UpsertContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteContact(ctx echo.Context, contactId string, params contacts.DeleteContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetContact(ctx echo.Context, contactId string, params contacts.GetContactParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	result, err := s.listener.GetContactById(locationId, contactId)
	if err != nil {
		return handlerError(err)
	}
	answer := contacts.ContactsByIdSuccessfulResponseDto{
		Contact: result,
	}
	return ctx.JSON(http.StatusOK, answer)
}

func (s *ghlApiServer) UpdateContact(ctx echo.Context, contactId string, params contacts.UpdateContactParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	body := contacts.UpdateContactJSONRequestBody{}
	err = ctx.Bind(&body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	result, err := s.listener.UpdateContact(locationId, contactId, body)
	if err != nil {
		return handlerError(err)
	}
	succeeded := true
	answer := contacts.UpdateContactsSuccessfulResponseDto{
		Contact:  result,
		Succeded: &succeeded,
	}
	return ctx.JSON(http.StatusOK, answer)
}

func (s *ghlApiServer) GetAppointmentsForContact(ctx echo.Context, contactId string, params contacts.GetAppointmentsForContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) RemoveContactFromEveryCampaign(ctx echo.Context, contactId string, params contacts.RemoveContactFromEveryCampaignParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) RemoveContactFromCampaign(ctx echo.Context, contactId string, campaignId string, params contacts.RemoveContactFromCampaignParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddContactToCampaign(ctx echo.Context, contactId string, campaignId string, params contacts.AddContactToCampaignParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) RemoveFollowersContact(ctx echo.Context, contactId string, params contacts.RemoveFollowersContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddFollowersContact(ctx echo.Context, contactId string, params contacts.AddFollowersContactParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetAllNotes(ctx echo.Context, contactId string, params contacts.GetAllNotesParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateNote(ctx echo.Context, contactId string, params contacts.CreateNoteParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteNote(ctx echo.Context, contactId string, id string, params contacts.DeleteNoteParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetNote(ctx echo.Context, contactId string, id string, params contacts.GetNoteParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateNote(ctx echo.Context, contactId string, id string, params contacts.UpdateNoteParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) RemoveTags(ctx echo.Context, contactId string, params contacts.RemoveTagsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddTags(ctx echo.Context, contactId string, params contacts.AddTagsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetAllTasks(ctx echo.Context, contactId string, params contacts.GetAllTasksParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateTask(ctx echo.Context, contactId string, params contacts.CreateTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteTask(ctx echo.Context, contactId string, taskId string, params contacts.DeleteTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetTask(ctx echo.Context, contactId string, taskId string, params contacts.GetTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateTask(ctx echo.Context, contactId string, taskId string, params contacts.UpdateTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateTaskCompleted(ctx echo.Context, contactId string, taskId string, params contacts.UpdateTaskCompletedParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteContactFromWorkflow(ctx echo.Context, contactId string, workflowId string, params contacts.DeleteContactFromWorkflowParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddContactToWorkflow(ctx echo.Context, contactId string, workflowId string, params contacts.AddContactToWorkflowParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}
