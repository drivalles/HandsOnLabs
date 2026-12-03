package ldcallconfident

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	lddata "ld-backend/internal/impl/core/data"
	ldspec "ld-backend/internal/spec"
	"net/http"
	"time"
)

// baseUrl is the CallConfident API, see https://callconfident.com/api/
const baseUrl = "https://api.callconfident.com"

const (
	// pingTypes are the spam services checked: 5 FTC complaint, 6 YouMail,
	// 7 Nomorobo, 8 RoboKiller, 11 FCC complaint and 12 TrueSpam.
	pingTypes = "5|6|7|8|11|12"
	// sourceTypeId identifies the call as an external API call.
	sourceTypeId = "2"
	// apiSuccess is the ApiStatusCode of a successful call.
	apiSuccess = 1000
)

type callConfidentService struct {
	apiKey  string
	baseUrl string
	client  *http.Client
}

// NewCallConfidentService checks the numbers with the CallConfident spam
// services, authenticated with the API key of the account profile.
func NewCallConfidentService(apiKey string) ldspec.DidFlagService {
	return &callConfidentService{apiKey: apiKey, baseUrl: baseUrl, client: &http.Client{Timeout: 30 * time.Second}}
}

type spamCycleRequest struct {
	ApiKey       string `json:"apiKey"`
	Phone        string `json:"phone"`
	PingTypes    string `json:"pingTypes"`
	SourceTypeId string `json:"sourceTypeId"`
}

// spamCycleResponse is the part of the response the check uses.
type spamCycleResponse struct {
	ApiStatusCode    int    `json:"ApiStatusCode"`
	ApiStatusMessage string `json:"ApiStatusMessage"`
	Phone            string `json:"Phone"`
	IsSpamDetected   bool   `json:"IsSpamDetected"`
}

// CheckNumber tells if the number is not flagged by any of the spam services
// of CallConfident.
func (s *callConfidentService) CheckNumber(number string) (bool, error) {
	validated, err := lddata.ValidatePhoneNumber(number)
	if err != nil {
		return false, err
	}
	// the API takes the 10 digits of the US number, without the 1
	phone := validated[1:]

	payload, err := json.Marshal(spamCycleRequest{ApiKey: s.apiKey, Phone: phone, PingTypes: pingTypes, SourceTypeId: sourceTypeId})
	if err != nil {
		return false, fmt.Errorf("failed to encode the request for %s: %w", phone, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseUrl+"/SpamCycle", bytes.NewReader(payload))
	if err != nil {
		return false, fmt.Errorf("failed to create the request for %s: %w", phone, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check phone number %s: %w", phone, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return false, fmt.Errorf("failed to read the check of phone number %s: %w", phone, err)
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("failed to check phone number %s: status %d: %.200s", phone, res.StatusCode, body)
	}

	var result spamCycleResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("failed to decode the check of phone number %s: %w", phone, err)
	}
	if result.ApiStatusCode != apiSuccess {
		return false, fmt.Errorf("failed to check phone number %s: %d %s", phone, result.ApiStatusCode, result.ApiStatusMessage)
	}
	return !result.IsSpamDetected, nil
}
