package ldghlapi_test

import (
	"encoding/json"
	"ld-backend/internal/impl/back/ghl/api"
	"ld-backend/internal/impl/back/ghl/api/contacts"
	conv "ld-backend/internal/impl/back/ghl/api/conversations"
	lddata "ld-backend/internal/impl/core/data"
	"ld-backend/internal/spec"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ===== sizes =====

func TestGenerateDataSizes(t *testing.T) {
	now := time.Now().UTC()
	for size, sizeSpec := range ldghlapi.DataSizes {
		t.Run(strconv.Itoa(int(size)), func(t *testing.T) {
			data := generated(size, now)
			require.Len(t, data.Companies, sizeSpec.Companies)
			assert.Len(t, data.AuthCodes, sizeSpec.Companies, "every company has an install code")
			assert.Len(t, data.Locations, sizeSpec.Companies*sizeSpec.LocationsPerCompany)
			for companyId, locationIds := range data.Companies {
				require.Len(t, locationIds, sizeSpec.LocationsPerCompany)
				for _, locationId := range locationIds {
					loc := data.Locations[locationId]
					require.NotNil(t, loc)
					assert.Equal(t, companyId, loc.CompanyId)
					assert.Equal(t, locationId, loc.Installed.UnderscoreId)
					assert.Len(t, loc.Contacts, sizeSpec.Contacts)
					assert.Len(t, loc.Calls, sizeSpec.Calls)
					assert.Len(t, loc.Users, sizeSpec.UsersPerCompany)
					assert.Len(t, loc.Pipelines, sizeSpec.Pipelines)
					assert.Len(t, loc.CustomFields, ldghlapi.CustomFieldTemplatesCount)
					assert.NotEmpty(t, loc.Opportunities)
				}
			}
		})
	}
}

func TestGenerateDataSmall(t *testing.T) {
	data := generated(ldspec.GHLDataSmall, time.Now().UTC())
	require.Len(t, data.Companies, 1)
	require.Len(t, data.Locations, 1)
	for _, loc := range data.Locations {
		assert.LessOrEqual(t, len(loc.Contacts), 50, "small data must stay small")
		assert.LessOrEqual(t, len(loc.Calls), 50)
		assert.Len(t, loc.Pipelines, 2)
	}
}

func TestGenerateDataLarge(t *testing.T) {
	data := generated(ldspec.GHLDataLarge, time.Now().UTC())
	require.GreaterOrEqual(t, len(data.Companies), 10)
	for companyId, locationIds := range data.Companies {
		calls, contactsCount := 0, 0
		for _, locationId := range locationIds {
			calls += len(data.Locations[locationId].Calls)
			contactsCount += len(data.Locations[locationId].Contacts)
		}
		assert.GreaterOrEqual(t, calls, 300, "company %s needs several hundred calls", companyId)
		assert.GreaterOrEqual(t, contactsCount, 1000, "company %s needs many records", companyId)
	}
}

func TestGenerateDataUnknownSizeIsSmall(t *testing.T) {
	data := generated(ldspec.GHLDataSize(99), time.Now().UTC())
	assert.Len(t, data.Companies, 1)
}

func TestGenerateDataListCompanies(t *testing.T) {
	for size, sizeSpec := range ldghlapi.DataSizes {
		t.Run(strconv.Itoa(int(size)), func(t *testing.T) {
			repo := newSimRepo(t)
			repo.GenerateData(size)
			companies := repo.ListCompanies()
			require.Len(t, companies, sizeSpec.Companies)
			for _, company := range companies {
				require.Len(t, company.AuthCodes, 1, "every generated company has one install code")
				auth, err := repo.GetAccessToken(codeGrant(company.AuthCodes[0]))
				require.NoError(t, err, "the code installs the app")
				assert.Equal(t, company.CompanyId, *auth.CompanyId)
				installed, err := repo.GetInstalledLocations(company.CompanyId)
				require.NoError(t, err)
				assert.Len(t, installed, sizeSpec.LocationsPerCompany)
			}
		})
	}
}

// ===== dates =====

func TestGenerateDataCallsReachNow(t *testing.T) {
	now := time.Date(2026, 10, 21, 15, 30, 0, 0, time.UTC)
	for size, sizeSpec := range ldghlapi.DataSizes {
		t.Run(strconv.Itoa(int(size)), func(t *testing.T) {
			data := generated(size, now)
			for _, loc := range data.Locations {
				require.True(t, sort.SliceIsSorted(loc.Calls, func(i, j int) bool { return loc.Calls[i].DateAdded < loc.Calls[j].DateAdded }),
					"the calls are stored by date")
				newest := mustParse(t, loc.Calls[len(loc.Calls)-1].DateAdded)
				oldest := mustParse(t, loc.Calls[0].DateAdded)
				assert.False(t, newest.After(now), "no call is in the future")
				assert.Less(t, now.Sub(newest), 3*time.Minute, "the calls go up to the moment of the generation")
				assert.Greater(t, now.Sub(oldest), sizeSpec.CallsHistory/2, "the calls stretch back over the history")
				assert.Less(t, now.Sub(oldest), sizeSpec.CallsHistory*2)
			}
		})
	}
}

func TestGenerateDataDatesFollowTheClock(t *testing.T) {
	repo := newSimRepo(t)
	repo.GenerateData(ldspec.GHLDataSmall)
	for _, loc := range allLocations(repo) {
		newest := mustParse(t, loc.Calls[len(loc.Calls)-1].DateAdded)
		assert.WithinDuration(t, time.Now(), newest, 3*time.Minute)
	}
}

func TestGenerateDataContactDates(t *testing.T) {
	now := time.Now().UTC()
	data := generated(ldspec.GHLDataMedium, now)
	newLeads := 0
	for _, loc := range data.Locations {
		for _, contact := range loc.Contacts {
			added := mustParse(t, *contact.DateAdded)
			updated := mustParse(t, *contact.DateUpdated)
			assert.False(t, added.After(now))
			assert.False(t, updated.Before(added), "a contact is updated after it was added")
			if now.Sub(added) < 24*time.Hour {
				newLeads++
			}
		}
		for _, o := range loc.Opportunities {
			assert.False(t, mustParse(t, *o.UpdatedAt).Before(mustParse(t, *o.CreatedAt)))
		}
		installed := *loc.Installed.InstalledAt
		assert.True(t, installed.Before(now.Add(-29*24*time.Hour)))
	}
	assert.Greater(t, newLeads, 0, "some contacts are new leads of the last day")
}

func TestGenerateDataIsRandom(t *testing.T) {
	first := newSimRepo(t)
	second := newSimRepo(t)
	first.GenerateData(ldspec.GHLDataSmall)
	second.GenerateData(ldspec.GHLDataSmall)
	firstCompanies, secondCompanies := first.ListCompanies(), second.ListCompanies()
	require.Len(t, firstCompanies, 1)
	require.Len(t, secondCompanies, 1)
	assert.NotEqual(t, firstCompanies[0].CompanyId, secondCompanies[0].CompanyId, "every generation creates new ids")
	assert.NotEqual(t, firstCompanies[0].AuthCodes, secondCompanies[0].AuthCodes)
}

// ===== consistency =====

func TestGenerateDataReferences(t *testing.T) {
	data := generated(ldspec.GHLDataMedium, time.Now().UTC())
	ids := map[string]bool{}
	unique := func(id string) {
		assert.False(t, ids[id], "id %s is repeated", id)
		ids[id] = true
	}
	for _, loc := range data.Locations {
		contactIds := map[string]contacts.GetContectByIdSchema{}
		for _, contact := range loc.Contacts {
			unique(*contact.Id)
			contactIds[*contact.Id] = contact
		}
		userIds := map[string]bool{}
		for _, user := range loc.Users {
			userIds[*user.Id] = true
		}
		stages := map[string]map[string]string{}
		for _, pipeline := range loc.Pipelines {
			unique(*pipeline.Id)
			stages[*pipeline.Id] = map[string]string{}
			for _, stage := range *pipeline.Stages {
				stages[*pipeline.Id][*stage.Id] = *stage.Name
			}
		}
		for _, o := range loc.Opportunities {
			unique(*o.Id)
			stageName, ok := stages[*o.PipelineId][*o.PipelineStageId]
			require.True(t, ok, "the stage belongs to the pipeline")
			assert.Equal(t, ldghlapi.StageStatus(stageName), *o.Status)
			contact, ok := contactIds[*o.ContactId]
			require.True(t, ok)
			assert.Equal(t, *contact.Id, *o.Contact.Id)
			assert.Equal(t, *contact.Name, *o.Name)
			if o.AssignedTo != nil {
				assert.True(t, userIds[*o.AssignedTo])
			}
		}
		for _, call := range loc.Calls {
			unique(call.Id)
			contact, ok := contactIds[call.ContactId]
			require.True(t, ok, "the call is with a contact of the location")
			if call.Direction == conv.GetMessageResponseDtoDirectionOutbound {
				assert.Equal(t, *contact.Phone, *call.To)
				require.NotNil(t, call.UserId, "outbound calls are made by a user")
			} else {
				assert.Equal(t, *contact.Phone, *call.From)
			}
			if call.UserId != nil {
				assert.True(t, userIds[*call.UserId])
			}
		}
	}
}

func TestGenerateDataCallDetails(t *testing.T) {
	data := generated(ldspec.GHLDataMedium, time.Now().UTC())
	statuses := map[conv.MessageMetaCallStatus]int{}
	directions := map[conv.GetMessageResponseDtoDirection]int{}
	for _, loc := range data.Locations {
		for _, call := range loc.Calls {
			require.NotNil(t, call.Meta)
			status := *call.Meta.CallStatus
			statuses[status]++
			directions[call.Direction]++
			duration, err := strconv.Atoi(*call.Meta.CallDuration)
			require.NoError(t, err)
			assert.Equal(t, int64(duration), *call.Meta.Call.Duration)
			switch status {
			case conv.MessageMetaCallStatusCompleted:
				assert.GreaterOrEqual(t, duration, 15)
				assert.LessOrEqual(t, duration, 915)
			case conv.MessageMetaCallStatusVoicemail:
				assert.Positive(t, duration)
			default:
				assert.Zero(t, duration, "unanswered calls have no duration")
				assert.Nil(t, call.Attachments, "unanswered calls have no recording")
			}
			assert.Contains(t, []conv.GetMessageResponseDtoMessageType{
				conv.GetMessageResponseDtoMessageTypeTYPECALL, conv.GetMessageResponseDtoMessageTypeTYPEIVRCALL,
			}, call.MessageType)
			assert.Nil(t, call.Status, "the call status is in the meta, as GHL sends it")
		}
	}
	assert.Greater(t, statuses[conv.MessageMetaCallStatusCompleted], statuses[conv.MessageMetaCallStatusBusy])
	assert.Greater(t, statuses[conv.MessageMetaCallStatusNoAnswer], 0)
	assert.Greater(t, directions[conv.GetMessageResponseDtoDirectionOutbound], directions[conv.GetMessageResponseDtoDirectionInbound],
		"a dialer makes mostly outbound calls")
}

func TestGenerateDataRealisticValues(t *testing.T) {
	data := generated(ldspec.GHLDataMedium, time.Now().UTC())
	phones := map[string]bool{}
	for _, loc := range data.Locations {
		assert.NotContains(t, loc.Installed.Name, "{", "the business name has no placeholders")
		assert.Regexp(t, `^\d+ .+, .+, [A-Z]{2} \d{5}$`, loc.Installed.Address)
		for _, contact := range loc.Contacts {
			assert.Contains(t, lddata.FirstNames, *contact.FirstName)
			assert.Contains(t, lddata.LastNames, *contact.LastName)
			assert.Equal(t, *contact.FirstName+" "+*contact.LastName, *contact.Name)
			assert.Contains(t, *contact.Email, "@")
			assert.Regexp(t, `^\d{5}$`, *contact.PostalCode)
			number, err := lddata.ValidatePhoneNumber(*contact.Phone)
			require.NoError(t, err, "the phones are valid US numbers")
			assert.Len(t, number, 11)
			assert.False(t, phones[*contact.Phone], "the phone %s is repeated", *contact.Phone)
			phones[*contact.Phone] = true
		}
		for _, user := range loc.Users {
			first, last := strings.ToLower(*user.FirstName), strings.ToLower(*user.LastName)
			assert.True(t, strings.HasPrefix(*user.Email, first+"."+last+"@"))
		}
		admins := 0
		for _, user := range loc.Users {
			if *user.Roles.Role == "admin" {
				admins++
			}
			assert.Equal(t, []string{loc.Installed.UnderscoreId}, *user.Roles.LocationIds)
		}
		assert.Equal(t, 1, admins, "every team has an admin")
		for _, pipeline := range loc.Pipelines {
			assert.NotEmpty(t, *pipeline.Name)
			assert.GreaterOrEqual(t, len(*pipeline.Stages), 5)
		}
	}
}

func TestGenerateDataCompanyUsersShared(t *testing.T) {
	data := generated(ldspec.GHLDataMedium, time.Now().UTC())
	for _, locationIds := range data.Companies {
		first := data.Locations[locationIds[0]].Users
		for _, locationId := range locationIds[1:] {
			other := data.Locations[locationId].Users
			require.Len(t, other, len(first))
			for i := range first {
				assert.Equal(t, *first[i].Id, *other[i].Id, "the agency team works in all its locations")
			}
		}
	}
}

func TestGenerateDataReplacesData(t *testing.T) {
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("manual")))
	repo.GenerateData(ldspec.GHLDataSmall)

	_, err := repo.GetContactById(sel.LocationId, "manual")
	assert.Error(t, err)
	installed, err := repo.GetInstalledLocations(sel.CompanyId)
	require.NoError(t, err)
	assert.Empty(t, installed)
}

