package ldghlapi

import (
	"context"
	"errors"
	"fmt"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	"ld-backend/internal/impl/back/ghl/api/conversations"
	"ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	"ld-backend/internal/impl/back/ghl/api/opportunities"
	"ld-backend/internal/impl/back/ghl/api/users"
	ldspec "ld-backend/internal/spec"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"

	"github.com/labstack/echo/v4"
)

type ghlApiServer struct {
	echoSrv  *echo.Echo
	ipAddr   string
	port     int
	listener GHLApiServerHandler
	pages    map[string]string
	encrypt  GHLUserDataEncrypter
	isClosed atomic.Bool
}

// NewGHLApiServer creates the GHL api server answering with the listener;
// encrypt encrypts the user data of the simulator auth page, nil serves no
// encryption endpoint.
func NewGHLApiServer(cfg ldspec.GHLTestConfig, listener GHLApiServerHandler, encrypt GHLUserDataEncrypter) GHLApiServer {
	result := &ghlApiServer{
		echoSrv:  echo.New(),
		ipAddr:   cfg.SimulatorIPAddr,
		port:     cfg.SimulatorPort,
		listener: listener,
		pages:    cfg.SimulatorPages,
		encrypt:  encrypt,
	}
	result.isClosed.Store(true)
	return result
}

func (s *ghlApiServer) Start() error {
	if !s.isClosed.CompareAndSwap(true, false) {
		return errors.New("GHL api server already started")
	}

	oauth.RegisterHandlers(s.echoSrv, s)
	opportunities.RegisterHandlers(s.echoSrv, s)
	contacts.RegisterHandlers(s.echoSrv, s)
	conversations.RegisterHandlers(s.echoSrv, s)
	users.RegisterHandlers(s.echoSrv, s)
	locations.RegisterHandlers(s.echoSrv, s)
	s.registerSimHandlers()

	address := fmt.Sprintf("%s:%d", s.ipAddr, s.port)
	err := s.echoSrv.Start(address)
	if err != nil {
		if !s.isClosed.Load() {
			slog.Error(fmt.Sprintf("failed to start GHL api server: %v", err))
			return err
		}
	}
	slog.Info("server finished")
	return nil
}

func (s *ghlApiServer) IsRunning() bool {
	return !s.isClosed.Load()
}

func (s *ghlApiServer) Close() error {
	if !s.isClosed.CompareAndSwap(false, true) {
		return nil
	}
	return s.echoSrv.Shutdown(context.Background())
}

// agencyAuth checks the agency token of the request; a missing or invalid
// token is answered with 401.
func (s *ghlApiServer) agencyAuth(ctx echo.Context) error {
	jwt := s.findBearerToken(ctx)
	if jwt == "" {
		return echo.NewHTTPError(http.StatusUnauthorized, "no access token provided for agency request")
	}
	err := s.listener.AgencyAuth(jwt)
	if err != nil {
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	return nil
}

// locationAuth checks the location token of the request and returns its
// location; a missing or invalid token is answered with 401.
func (s *ghlApiServer) locationAuth(ctx echo.Context) (string, error) {
	jwt := s.findBearerToken(ctx)
	if jwt == "" {
		return "", echo.NewHTTPError(http.StatusUnauthorized, "no access token provided for location request")
	}
	locationId, err := s.listener.LocationAuth(jwt)
	if err != nil {
		return "", echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	return locationId, nil
}

// handlerError answers an error of the listener: an *echo.HTTPError keeps
// its status, spec.ErrGHLUnauthorized is a 401 and any other error a 500.
func handlerError(err error) error {
	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return httpErr
	}
	if errors.Is(err, ldspec.ErrGHLUnauthorized) {
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	slog.Error(fmt.Sprintf("GHL api server handler failed: %v", err))
	return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
}

func (s *ghlApiServer) findBearerToken(ctx echo.Context) string {
	auth := ctx.Request().Header.Get("Authorization")
	if len(auth) > 7 && strings.HasPrefix(auth, "Bearer ") {
		return auth[7:]
	}
	return ""
}
