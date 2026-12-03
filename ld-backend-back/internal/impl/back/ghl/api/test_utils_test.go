package ldghlapi_test

import (
	"errors"
	"fmt"
	"ld-backend/internal/impl/back/ghl/api"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	"ld-backend/internal/impl/back/ghl/api/oauth"
	ldcfg "ld-backend/internal/impl/core/cfg"
	lddata "ld-backend/internal/impl/core/data"
	"ld-backend/internal/impl/core/utils"
	"ld-backend/internal/spec"
	"math/rand/v2"
	"net"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// the ids of the company and location the client tests install
const (
	simCompany  = "company1"
	simLocation = "location1"
	simCode     = "install-code"
)

var configServ = ldcfg.NewConfigService()

// simCredentials are the OAuth credentials of the app in the tests; the
// simulation checks them on every token request.
var simCredentials = ldspec.GHLClientCredentials{ClientId: "sim-client-id", ClientSecret: "sim-client-secret"}

// clientSimRepo is the simulation the test server serves; every client test
// clears and fills it.
var clientSimRepo ldghlapi.GHLApiServerSimulationRepo

// simTestConfig is the simulator configuration of the tests, with the test
// credentials and without the delay, as the timing tests of the rate limits
// need.
func simTestConfig() ldspec.GHLTestConfig {
	cfg := configServ.GHLTestConfig(ldspec.TestNetworkInternal)
	cfg.ClientCredentials = simCredentials
	cfg.SimulatorDelay = 0
	return cfg
}

// TestMain serves the simulation with the GHL api server on the test
// configuration for all the tests of the package.
func TestMain(m *testing.M) {
	cfg := simTestConfig()
	clientSimRepo = ldghlapi.NewGHLApiServerSimulationRepo(cfg)
	srv := ldghlapi.NewGHLApiServer(cfg, clientSimRepo, nil)
	go func() { _ = srv.Start() }()
	err := waitForListener(cfg.SimulatorAddr())
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	code := m.Run()
	_ = srv.Close()
	os.Exit(code)
}

// startSimServer serves the repo with the configuration until the end of the
// test.
func startSimServer(t *testing.T, cfg ldspec.GHLTestConfig, repo ldghlapi.GHLApiServerSimulationRepo) {
	t.Helper()
	srv := ldghlapi.NewGHLApiServer(cfg, repo, nil)
	go func() { _ = srv.Start() }()
	t.Cleanup(func() { _ = srv.Close() })
	require.NoError(t, waitForListener(cfg.SimulatorAddr()))
}

func waitForListener(address string) error {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", address, 50*time.Millisecond)
		if err == nil {
			return conn.Close()
		}
		time.Sleep(20 * time.Millisecond)
	}
	return fmt.Errorf("GHL api test server not listening on %s", address)
}

// ===== client =====

// simResolver gives the client the tokens it got from the simulation.
type simResolver struct {
	mu          sync.Mutex
	agencyJwt   string
	locationJwt string
}

func (r *simResolver) AgencyJwt(string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.agencyJwt
}

func (r *simResolver) LocationJwt(string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.locationJwt
}

func (r *simResolver) setTokens(agencyJwt string, locationJwt string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.agencyJwt = agencyJwt
	r.locationJwt = locationJwt
}

// newSimClient is a client of the server of the configuration, with the
// tokens of the resolver.
func newSimClient(t *testing.T, cfg ldspec.GHLTestConfig, resolver ldghlapi.JwtResolver) ldghlapi.GHLApiClient {
	t.Helper()
	client, err := ldghlapi.NewGHLApiClient(cfg.ToGHLConfig(), resolver)
	require.NoError(t, err)
	return client
}

// simClientTest is a client of the test server, with an installed company
// and location in a cleared simulation.
type simClientTest struct {
	repo     ldghlapi.GHLApiServerSimulationRepo
	resolver *simResolver
	client   ldghlapi.GHLApiClient
}

// newSimClientTest clears the simulation, installs simCompany with simCode
// and simLocation, and creates a new client without tokens; the options
// change the client configuration.
func newSimClientTest(t *testing.T, options ...func(cfg *ldspec.GHLTestConfig)) *simClientTest {
	t.Helper()
	clientSimRepo.ClearAll()
	t.Cleanup(clientSimRepo.ClearAll)
	require.NoError(t, clientSimRepo.AddAgencyCode(simCompany, simCode))
	require.NoError(t, clientSimRepo.AddInstalledLocation(simCompany, oauth.InstalledLocationSchema{
		UnderscoreId: simLocation, Name: "Location 1", IsInstalled: ldutils.Ptr(true),
	}))

	cfg := simTestConfig()
	for _, option := range options {
		option(&cfg)
	}
	resolver := &simResolver{}
	return &simClientTest{repo: clientSimRepo, resolver: resolver, client: newSimClient(t, cfg, resolver)}
}

// newAuthorizedSimClientTest is a simClientTest whose client has the agency
// and location tokens of the installation.
func newAuthorizedSimClientTest(t *testing.T, options ...func(cfg *ldspec.GHLTestConfig)) *simClientTest {
	t.Helper()
	st := newSimClientTest(t, options...)
	st.authorize(t)
	return st
}

// authorize installs the app with the OAuth code and gets the location
// token, as the app does.
func (st *simClientTest) authorize(t *testing.T) *oauth.GetAccessCodeSuccessfulResponseDto {
	t.Helper()
	auth, err := st.client.SubmitOAuth(simCode)
	require.NoError(t, err)
	st.resolver.setTokens(*auth.AccessToken, "")

	token, err := st.client.GetLocationToken(oauth.GetLocationAccessTokenFormdataRequestBody{CompanyId: simCompany, LocationId: simLocation})
	require.NoError(t, err)
	st.resolver.setTokens(*auth.AccessToken, *token.AccessToken)
	return auth
}