// ===== save and load =====

func TestSaveAndLoadGeneratedData(t *testing.T) {
	file := filepath.Join(simulationTestDir(t), "nested", "simulation.json")
	original := newSimRepo(t)
	original.GenerateData(ldspec.GHLDataMedium)

	// tokens are saved too
	companies := original.ListCompanies()
	auth, err := original.GetAccessToken(codeGrant(companies[0].AuthCodes[0]))
	require.NoError(t, err)

	require.NoError(t, original.SaveGeneratedData(file))
	assert.FileExists(t, file)

	loaded := newSimRepo(t)
	require.NoError(t, loaded.LoadGeneratedData(file, true))

	assert.Equal(t, companies, loaded.ListCompanies(), "the companies and codes are saved")
	for _, company := range companies {
		assert.ElementsMatch(t, mapKeys(original.GetCompany(company.CompanyId).Locations), mapKeys(loaded.GetCompany(company.CompanyId).Locations),
			"the locations of company %s are saved", company.CompanyId)
	}
	assert.NoError(t, loaded.AgencyAuth(*auth.AccessToken), "the agency token works after loading")
	_, err = loaded.GetAccessToken(refreshGrant(*auth.RefreshToken))
	assert.NoError(t, err, "the refresh token works after loading")

	originalLocations, loadedLocations := allLocations(original), allLocations(loaded)
	require.Len(t, loadedLocations, len(originalLocations))
	for locationId, loc := range originalLocations {
		other, ok := loadedLocations[locationId]
		require.True(t, ok)
		assert.Equal(t, loc.CompanyId, other.CompanyId)
		assert.Equal(t, loc.Installed.Name, other.Installed.Name)
		assert.Equal(t, loc.Pipelines, other.Pipelines)
		assert.Equal(t, loc.Users, other.Users)
		assert.Equal(t, loc.CustomFields, other.CustomFields)
		require.Len(t, other.Contacts, len(loc.Contacts))
		require.Len(t, other.Opportunities, len(loc.Opportunities))
		require.Len(t, other.Calls, len(loc.Calls))
		for i := range loc.Calls {
			assert.Equal(t, loc.Calls[i].Id, other.Calls[i].Id)
			assert.Equal(t, loc.Calls[i].Meta, other.Calls[i].Meta)
			// loading right away moves the dates by at most a second
			assert.WithinDuration(t, mustParse(t, loc.Calls[i].DateAdded), mustParse(t, other.Calls[i].DateAdded), time.Second)
		}
		for i := range loc.Contacts {
			assert.Equal(t, *loc.Contacts[i].Phone, *other.Contacts[i].Phone)
			assert.Equal(t, *loc.Contacts[i].Email, *other.Contacts[i].Email)
		}
	}
}

