package ldghlapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	comm "ld-backend/internal/impl/back/ghl/api/common"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	locs "ld-backend/internal/impl/back/ghl/api/locations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	opp "ld-backend/internal/impl/back/ghl/api/opportunities"
	users "ld-backend/internal/impl/back/ghl/api/users"
	ldutils "ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

var _ GHLApiClient = (*ghlApiClientImpl)(nil)

// DefaultGHLApiTimeout is the request timeout when the config sets none.
const DefaultGHLApiTimeout = 30 * time.Second

type ghlApiClientImpl struct {
	baseUrl             string
	oauthClient         *oauth.ClientWithResponses
	contactsClient      *contacts.ClientWithResponses
	opportunitiesClient *opp.ClientWithResponses
	conversationsClient *conv.ClientWithResponses
	usersClient         *users.ClientWithResponses
	locationsClient     *locs.ClientWithResponses
	jwtResolver         JwtResolver
	clientCred          ldspec.GHLClientCredentials
	appId               string
	generalLimiter      *rate.Limiter
	companyLimiters     sync.Map
	locationLimiters    sync.Map
	reqCount            atomic.Int64
	timeout             time.Duration
}

func NewGHLApiClient(cfg ldspec.GHLConfig, resolver JwtResolver) (GHLApiClient, error) {
	c, err := oauth.NewClientWithResponses(cfg.GHLBaseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create oath client: %v", err)
	}

	cc, err := contacts.NewClientWithResponses(cfg.GHLBaseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create contacts client: %v", err)
	}

	oc, err := opp.NewClientWithResponses(cfg.GHLBaseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create opportunities client: %v", err)
	}

	convers, err := conv.NewClientWithResponses(cfg.GHLBaseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create conversations client: %v", err)
	}

	usrs, err := users.NewClientWithResponses(cfg.GHLBaseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create users client: %v", err)
	}

	lc, err := locs.NewClientWithResponses(cfg.GHLBaseUrl)
	if err != nil {
		return nil, fmt.Errorf("failed to create locations client: %v", err)
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultGHLApiTimeout
	}

	result := ghlApiClientImpl{
		baseUrl:             cfg.GHLBaseUrl,
		oauthClient:         c,
		contactsClient:      cc,
		opportunitiesClient: oc,
		conversationsClient: convers,
		usersClient:         usrs,
		locationsClient:     lc,
		clientCred:          cfg.OAuthCred,
		jwtResolver:         resolver,
		appId:               cfg.AppId,
		generalLimiter:      rate.NewLimiter(ghlRateLimit, ghlRateBurst),
		timeout:             timeout,
	}
	return &result, nil
}

