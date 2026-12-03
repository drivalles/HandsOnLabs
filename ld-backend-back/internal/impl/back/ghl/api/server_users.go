package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/users"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ghlApiServer) GetUserByLocation(ctx echo.Context, params users.GetUserByLocationParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) CreateUser(ctx echo.Context, params users.CreateUserParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) SearchUsers(ctx echo.Context, params users.SearchUsersParams) error {
	_, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	locationId := ""
	if params.LocationId != nil {
		locationId = *params.LocationId
	}
	result, err := s.listener.SearchUsers(params.CompanyId, locationId)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) FilterUsersByEmail(ctx echo.Context, params users.FilterUsersByEmailParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) DeleteUser(ctx echo.Context, userId string, params users.DeleteUserParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}

func (s *ghlApiServer) GetUser(ctx echo.Context, userId string, params users.GetUserParams) error {
	locationId, err := s.locationAuth(ctx)
	if err != nil {
		return err
	}
	result, err := s.listener.GetUserById(locationId, userId)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) UpdateUser(ctx echo.Context, userId string, params users.UpdateUserParams) error {
	ctx.Error(echo.ErrNotImplemented)
	return nil
}
