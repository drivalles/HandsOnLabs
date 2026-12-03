package ldghl

import (
	"encoding/json"
	"fmt"
	"ld-backend/internal/impl/back/ghl/api"
	lddata "ld-backend/internal/impl/core/data"
	ldspec "ld-backend/internal/spec"
	"log/slog"
)

type ghlServiceImpl struct {
	ghlCrypt               *lddata.AesCrypt
	ghlClient              ldghlapi.GHLApiClient
	auth                   ldspec.GHLAuthService
	config                 ldspec.GHLConfig
	conversationProviderId string
}

func NewGHLServiceImpl(cfg ldspec.GHLConfig, authProv ldspec.GHLAuthProvider) (ldspec.GHLService, error) {
	ghlCrypt := lddata.NewAesCrypt(cfg.SharedSecret)
	auth := newGHLAuthServiceImpl(authProv)
	client, err := ldghlapi.NewGHLApiClient(cfg, auth)
	if err != nil {
		return nil, err
	}
	auth.setGHLClient(client)
	result := ghlServiceImpl{
		config:                 cfg,
		ghlCrypt:               ghlCrypt,
		ghlClient:              client,
		auth:                   auth,
		conversationProviderId: cfg.ConversationProviderId,
	}
	return &result, nil
}

func (ghl *ghlServiceImpl) AppInstalled(code string) (*ldspec.GHLInstallResponse, error) {
	return ghl.auth.AppInstalled(code)
}

func (ghl *ghlServiceImpl) DecryptGHLUserData(encryptedData string) (*ldspec.GHLUserData, error) {
	if len(encryptedData) < 20 {
		return nil, ldspec.ErrGHLInvalidEncryptedData
	}
	slog.Info(fmt.Sprintf("getting user data from encrypted data %s", encryptedData[:min(20, len(encryptedData))]), "module", "impl/back/ghl")
	jsonData, err := ghl.ghlCrypt.Decrypt(encryptedData)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to decrypt data: %v", err), "module", "impl/back/ghl")
		return nil, ldspec.ErrGHLInvalidEncryptedData
	}

	var userData ldspec.GHLUserData
	err = json.Unmarshal([]byte(jsonData), &userData)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to unmarshal decrypted data: %v", err), "module", "impl/back/ghl")
		return nil, ldspec.ErrGHLInvalidEncryptedData
	}
	return &userData, nil
}

func (ghl *ghlServiceImpl) EncryptGHLUserData(data *ldspec.GHLUserData) (string, error) {
	dataStr, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return ghl.ghlCrypt.Encrypt(string(dataStr))
}

func (ghl *ghlServiceImpl) GetLocation(locationId string) (ldspec.GHLLocationService, error) {
	companyId, err := ghl.auth.GetCompanyId(locationId)
	if err != nil {
		return nil, fmt.Errorf("failed to get company id for location %s: %v", locationId, err)
	}
	result := newGHLLocationServiceImpl(ghlLocationServiceCfg{
		companyId:              companyId,
		locationId:             locationId,
		conversationProviderId: ghl.conversationProviderId,
		ghlClient:              ghl.ghlClient,
		auth:                   ghl.auth,
	})
	return result, nil
}

func (ghl *ghlServiceImpl) GetLocations(companyId string) ([]*ldspec.GHLLocation, error) {
	return ghl.auth.GetLocations(companyId)
}

func (ghl *ghlServiceImpl) IsValidLocation(companyId string, locationId string) bool {
	locs, err := ghl.auth.GetLocations(companyId)
	if err != nil {
		slog.Error(fmt.Sprintf("failed to get valid locations for company %s: %v", companyId, err), "module", "impl/back/ghl")
		return false
	}
	for _, loc := range locs {
		if loc.LocationId == locationId {
			return true
		}
	}
	return false
}