func (ghlC *ghlApiClientImpl) RefreshToken(companyId string, refreshToken string, uType oauth.GetAccessCodebodyDtoUserType) (*oauth.GetAccessCodeSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getCompanyLimiter(companyId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doRefreshToken(ctx, refreshToken, uType)
	ghlC.registerGHLRequest("refresh-access-token", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) SubmitOAuth(code string) (*oauth.GetAccessCodeSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.generalLimiter.Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doSubmitOAuth(ctx, code)
	ghlC.registerGHLRequest("submit-oauth", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) GetInstalledLocations(companyId string) (*oauth.GetInstalledLocationsSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getCompanyLimiter(companyId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetInstalledLocations(ctx, companyId)
	ghlC.registerGHLRequest("get-installed-locations", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) GetLocationToken(body oauth.GetLocationAccessTokenFormdataRequestBody) (*oauth.GetLocationAccessTokenSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(body.LocationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetLocationToken(ctx, body)
	ghlC.registerGHLRequest("get-location-token", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) GetPipelines(locationId string) (*opp.GetPipelinesSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetPipelines(ctx, locationId)
	ghlC.registerGHLRequest("get-pipelines", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) SearchOpportunities(filters ldspec.GHLSearchOpportunitiesFilter) ([]opp.SearchOpportunitiesResponseSchema, error) {
	return ghlC.doSearchOpportunities(filters)
}

func (ghlC *ghlApiClientImpl) GetCall(locationId string, messageId string) (*conv.GetMessageResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetCall(ctx, locationId, messageId)
	ghlC.registerGHLRequest("get-call", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) ExportCalls(locationId string, cursor *string, limit int, startDate *string) (*conv.ExportMessagesResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doExportCalls(ctx, locationId, cursor, limit, startDate, nil)
	ghlC.registerGHLRequest("export-calls", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) ExportCallsByContactId(locationId string, cursor *string, limit int, contactId string) (*conv.ExportMessagesResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doExportCalls(ctx, locationId, cursor, limit, nil, &contactId)
	ghlC.registerGHLRequest("export-calls-by-contact", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) AddOutboundCall(locationId string, body conv.AddAnOutboundMessageJSONRequestBody) (*conv.ProcessMessageResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doAddOutboundCall(ctx, locationId, body)
	ghlC.registerGHLRequest("add-outbound-call", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) UploadFile(locationId string, req conv.UploadFilesDto) (*conv.UploadFilesResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doUploadFile(ctx, locationId, req)
	ghlC.registerGHLRequest("upload-file", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) GetContactById(locationId string, contactId string) (*contacts.GetContectByIdSchema, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetContactById(ctx, locationId, contactId)
	ghlC.registerGHLRequest("get-contact-by-id", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) UpdateContactCustomField(locationId string, contactId string, fieldId string, value interface{}) (*contacts.GetContectByIdSchema, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doUpdateContactCustomField(ctx, locationId, contactId, fieldId, value)
	ghlC.registerGHLRequest("update-contact-custom-field", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) SearchContacts(locationId string, searchAfter *ldspec.GHLContactSearchAfter) ([]contacts.GetContectByIdSchema, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doSearchContacts(ctx, locationId, searchAfter)
	ghlC.registerGHLRequest("search-contacts", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) SearchUsers(companyId string, locationId string) ([]users.UserSchema, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.findLimiter(companyId, locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doSearchUsers(ctx, companyId, locationId)
	ghlC.registerGHLRequest("search-users", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) GetUserById(locationId string, userId string) (*users.UserSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetUser(ctx, locationId, userId)
	ghlC.registerGHLRequest("get-user-by-id", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (ghlC *ghlApiClientImpl) GetCustomFields(locationId string) ([]locs.CustomFieldSchema, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(locationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	startTs := time.Now()
	result, resp, err := ghlC.doGetCustomFields(ctx, locationId)
	ghlC.registerGHLRequest("get-custom-fields", resp, startTs)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// newContext returns the context of a request, which expires after the
// configured timeout.
func (ghlC *ghlApiClientImpl) newContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), ghlC.timeout)
}

// addLocationJwt authorizes the request with the location token; a resolver
// without a token for the location fails the request with
// ldspec.ErrGHLUnauthorized before it is sent.
func (ghlC *ghlApiClientImpl) addLocationJwt(locationId string) func(_ context.Context, req *http.Request) error {
	var jwt = ""
	if ghlC.jwtResolver != nil {
		jwt = ghlC.jwtResolver.LocationJwt(locationId)
		if jwt == "" {
			return func(_ context.Context, _ *http.Request) error {
				return fmt.Errorf("%w: GHL location %s has no access token", ldspec.ErrGHLUnauthorized, locationId)
			}
		}
	}
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+jwt)
		return nil
	}
}

// addAgencyJwt authorizes the request with the agency token; a resolver
// without a token for the company fails the request with
// ldspec.ErrGHLUnauthorized before it is sent.
func (ghlC *ghlApiClientImpl) addAgencyJwt(companyId string) func(_ context.Context, req *http.Request) error {
	jwt := ""
	if ghlC.jwtResolver != nil {
		jwt = ghlC.jwtResolver.AgencyJwt(companyId)
		if jwt == "" {
			return func(_ context.Context, _ *http.Request) error {
				return fmt.Errorf("%w: GHL company %s has no access token", ldspec.ErrGHLUnauthorized, companyId)
			}
		}
	}
	return func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+jwt)
		return nil
	}
}

func (ghlC *ghlApiClientImpl) doSearchUsers(ctx context.Context, companyId string, locationId string) ([]users.UserSchema, *http.Response, error) {
	params := users.SearchUsersParams{
		Version:    users.SearchUsersParamsVersionN20210728,
		LocationId: &locationId,
		CompanyId:  companyId,
	}
	resp, err := ghlC.usersClient.SearchUsersWithResponse(ctx, &params, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to search users: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil && resp.JSON200.Users != nil {
		return *resp.JSON200.Users, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to search users", resp.JSON401, resp.HTTPResponse, params, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to search users", resp.JSON400, resp.HTTPResponse, params, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to search users", resp.JSON422, resp.HTTPResponse, params, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to search users: unexpected status code: %d, body %s", resp.HTTPResponse.StatusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doGetUser(ctx context.Context, locationId, userId string) (*users.UserSuccessfulResponseDto, *http.Response, error) {
	params := users.GetUserParams{
		Version: users.GetUserParamsVersionN20210728,
	}
	resp, err := ghlC.usersClient.GetUserWithResponse(ctx, userId, &params, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get user: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get user", resp.JSON401, resp.HTTPResponse, params, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get user", resp.JSON400, resp.HTTPResponse, params, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get user", resp.JSON422, resp.HTTPResponse, params, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get user: unexpected status code: %d, body %s", resp.HTTPResponse.StatusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doRefreshToken(ctx context.Context, refreshToken string, uType oauth.GetAccessCodebodyDtoUserType) (*oauth.GetAccessCodeSuccessfulResponseDto, *http.Response, error) {
	req := ghlC.createRefreshTokenReq(refreshToken, uType)
	resp, err := ghlC.oauthClient.GetAccessTokenWithFormdataBodyWithResponse(ctx, req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get access token: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit("--", resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, resp.HTTPResponse, nil
	}
	req.RefreshToken = ldutils.Ptr("****")
	req.ClientSecret = "****"
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to refresh access token code", resp.JSON401, resp.HTTPResponse, req, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to refresh access token code", resp.JSON400, resp.HTTPResponse, req, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to refresh access token code", resp.JSON422, resp.HTTPResponse, req, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to refresh access token code: unexpected status code: %d, body %s", resp.HTTPResponse.StatusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doSubmitOAuth(ctx context.Context, code string) (*oauth.GetAccessCodeSuccessfulResponseDto, *http.Response, error) {
	req := ghlC.createSubmitOAuthReq(code)
	resp, err := ghlC.oauthClient.GetAccessTokenWithFormdataBodyWithResponse(ctx, req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get access token: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit("--", resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, resp.HTTPResponse, nil
	}
	req.Code = ldutils.Ptr("****")
	req.RefreshToken = ldutils.Ptr("****")
	req.ClientSecret = "****"
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get access token code", resp.JSON401, resp.HTTPResponse, req, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get access token code", resp.JSON400, resp.HTTPResponse, req, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get access token code", resp.JSON422, resp.HTTPResponse, req, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get access token code: unexpected status code: %d, body: %s", resp.HTTPResponse.StatusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doGetInstalledLocations(ctx context.Context, companyId string) (*oauth.GetInstalledLocationsSuccessfulResponseDto, *http.Response, error) {
	req := ghlC.createInstallLocationsReq(companyId)
	resp, err := ghlC.oauthClient.GetInstalledLocationWithResponse(ctx, &req, ghlC.addAgencyJwt(companyId))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get installed locations: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(companyId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get installed locations", resp.JSON401, resp.HTTPResponse, req, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get installed locations", resp.JSON400, resp.HTTPResponse, req, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get installed locations", resp.JSON422, resp.HTTPResponse, req, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("unexpected status code: %d, response is nil, body: %s", resp.HTTPResponse.StatusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doGetLocationToken(ctx context.Context, body oauth.GetLocationAccessTokenFormdataRequestBody) (*oauth.GetLocationAccessTokenSuccessfulResponseDto, *http.Response, error) {
	params := oauth.GetLocationAccessTokenParams{Version: oauth.GetLocationAccessTokenParamsVersionN20210728}
	resp, err := ghlC.oauthClient.GetLocationAccessTokenWithFormdataBodyWithResponse(ctx, &params, body, ghlC.addAgencyJwt(body.CompanyId))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get access token: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(body.CompanyId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get location token", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get location token", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get location token", resp.JSON422, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("unexpected status code: %d, response is nil, body: %s", resp.HTTPResponse.StatusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doGetPipelines(ctx context.Context, locationId string) (*opp.GetPipelinesSuccessfulResponseDto, *http.Response, error) {
	body := opp.GetPipelinesParams{LocationId: locationId, Version: opp.GetPipelinesParamsVersionN20210728}
	resp, err := ghlC.opportunitiesClient.GetPipelinesWithResponse(ctx, &body, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get pipelines: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get pipelines", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get pipelines", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	if statusCode == 422 {
		// the generated response has no 422 model, the message is in the body
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get pipelines", nil, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get pipelines: unexpected status code: %d, response is nil", resp.HTTPResponse.StatusCode)
}

func (ghlC *ghlApiClientImpl) doSearchOpportunities(filters ldspec.GHLSearchOpportunitiesFilter) ([]opp.SearchOpportunitiesResponseSchema, error) {
	result := make([]opp.SearchOpportunitiesResponseSchema, 0)
	page := 0
	for {
		data, err := ghlC.searchOpportunitiesPage(filters, page)
		if err != nil {
			return nil, fmt.Errorf("failed to search opportunities in GHL: %w", err)
		}
		if data == nil || data.Opportunities == nil {
			slog.Warn("got nil opportunities response", "module", "impl/back/ghl")
			break
		}
		if len(*data.Opportunities) == 0 {
			break
		}
		result = append(result, *data.Opportunities...)
		page++
		if int(data.Total) <= len(result) {
			break
		}
	}
	return result, nil
}

// searchOpportunitiesPage reads one page of opportunities with its own
// timeout, so a search of many pages is not cut by a single timeout.
func (ghlC *ghlApiClientImpl) searchOpportunitiesPage(filters ldspec.GHLSearchOpportunitiesFilter, page int) (*opp.PostSearchSuccessfulResponseDto, error) {
	ctx, cancel := ghlC.newContext()
	defer cancel()
	err := ghlC.getLocationLimiter(filters.LocationId).Wait(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to wait for rate limiter: %v", err)
	}
	return ghlC.doSearchOpportunitiesPage(ctx, filters, page)
}

func (ghlC *ghlApiClientImpl) doSearchOpportunitiesPage(ctx context.Context, filters ldspec.GHLSearchOpportunitiesFilter, page int) (*opp.PostSearchSuccessfulResponseDto, error) {
	params := opp.SearchOpportunitiesAdvancedParams{Version: opp.SearchOpportunitiesAdvancedParamsVersionN20210728}
	filter := ghlC.createFilter(filters)
	body := opp.SearchOpportunitiesAdvancedJSONRequestBody{
		LocationId: filters.LocationId,
		Filters:    &filter,
		Page:       float32(page),
		Limit:      500,
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search opportunities request: %v", err)
	}
	resp, err := ghlC.opportunitiesClient.SearchOpportunitiesAdvancedWithBodyWithResponse(ctx, &params, "application/json", strings.NewReader(string(rawBody)), ghlC.addLocationJwt(filters.LocationId))
	if err != nil {
		return nil, fmt.Errorf("failed to search opportunities: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(filters.LocationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to search opportunities", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, errors.New(ghlC.msg400("failed to search opportunities", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	if statusCode == 422 {
		return nil, errors.New(ghlC.msg422("failed to search opportunities", resp.JSON422, resp.HTTPResponse, body, resp.Body))
	}
	return nil, fmt.Errorf("failed to search opportunities: unexpected status code: %d, response is nil", resp.HTTPResponse.StatusCode)
}

func (ghlC *ghlApiClientImpl) doGetCall(ctx context.Context, locationId string, messageId string) (*conv.GetMessageResponseDto, *http.Response, error) {
	req := conv.GetMessageParams{Version: conv.GetMessageParamsVersionN20210415}
	resp, err := ghlC.conversationsClient.GetMessageWithResponse(ctx, messageId, &req, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get call", resp.JSON401, resp.HTTPResponse, req, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get call", resp.JSON400, resp.HTTPResponse, req, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get call: unexpected status code: %d, response is nil", statusCode)
}

func (ghlC *ghlApiClientImpl) doExportCalls(ctx context.Context, locationId string, cursor *string, limit int, startDate *string, contactId *string) (*conv.ExportMessagesResponseDto, *http.Response, error) {
	lm := float32(limit)
	sortBy := conv.UpdatedAt
	sortOrder := conv.ExportMessagesByLocationParamsSortOrderDesc
	channel := conv.ExportMessagesByLocationParamsChannelCall
	req := conv.ExportMessagesByLocationParams{
		LocationId: locationId,
		Cursor:     cursor,
		Limit:      &lm,
		Version:    conv.ExportMessagesByLocationParamsVersionN20210415,
		SortBy:     &sortBy,
		SortOrder:  &sortOrder,
		StartDate:  startDate,
		ContactId:  contactId,
		Channel:    &channel,
	}
	resp, err := ghlC.conversationsClient.ExportMessagesByLocationWithResponse(ctx, &req, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to export calls", resp.JSON401, resp.HTTPResponse, req, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to export calls", resp.JSON400, resp.HTTPResponse, req, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to export calls: unexpected status code: %d, response is nil", statusCode)
}

func (ghlC *ghlApiClientImpl) doAddOutboundCall(ctx context.Context, locationId string, body conv.AddAnOutboundMessageJSONRequestBody) (*conv.ProcessMessageResponseDto, *http.Response, error) {
	params := conv.AddAnOutboundMessageParams{Version: conv.AddAnOutboundMessageParamsVersionN20210415}
	resp, err := ghlC.conversationsClient.AddAnOutboundMessageWithResponse(ctx, &params, body, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to add outbound call", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to add outbound call", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to add outbound call: unexpected status code: %d, response is nil", statusCode)
}

func (ghlC *ghlApiClientImpl) doUploadFile(ctx context.Context, locationId string, req conv.UploadFilesDto) (*conv.UploadFilesResponseDto, *http.Response, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create upload file: %v", err)
	}
	var params = &conv.UploadFileAttachmentsParams{Version: conv.UploadFileAttachmentsParamsVersionN20210415}
	resp, err := ghlC.conversationsClient.UploadFileAttachmentsWithBodyWithResponse(ctx, params, "application/json", bytes.NewReader(body), ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		return resp.JSON200, resp.HTTPResponse, nil
	}
	if statusCode == 201 && resp.JSON201 != nil {
		return resp.JSON201, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to upload file", resp.JSON401, resp.HTTPResponse, req, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to upload file", resp.JSON400, resp.HTTPResponse, req, resp.Body))
	}
	if statusCode == 413 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg413("failed to upload file", resp.JSON413, resp.HTTPResponse, req, resp.Body))
	}
	if statusCode == 415 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg415("failed to upload file", resp.JSON415, resp.HTTPResponse, req, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to upload file: unexpected status code: %d, response is nil", statusCode)
}

func (ghlC *ghlApiClientImpl) doGetContactById(ctx context.Context, locationId string, contactId string) (*contacts.GetContectByIdSchema, *http.Response, error) {
	params := &contacts.GetContactParams{
		Version: contacts.GetContactParamsVersionN20210728,
	}
	resp, err := ghlC.contactsClient.GetContactWithResponse(ctx, contactId, params, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		if resp.JSON200.Contact == nil {
			return nil, resp.HTTPResponse, fmt.Errorf("failed to get contact by id: GHL returned no contact %s", contactId)
		}
		return resp.JSON200.Contact, resp.HTTPResponse, nil
	}
	body := make(map[string]interface{})
	body["contactId"] = contactId
	body["locationId"] = locationId
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get contact", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get contact by id", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get contact by id", resp.JSON422, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get contact by id: unexpected status code: %d, response is nil", statusCode)
}

func (ghlC *ghlApiClientImpl) doUpdateContactCustomField(ctx context.Context, locationId string, contactId string, fieldId string, value interface{}) (*contacts.GetContectByIdSchema, *http.Response, error) {
	params := &contacts.UpdateContactParams{
		Version: contacts.UpdateContactParamsVersionN20210728,
	}
	rawField, err := json.Marshal(map[string]interface{}{"id": fieldId, "value": value})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create custom field value: %v", err)
	}
	var field contacts.UpdateContactDto_CustomFields_Item
	err = field.UnmarshalJSON(rawField)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create custom field value: %v", err)
	}
	body := contacts.UpdateContactJSONRequestBody{
		CustomFields: &[]contacts.UpdateContactDto_CustomFields_Item{field},
	}
	resp, err := ghlC.contactsClient.UpdateContactWithResponse(ctx, contactId, params, body, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		if resp.JSON200.Contact == nil {
			return nil, resp.HTTPResponse, fmt.Errorf("failed to update contact custom field: GHL returned no contact %s", contactId)
		}
		return resp.JSON200.Contact, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to update contact custom field", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to update contact custom field", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to update contact custom field", resp.JSON422, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to update contact custom field: unexpected status code: %d, body %s", statusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) doSearchContacts(ctx context.Context, locationId string, searchAfter *ldspec.GHLContactSearchAfter) ([]contacts.GetContectByIdSchema, *http.Response, error) {
	params := &contacts.SearchContactsAdvancedParams{
		Version: contacts.SearchContactsAdvancedParamsVersionN20210728,
	}
	body := contacts.SearchContactsAdvancedJSONRequestBody{
		"locationId":  locationId,
		"pageLimit":   500,
		"searchAfter": searchAfter,
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return nil, nil, err
	}
	resp, err := ghlC.contactsClient.SearchContactsAdvancedWithBodyWithResponse(ctx, params, "application/json", strings.NewReader(string(rawBody)), ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, err
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil && resp.JSON200.Contacts != nil {
		return *resp.JSON200.Contacts, resp.HTTPResponse, nil
	}
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to search contacts", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to search contacts", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get search contacts: unexpected status code: %d, response is nil", statusCode)
}

func (ghlC *ghlApiClientImpl) doGetCustomFields(ctx context.Context, locationId string) ([]locs.CustomFieldSchema, *http.Response, error) {
	model := locs.GetCustomFieldsParamsModelAll
	params := locs.GetCustomFieldsParams{
		Model:   &model,
		Version: locs.GetCustomFieldsParamsVersionN20210728,
	}
	resp, err := ghlC.locationsClient.GetCustomFieldsWithResponse(ctx, locationId, &params, ghlC.addLocationJwt(locationId))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get custom fields: %w", err)
	}
	statusCode := resp.HTTPResponse.StatusCode
	ghlC.logRateLimit(locationId, resp.HTTPResponse)
	if statusCode == 200 && resp.JSON200 != nil {
		if resp.JSON200.CustomFields == nil {
			return []locs.CustomFieldSchema{}, resp.HTTPResponse, nil
		}
		return *resp.JSON200.CustomFields, resp.HTTPResponse, nil
	}
	body := make(map[string]interface{})
	body["locationId"] = locationId
	body["model"] = model
	if statusCode == 401 {
		slog.Error(ghlC.msg401("failed to get custom fields", resp.JSON401, resp.HTTPResponse, body, resp.Body), "module", "impl/back/ghl")
		return nil, resp.HTTPResponse, ldspec.ErrGHLUnauthorized
	}
	if statusCode == 400 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg400("failed to get custom fields", resp.JSON400, resp.HTTPResponse, body, resp.Body))
	}
	if statusCode == 422 {
		return nil, resp.HTTPResponse, errors.New(ghlC.msg422("failed to get custom fields", resp.JSON422, resp.HTTPResponse, body, resp.Body))
	}
	return nil, resp.HTTPResponse, fmt.Errorf("failed to get custom fields: unexpected status code: %d, body %s", statusCode, string(resp.Body))
}

func (ghlC *ghlApiClientImpl) msg422(msg string, json422 *comm.UnprocessableDTO, resp *http.Response, req interface{}, body []byte) string {
	jsonMsg := ghlC.findUnprocesableMessage(json422)
	errMsg := ghlC.createErrMessage(resp, jsonMsg, req)
	return fmt.Sprintf("%s: %s body %s", msg, errMsg, string(body))
}

func (ghlC *ghlApiClientImpl) msg401(msg string, json401 *comm.UnauthorizedDTO, resp *http.Response, req interface{}, body []byte) string {
	jsonMsg := ghlC.findUnauthorizedMessage(json401)
	errMsg := ghlC.createErrMessage(resp, jsonMsg, req)
	return fmt.Sprintf("%s: %s body %s", msg, errMsg, string(body))
}

func (ghlC *ghlApiClientImpl) msg400(msg string, json400 *comm.BadRequestDTO, resp *http.Response, req interface{}, body []byte) string {
	jsonMsg := ghlC.findBadRequestMessage(json400)
	errMsg := ghlC.createErrMessage(resp, jsonMsg, req)
	return fmt.Sprintf("%s: %s body %s", msg, errMsg, string(body))
}

func (ghlC *ghlApiClientImpl) msg413(msg string, json413 *conv.UploadFilesErrorResponseDto, resp *http.Response, req interface{}, body []byte) string {
	jsonMsg := ghlC.findUploadFilesMessage(json413)
	errMsg := ghlC.createErrMessage(resp, jsonMsg, req)
	return fmt.Sprintf("%s: %s body %s", msg, errMsg, string(body))
}

func (ghlC *ghlApiClientImpl) msg415(msg string, json413 *conv.UploadFilesErrorResponseDto, resp *http.Response, req interface{}, body []byte) string {
	jsonMsg := ghlC.findUploadFilesMessage(json413)
	errMsg := ghlC.createErrMessage(resp, jsonMsg, req)
	return fmt.Sprintf("%s: %s body %s", msg, errMsg, string(body))
}

func (ghlC *ghlApiClientImpl) createFilter(params ldspec.GHLSearchOpportunitiesFilter) []opp.OpportunitySearchBodyDTOFilter {
	filter := []opp.OpportunitySearchBodyDTOFilter{}
	if params.PipelineId != nil {
		filter = append(filter, ghlC.dtoFilter("pipeline_id", "eq", *params.PipelineId))
	}
	if params.StageId != nil {
		filter = append(filter, ghlC.dtoFilter("pipeline_stage_id", "eq", *params.StageId))
	}
	if params.AssignedTo != nil {
		filter = append(filter, ghlC.dtoFilter("assigned_to", "eq", *params.AssignedTo))
	}
	if params.ContactId != nil {
		filter = append(filter, ghlC.dtoFilter("contact_id", "eq", *params.ContactId))
	}
	if params.OpportunityId != nil {
		filter = append(filter, ghlC.dtoFilter("id", "eq", *params.OpportunityId))
	}
	return filter
}

func (ghlC *ghlApiClientImpl) findBadRequestMessage(resp *comm.BadRequestDTO) string {
	msg := ""
	if resp != nil && resp.Message != nil {
		msg = *resp.Message
	}
	return msg
}

func (ghlC *ghlApiClientImpl) findUnprocesableMessage(resp *comm.UnprocessableDTO) string {
	msg := ""
	if resp != nil && resp.Message != nil {
		msg = strings.Join(*resp.Message, ", ")
	}
	return msg
}

func (ghlC *ghlApiClientImpl) findUnauthorizedMessage(resp *comm.UnauthorizedDTO) string {
	msg := ""
	if resp != nil && resp.Message != nil {
		msg = *resp.Message
	}
	return msg
}

func (ghlC *ghlApiClientImpl) createErrMessage(resp *http.Response, jsonMsg string, req interface{}) string {
	reqStr, _ := json.Marshal(req)
	return fmt.Sprintf("status: %d, code: %s, message: %s, req: %s", resp.StatusCode, resp.Status, jsonMsg, reqStr)
}

func (ghlC *ghlApiClientImpl) findUploadFilesMessage(resp *conv.UploadFilesErrorResponseDto) string {
	msg := ""
	if resp != nil {
		msg = resp.Message
	}
	return msg
}

func (ghlC *ghlApiClientImpl) createRefreshTokenReq(refreshToken string, uType oauth.GetAccessCodebodyDtoUserType) oauth.GetAccessTokenFormdataRequestBody {
	return oauth.GetAccessTokenFormdataRequestBody{
		ClientId:     ghlC.clientCred.ClientId,
		ClientSecret: ghlC.clientCred.ClientSecret,
		Code:         nil,
		GrantType:    oauth.RefreshToken,
		RedirectUri:  nil,
		RefreshToken: &refreshToken,
		UserType:     &uType,
	}
}

func (ghlC *ghlApiClientImpl) createSubmitOAuthReq(code string) oauth.GetAccessTokenFormdataRequestBody {
	return oauth.GetAccessTokenFormdataRequestBody{
		ClientId:     ghlC.clientCred.ClientId,
		ClientSecret: ghlC.clientCred.ClientSecret,
		Code:         &code,
		GrantType:    oauth.AuthorizationCode,
		RedirectUri:  nil,
		RefreshToken: nil,
		UserType:     nil,
	}
}

func (ghlC *ghlApiClientImpl) createInstallLocationsReq(companyId string) oauth.GetInstalledLocationParams {
	return oauth.GetInstalledLocationParams{
		Version:   oauth.GetInstalledLocationParamsVersionN20210728,
		CompanyId: companyId,
		AppId:     ghlC.appId,
	}
}

func (ghlC *ghlApiClientImpl) dtoFilter(field string, op opp.OpportunitySearchBodyDTOFilterOperator, value string) opp.OpportunitySearchBodyDTOFilter {
	return opp.OpportunitySearchBodyDTOFilter{
		Field: field, Operator: op, Value: value,
	}
}

func (ghlC *ghlApiClientImpl) logRateLimit(locationOrCompanyId string, response *http.Response) {
	limit := response.Header.Get("X-RateLimit-Limit")
	remaining := response.Header.Get("X-RateLimit-Remaining")
	reset := response.Header.Get("X-RateLimit-Reset")
	// the requests of every location run at the same time
	if ghlC.reqCount.Add(1)%100 == 0 {
		slog.Info(fmt.Sprintf("GHL rate limit for %s: %s/%s, reset: %s", locationOrCompanyId, remaining, limit, reset), "module", "impl/back/ghl")
	}
}

// ghlRateLimit is the requests per second the client sends to GHL for each
// location, for each company and for the calls of neither.
const ghlRateLimit = 10

// ghlRateBurst is the requests the client sends at once before ghlRateLimit
// applies.
const ghlRateBurst = 16

func (ghlC *ghlApiClientImpl) getCompanyLimiter(companyId string) *rate.Limiter {
	result, _ := ghlC.companyLimiters.LoadOrStore(companyId, rate.NewLimiter(ghlRateLimit, ghlRateBurst))
	return result.(*rate.Limiter)
}

func (ghlC *ghlApiClientImpl) getLocationLimiter(locationId string) *rate.Limiter {
	result, _ := ghlC.locationLimiters.LoadOrStore(locationId, rate.NewLimiter(ghlRateLimit, ghlRateBurst))
	return result.(*rate.Limiter)
}

// registerGHLRequest records the request time labeled with the HTTP status code,
// or "ERR" when no response was received (transport errors, timeouts, etc.)
func (ghlC *ghlApiClientImpl) registerGHLRequest(name string, response *http.Response, startTs time.Time) {
	statusCode := "ERR"
	if response != nil {
		statusCode = strconv.Itoa(response.StatusCode)
	}
	ghlRequestTimeMs.WithLabelValues(name, statusCode).Observe(float64(time.Since(startTs).Milliseconds()))
}

func (ghlC *ghlApiClientImpl) findLimiter(companyId string, locationId string) *rate.Limiter {
	var limiter *rate.Limiter
	if locationId != "" {
		limiter = ghlC.getLocationLimiter(locationId)
	} else if companyId != "" {
		limiter = ghlC.getCompanyLimiter(companyId)
	} else {
		limiter = ghlC.generalLimiter
	}
	return limiter
}