func TestLoadGeneratedDataMovesDatesToNow(t *testing.T) {
	file := filepath.Join(simulationTestDir(t), "simulation.json")
	repo := newSimRepo(t)
	repo.GenerateData(ldspec.GHLDataSmall)
	require.NoError(t, repo.SaveGeneratedData(file))

	// the file was generated two days ago
	raw, err := os.ReadFile(file)
	require.NoError(t, err)
	var data ldghlapi.SimulationData
	require.NoError(t, json.Unmarshal(raw, &data))
	twoDays := 48 * time.Hour
	data.GeneratedAt = data.GeneratedAt.Add(-twoDays)
	for _, loc := range data.Locations {
		ldghlapi.ShiftDates(loc, -twoDays)
	}
	raw, err = json.Marshal(data)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file, raw, 0o644))

	loaded := newSimRepo(t)
	require.NoError(t, loaded.LoadGeneratedData(file, true))
	for _, loc := range allLocations(loaded) {
		newest := mustParse(t, loc.Calls[len(loc.Calls)-1].DateAdded)
		assert.WithinDuration(t, time.Now(), newest, 3*time.Minute, "the calls reach the moment of the load")
		assert.True(t, loc.Installed.InstalledAt.Before(time.Now()))
	}
	assert.WithinDuration(t, time.Now(), ldghlapi.GeneratedAt(loaded), time.Minute)

	t.Run("without moving the dates", func(t *testing.T) {
		kept := newSimRepo(t)
		require.NoError(t, kept.LoadGeneratedData(file, false))
		for _, loc := range allLocations(kept) {
			newest := mustParse(t, loc.Calls[len(loc.Calls)-1].DateAdded)
			assert.WithinDuration(t, time.Now().Add(-twoDays), newest, 3*time.Minute, "the dates of the file are kept")
		}
	})
}