// ===== simulation =====

// simInstall is a company installed in a simulation, with its install code
// and a location.
type simInstall struct {
	CompanyId  string
	LocationId string
	AuthCode   string
}

func newSimRepo(t *testing.T) ldghlapi.GHLApiServerSimulationRepo {
	t.Helper()
	return ldghlapi.NewGHLApiServerSimulationRepo(simTestConfig())
}

// newInstalledSimRepo is a repo with a company, its install code and an
// installed location, with random ids.
func newInstalledSimRepo(t *testing.T) (ldghlapi.GHLApiServerSimulationRepo, simInstall) {
	t.Helper()
	repo := newSimRepo(t)
	return repo, installSim(t, repo)
}

// installSim adds a company with its install code and an installed
// location, with random ids.
func installSim(t *testing.T, repo ldghlapi.GHLApiServerSimulationRepo) simInstall {
	t.Helper()
	fake := lddata.NewRandomFakeData()
	install := simInstall{CompanyId: fake.Id(20), LocationId: fake.Id(20), AuthCode: fake.Hex(32)}
	require.NoError(t, repo.AddAgencyCode(install.CompanyId, install.AuthCode))
	require.NoError(t, repo.AddInstalledLocation(install.CompanyId, oauth.InstalledLocationSchema{
		UnderscoreId: install.LocationId, Name: fake.BusinessName(fake.City()), IsInstalled: ldutils.Ptr(true),
	}))
	return install
}

// generatedLocation returns the first company of the simulation, by id, with
// its first install code and its first location, by id, and the data of the
// location; the simulation must have a company with a location.
func generatedLocation(t *testing.T, repo ldghlapi.GHLApiServerSimulationRepo) (simInstall, ldghlapi.GHLSimulatedLocation) {
	t.Helper()
	companies := repo.ListCompanies()
	require.NotEmpty(t, companies, "the simulation has no companies")
	company := repo.GetCompany(companies[0].CompanyId)
	require.NotEmpty(t, company.AuthCodes, "the company has no install codes")
	require.NotEmpty(t, company.Locations, "the company has no locations")
	locationIds := make([]string, 0, len(company.Locations))
	for locationId := range company.Locations {
		locationIds = append(locationIds, locationId)
	}
	sort.Strings(locationIds)
	install := simInstall{CompanyId: company.CompanyId, LocationId: locationIds[0], AuthCode: company.AuthCodes[0]}
	return install, company.Locations[install.LocationId]
}

// allLocations returns the data of every installed location of the
// simulation, by location id.
func allLocations(repo ldghlapi.GHLApiServerSimulationRepo) map[string]ldghlapi.GHLSimulatedLocation {
	result := map[string]ldghlapi.GHLSimulatedLocation{}
	for _, company := range repo.ListCompanies() {
		for locationId, loc := range repo.GetCompany(company.CompanyId).Locations {
			result[locationId] = loc
		}
	}
	return result
}

// generated creates the data of the size with a fixed seed and time, so the
// checks are repeatable.
func generated(size ldspec.GHLDataSize, now time.Time) ldghlapi.SimulationData {
	return ldghlapi.GenerateSimulationData(size, now, rand.New(rand.NewPCG(7, 11)))
}

// simulationTestDir clears the folder of the test in testdata/simulation;
// the data files stay there after the test, to look at them.
func simulationTestDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("testdata", "simulation", t.Name())
	require.NoError(t, ldutils.ResetDirectory(dir))
	return dir
}

// ===== records =====

func codeGrant(code string) oauth.GetAccessCodebodyDto {
	return oauth.GetAccessCodebodyDto{
		ClientId: simCredentials.ClientId, ClientSecret: simCredentials.ClientSecret,
		GrantType: oauth.AuthorizationCode, Code: &code,
	}
}

func refreshGrant(token string) oauth.GetAccessCodebodyDto {
	return oauth.GetAccessCodebodyDto{
		ClientId: simCredentials.ClientId, ClientSecret: simCredentials.ClientSecret,
		GrantType: oauth.RefreshToken, RefreshToken: &token,
	}
}

func simContact(id string) contacts.GetContectByIdSchema {
	return contacts.GetContectByIdSchema{Id: &id, FirstName: ldutils.Ptr("Name " + id), Phone: ldutils.Ptr("+1555" + id)}
}

func simCall(contactId string, added time.Time) conv.GetMessageResponseDto {
	return conv.GetMessageResponseDto{ContactId: contactId, DateAdded: added.Format(time.RFC3339)}
}

// customFieldUpdate is the body that sets the custom field of a contact.
func customFieldUpdate(t *testing.T, fieldId string, value string) contacts.UpdateContactJSONRequestBody {
	t.Helper()
	var item contacts.UpdateContactDto_CustomFields_Item
	require.NoError(t, item.UnmarshalJSON([]byte(fmt.Sprintf(`{"id": %q, "value": %q}`, fieldId, value))))
	return contacts.UpdateContactJSONRequestBody{CustomFields: &[]contacts.UpdateContactDto_CustomFields_Item{item}}
}

// ===== checks =====

// assertStatus checks the error is a GHL answer with the status.
func assertStatus(t *testing.T, err error, status int) {
	t.Helper()
	var httpErr *echo.HTTPError
	require.True(t, errors.As(err, &httpErr), "expected a GHL answer, got %v", err)
	assert.Equal(t, status, httpErr.Code)
}

func mustParse(t *testing.T, value string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, value)
	require.NoError(t, err)
	return tm
}
