package ldghlapi

import (
	"ld-backend/internal/impl/back/ghl/api/oauth"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ghlApiServer) GetInstalledLocation(ctx echo.Context, params oauth.GetInstalledLocationParams) error {
	err := s.agencyAuth(ctx)
	if err != nil {
		return err
	}
	locaArr, err := s.listener.GetInstalledLocations(params.CompanyId)
	if err != nil {
		return handlerError(err)
	}
	result := oauth.GetInstalledLocationsSuccessfulResponseDto{
		Locations: &locaArr,
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) GetLocationAccessToken(ctx echo.Context, params oauth.GetLocationAccessTokenParams) error {
	err := s.agencyAuth(ctx)
	if err != nil {
		return err
	}
	values, err := ctx.FormParams()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var req oauth.GetLocationAccessTokenFormdataRequestBody
	req.LocationId = values.Get("locationId")
	req.CompanyId = values.Get("companyId")

	accessToken, err := s.listener.GetLocationAccessToken(req)
	if err != nil {
		return handlerError(err)
	}
	result := oauth.GetLocationAccessTokenSuccessfulResponseDto{
		AccessToken: &accessToken,
		LocationId:  &req.LocationId,
	}
	return ctx.JSON(http.StatusOK, result)
}

func (s *ghlApiServer) GetAccessToken(ctx echo.Context) error {
	values, err := ctx.FormParams()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	var req oauth.GetAccessTokenFormdataRequestBody
	req.ClientId = values.Get("client_id")
	req.ClientSecret = values.Get("client_secret")
	req.GrantType = oauth.GetAccessCodebodyDtoGrantType(values.Get("grant_type"))
	req.Code = optionalValue(values.Get("code"))
	req.RefreshToken = optionalValue(values.Get("refresh_token"))
	req.RedirectUri = optionalValue(values.Get("redirect_uri"))
	if userType := values.Get("user_type"); userType != "" {
		uType := oauth.GetAccessCodebodyDtoUserType(userType)
		req.UserType = &uType
	}

	result, err := s.listener.GetAccessToken(req)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, result)
}

// optionalValue is nil for a form value that was not sent.
func optionalValue(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
