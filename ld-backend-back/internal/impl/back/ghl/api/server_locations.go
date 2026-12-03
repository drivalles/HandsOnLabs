package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/locations"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ghlApiServer) CreateLocation(ctx echo.Context, params locations.CreateLocationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) SearchLocations(ctx echo.Context, params locations.SearchLocationsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteLocation(ctx echo.Context, locationId string, params locations.DeleteLocationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetLocation(ctx echo.Context, locationId string, params locations.GetLocationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) PutLocation(ctx echo.Context, locationId string, params locations.PutLocationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetCustomFields(ctx echo.Context, locationId string, params locations.GetCustomFieldsParams) error {
	_, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	fields, err := s.listener.GetCustomFields(locationId)
	if err != nil {
		return handlerError(err)
	}
	result := locations.CustomFieldsListSuccessfulResponseDto{
		CustomFields: &fields,
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) CreateCustomField(ctx echo.Context, locationId string, params locations.CreateCustomFieldParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UploadFileCustomFields(ctx echo.Context, locationId string, params locations.UploadFileCustomFieldsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteCustomField(ctx echo.Context, locationId string, id string, params locations.DeleteCustomFieldParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetCustomField(ctx echo.Context, locationId string, id string, params locations.GetCustomFieldParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateCustomField(ctx echo.Context, locationId string, id string, params locations.UpdateCustomFieldParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetCustomValues(ctx echo.Context, locationId string, params locations.GetCustomValuesParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateCustomValue(ctx echo.Context, locationId string, params locations.CreateCustomValueParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteCustomValue(ctx echo.Context, locationId string, id string, params locations.DeleteCustomValueParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetCustomValue(ctx echo.Context, locationId string, id string, params locations.GetCustomValueParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateCustomValue(ctx echo.Context, locationId string, id string, params locations.UpdateCustomValueParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateRecurringTask(ctx echo.Context, locationId string, params locations.CreateRecurringTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteRecurringTask(ctx echo.Context, locationId string, id string, params locations.DeleteRecurringTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetRecurringTaskById(ctx echo.Context, locationId string, id string, params locations.GetRecurringTaskByIdParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateRecurringTask(ctx echo.Context, locationId string, id string, params locations.UpdateRecurringTaskParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetLocationTags(ctx echo.Context, locationId string, params locations.GetLocationTagsParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateTag(ctx echo.Context, locationId string, params locations.CreateTagParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteTag(ctx echo.Context, locationId string, tagId string, params locations.DeleteTagParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetTagById(ctx echo.Context, locationId string, tagId string, params locations.GetTagByIdParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) UpdateTag(ctx echo.Context, locationId string, tagId string, params locations.UpdateTagParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) TaskSearch(ctx echo.Context, locationId string, params locations.TaskSearchParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GETAllOrEmailSmsTemplates(ctx echo.Context, locationId string, params locations.GETAllOrEmailSmsTemplatesParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DELETEAnEmailSmsTemplate(ctx echo.Context, locationId string, id string, params locations.DELETEAnEmailSmsTemplateParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetTimezones(ctx echo.Context, locationId string, params locations.GetTimezonesParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}
