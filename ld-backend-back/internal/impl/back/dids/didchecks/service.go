package lddidchecks

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	lddata "ld-backend/internal/impl/core/data"
	ldspec "ld-backend/internal/spec"
	"net/http"
	"net/url"
	"time"
)

// baseUrl is the DIDChecks API, see https://didchecks.com/en/api-doc
const baseUrl = "https://didchecks.com/api"

type didChecksService struct {
	apiKey  string
	baseUrl string
	client  *http.Client
}

// NewDidChecksService checks the numbers with DIDChecks, authenticated with
// the API key, as spk_live_xxx.
func NewDidChecksService(apiKey string) ldspec.DidFlagService {
	return &didChecksService{apiKey: apiKey, baseUrl: baseUrl, client: &http.Client{Timeout: 10 * time.Second}}
}

// checkResponse is the part of the response the check uses.
type checkResponse struct {
	Success bool `json:"success"`
	Data    struct {
		PhoneNumber string `json:"phoneNumber"`
		DidChecks   struct {
			IsSpam    bool   `json:"isSpam"`
			SpamScore int    `json:"spamScore"`
			SpamType  string `json:"spamType"`
		} `json:"didchecks"`
		Hiya struct {
			// ReputationLevel is negative for a flagged number.
			ReputationLevel string `json:"reputationLevel"`
		} `json:"hiya"`
	} `json:"data"`
}

// CheckNumber tells if the number is not flagged: DIDChecks does not find it
// spam and its Hiya reputation is not negative.
func (s *didChecksService) CheckNumber(number string) (bool, error) {
	validated, err := lddata.ValidatePhoneNumber(number)
	if err != nil {
		return false, err
	}
	e164 := "+" + validated

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseUrl+"/check/"+url.PathEscape(e164), nil)
	if err != nil {
		return false, fmt.Errorf("failed to create the request for %s: %w", e164, err)
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Accept", "application/json")
	res, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check phone number %s: %w", e164, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return false, fmt.Errorf("failed to read the check of phone number %s: %w", e164, err)
	}
	// 402 is sent when the account has no credits left, 429 above 10
	// requests a second
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("failed to check phone number %s: status %d: %.200s", e164, res.StatusCode, body)
	}

	var result checkResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("failed to decode the check of phone number %s: %w", e164, err)
	}
	if !result.Success {
		return false, fmt.Errorf("failed to check phone number %s: %.200s", e164, body)
	}
	return !result.Data.DidChecks.IsSpam && result.Data.Hiya.ReputationLevel != "negative", nil
}