func TestSaveAndLoadManualData(t *testing.T) {
	file := filepath.Join(simulationTestDir(t), "manual.json")
	repo, sel := newInstalledSimRepo(t)
	require.NoError(t, repo.AddContact(sel.LocationId, simContact("c1")))
	require.NoError(t, repo.AddCall(sel.LocationId, "m1", simCall("c1", time.Now().UTC())))
	require.NoError(t, repo.SaveGeneratedData(file))

	loaded := newSimRepo(t)
	require.NoError(t, loaded.LoadGeneratedData(file, true))
	contact, err := loaded.GetContactById(sel.LocationId, "c1")
	require.NoError(t, err)
	assert.Equal(t, "Name c1", *contact.FirstName)
	_, err = loaded.GetCall(sel.LocationId, "m1")
	assert.NoError(t, err)
	_, err = loaded.GetAccessToken(codeGrant(sel.AuthCode))
	assert.NoError(t, err, "the install code is saved")
}

func TestLoadedCustomFieldsKeepTheirValues(t *testing.T) {
	file := filepath.Join(simulationTestDir(t), "fields.json")
	repo := newSimRepo(t)
	repo.GenerateData(ldspec.GHLDataSmall)
	require.NoError(t, repo.SaveGeneratedData(file))
	loaded := newSimRepo(t)
	require.NoError(t, loaded.LoadGeneratedData(file, true))

	var locationId string
	var contact contacts.GetContectByIdSchema
	var disposition string
	for id, loc := range allLocations(loaded) {
		locationId = id
		for _, field := range loc.CustomFields {
			if *field.Name == "Call Disposition" {
				disposition = *field.Id
			}
		}
		for _, c := range loc.Contacts {
			if fields, ok := c.CustomFields.([]interface{}); ok && len(fields) > 0 {
				contact = c
				break
			}
		}
	}
	require.NotNil(t, contact.Id, "a generated contact has custom field values")
	before := len(contact.CustomFields.([]interface{}))

	updated, err := loaded.UpdateContact(locationId, *contact.Id, customFieldUpdate(t, disposition, "Interested"))
	require.NoError(t, err)
	assert.Len(t, updated.CustomFields, before+1, "the loaded values are kept when a field is set")
}

