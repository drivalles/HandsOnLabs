package ldghlapi

import (
	ldspec "ld-backend/internal/spec"
	"net/http"
	"sort"

	"github.com/labstack/echo/v4"
)

// simCompany is a company of the simulation with its installed locations,
// as the simulator pages show it.
type simCompany struct {
	CompanyId string        `json:"companyId"`
	Locations []simLocation `json:"locations"`
}

// simLocation is an installed location of the simulation with its users.
type simLocation struct {
	LocationId string               `json:"locationId"`
	Name       string               `json:"name"`
	Users      []ldspec.GHLUserData `json:"users"`
}

// registerSimHandlers adds the routes of the simulator pages: the html pages
// configured and the simulation data they read.
func (s *ghlApiServer) registerSimHandlers() {
	for path, file := range s.pages {
		s.echoSrv.GET(path, func(ctx echo.Context) error {
			return ctx.File(file)
		})
	}
	s.echoSrv.GET("/sim/companies", s.listSimCompanies)
	s.echoSrv.POST("/sim/encrypt", s.encryptSimUserData)
}

// simEncryptedData is the encrypted user data the auth page saves.
type simEncryptedData struct {
	EncryptedData string `json:"encryptedData"`
}

// encryptSimUserData answers the GHL user data of the body encrypted, as GHL
// gives it to the app pages; without activeLocation the user has no location
// open.
func (s *ghlApiServer) encryptSimUserData(ctx echo.Context) error {
	if s.encrypt == nil {
		return echo.NewHTTPError(http.StatusNotFound, "the GHL api server encrypts no user data")
	}
	var data ldspec.GHLUserData
	if err := ctx.Bind(&data); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid user data: "+err.Error())
	}
	if data.UserId == nil || data.CompanyId == nil {
		return echo.NewHTTPError(http.StatusBadRequest, "the user data needs userId and companyId")
	}
	encrypted, err := s.encrypt(&data)
	if err != nil {
		return handlerError(err)
	}
	return ctx.JSON(http.StatusOK, simEncryptedData{EncryptedData: encrypted})
}

// listSimCompanies answers the companies of the simulation by id, each with
// its installed locations by id and their users, as the GHL user data the
// app pages receive.
func (s *ghlApiServer) listSimCompanies(ctx echo.Context) error {
	repo, ok := s.listener.(GHLApiServerSimulationRepo)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "the GHL api server has no simulation")
	}
	result := make([]simCompany, 0)
	for _, listed := range repo.ListCompanies() {
		company := repo.GetCompany(listed.CompanyId)
		locations := make([]simLocation, 0, len(company.Locations))
		for locationId, loc := range company.Locations {
			locations = append(locations, simLocation{
				LocationId: locationId,
				Name:       loc.Installed.Name,
				Users:      toSimUsers(company.CompanyId, locationId, loc),
			})
		}
		sort.Slice(locations, func(i, j int) bool {
			return locations[i].LocationId < locations[j].LocationId
		})
		result = append(result, simCompany{CompanyId: company.CompanyId, Locations: locations})
	}
	return ctx.JSON(http.StatusOK, result)
}

// toSimUsers is the users of the location as GHL user data, with the
// location as their active location.
func toSimUsers(companyId string, locationId string, loc GHLSimulatedLocation) []ldspec.GHLUserData {
	result := make([]ldspec.GHLUserData, 0, len(loc.Users))
	for _, user := range loc.Users {
		data := ldspec.GHLUserData{
			UserId:         user.Id,
			UserName:       user.Name,
			Email:          user.Email,
			CompanyId:      &companyId,
			ActiveLocation: &locationId,
		}
		if user.Roles != nil {
			data.Role = user.Roles.Role
			data.Type = user.Roles.Type
		}
		result = append(result, data)
	}
	return result
}
