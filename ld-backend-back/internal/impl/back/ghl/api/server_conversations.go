package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/conversations"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ghlApiServer) CreateConversation(ctx echo.Context, params conversations.CreateConversationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetMessageTranscription(ctx echo.Context, locationId string, messageId string, params conversations.GetMessageTranscriptionParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DownloadMessageTranscription(ctx echo.Context, locationId string, messageId string, params conversations.DownloadMessageTranscriptionParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) SendANewMessage(ctx echo.Context, params conversations.SendANewMessageParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CancelScheduledEmailMessage(ctx echo.Context, emailMessageId string) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetEmailById(ctx echo.Context, id string) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) ExportMessagesByLocation(ctx echo.Context, params conversations.ExportMessagesByLocationParams) error {
	_, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	limit := 0
	if params.Limit != nil {
		limit = int(*params.Limit)
	}
	response, err := s.listener.ExportCalls(params.LocationId, params.Cursor, limit, params.StartDate, params.ContactId)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, response)
}

func (s *ghlApiServer) AddAnInboundMessage(ctx echo.Context, params conversations.AddAnInboundMessageParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) AddAnOutboundMessage(ctx echo.Context, params conversations.AddAnOutboundMessageParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	body := conversations.AddAnOutboundMessageJSONRequestBody{}
	err = ctx.Bind(&body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	response, err := s.listener.AddOutboundCall(locationId, body)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, response)
}

func (s *ghlApiServer) SendReviewReply(ctx echo.Context, params conversations.SendReviewReplyParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UploadFileAttachments(ctx echo.Context, params conversations.UploadFileAttachmentsParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	body := conversations.UploadFilesDto{}
	err = ctx.Bind(&body)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	response, err := s.listener.UploadFiles(locationId, body)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, response)
}

func (s *ghlApiServer) CompleteFileUpload(ctx echo.Context, params conversations.CompleteFileUploadParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) InitiateFileUpload(ctx echo.Context, params conversations.InitiateFileUploadParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetMessage(ctx echo.Context, id string, params conversations.GetMessageParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	response, err := s.listener.GetCall(locationId, id)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, response)
}

func (s *ghlApiServer) AddMessageAttachments(ctx echo.Context, messageId string, params conversations.AddMessageAttachmentsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetMessageRecording(ctx echo.Context, messageId string, locationId string, params conversations.GetMessageRecordingParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CancelScheduledMessage(ctx echo.Context, messageId string, params conversations.CancelScheduledMessageParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateMessageStatus(ctx echo.Context, messageId string, params conversations.UpdateMessageStatusParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetAllCustomSubtypes(ctx echo.Context, params conversations.GetAllCustomSubtypesParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateCustomSubtype(ctx echo.Context, params conversations.CreateCustomSubtypeParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateCustomSubtype(ctx echo.Context, id string, params conversations.UpdateCustomSubtypeParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetContactUnsubscriptionStatus(ctx echo.Context, params conversations.GetContactUnsubscriptionStatusParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UserSubscriptionChange(ctx echo.Context, params conversations.UserSubscriptionChangeParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) LiveChatAgentTyping(ctx echo.Context, params conversations.LiveChatAgentTypingParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) SearchConversation(ctx echo.Context, params conversations.SearchConversationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteConversation(ctx echo.Context, conversationId string, params conversations.DeleteConversationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetConversation(ctx echo.Context, conversationId string, params conversations.GetConversationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateConversation(ctx echo.Context, conversationId string, params conversations.UpdateConversationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetMessages(ctx echo.Context, conversationId string, params conversations.GetMessagesParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}