func TestLoadGeneratedDataErrors(t *testing.T) {
	dir := simulationTestDir(t)
	repo, sel := newInstalledSimRepo(t)

	t.Run("missing file", func(t *testing.T) {
		assert.ErrorContains(t, repo.LoadGeneratedData(filepath.Join(dir, "missing.json"), true), "failed to read")
	})

	t.Run("invalid JSON", func(t *testing.T) {
		file := filepath.Join(dir, "invalid.json")
		require.NoError(t, os.WriteFile(file, []byte("{not json"), 0o644))
		assert.ErrorContains(t, repo.LoadGeneratedData(file, true), "failed to parse")
	})

	t.Run("other version", func(t *testing.T) {
		file := filepath.Join(dir, "version.json")
		require.NoError(t, os.WriteFile(file, []byte(`{"version": 99, "locations": {}}`), 0o644))
		assert.ErrorContains(t, repo.LoadGeneratedData(file, true), "unsupported simulation data version 99")
	})

	t.Run("no locations", func(t *testing.T) {
		file := filepath.Join(dir, "empty.json")
		require.NoError(t, os.WriteFile(file, []byte(`{"version": 1}`), 0o644))
		assert.ErrorContains(t, repo.LoadGeneratedData(file, true), "has no locations")
	})

	// a failed load keeps the data
	installed, err := repo.GetInstalledLocations(sel.CompanyId)
	require.NoError(t, err)
	assert.Len(t, installed, 1)
}

func TestSaveGeneratedDataErrors(t *testing.T) {
	repo := newSimRepo(t)
	repo.GenerateData(ldspec.GHLDataSmall)
	dir := simulationTestDir(t)
	blocker := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o644))

	err := repo.SaveGeneratedData(filepath.Join(blocker, "simulation.json"))
	assert.Error(t, err, "a file is in the way of the folder")

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary file is left")
}

func TestSaveGeneratedDataLarge(t *testing.T) {
	if testing.Short() {
		t.Skip("large data")
	}
	file := filepath.Join(simulationTestDir(t), "large.json")
	repo := newSimRepo(t)
	repo.GenerateData(ldspec.GHLDataLarge)
	require.NoError(t, repo.SaveGeneratedData(file))
	loaded := newSimRepo(t)
	require.NoError(t, loaded.LoadGeneratedData(file, true))
	assert.Len(t, loaded.ListCompanies(), 10)

	calls := 0
	for _, loc := range allLocations(loaded) {
		calls += len(loc.Calls)
	}
	assert.Equal(t, 10*3*ldghlapi.DataSizes[ldspec.GHLDataLarge].Calls, calls)
}

func mapKeys[V any](values map[string]V) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	return result
}
