package ldabstract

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

// baseUrl is the Abstract Phone Intelligence API, see
// https://docs.abstractapi.com/phone-intelligence
const baseUrl = "https://phoneintelligence.abstractapi.com/v1/"

type abstractService struct {
	apiKey  string
	baseUrl string
	client  *http.Client
}

// NewAbstractService checks the numbers with Abstract Phone Intelligence,
// authenticated with the API key.
func NewAbstractService(apiKey string) ldspec.DidFlagService {
	return &abstractService{apiKey: apiKey, baseUrl: baseUrl, client: &http.Client{Timeout: 10 * time.Second}}
}

// phoneIntelligence is the part of the response the check uses.
type phoneIntelligence struct {
	PhoneNumber     string `json:"phone_number"`
	PhoneValidation struct {
		IsValid    bool   `json:"is_valid"`
		LineStatus string `json:"line_status"`
		IsVoip     bool   `json:"is_voip"`
	} `json:"phone_validation"`
	PhoneRisk struct {
		// RiskLevel is low, medium or high.
		RiskLevel       string `json:"risk_level"`
		IsDisposable    bool   `json:"is_disposable"`
		IsAbuseDetected bool   `json:"is_abuse_detected"`
	} `json:"phone_risk"`
}

// CheckNumber tells if the number is valid and not flagged: Abstract finds
// it valid, with no abuse detected and a risk level below high.
func (s *abstractService) CheckNumber(number string) (bool, error) {
	validated, err := lddata.ValidatePhoneNumber(number)
	if err != nil {
		return false, err
	}
	e164 := "+" + validated

	query := url.Values{}
	query.Set("api_key", s.apiKey)
	query.Set("phone", e164)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.baseUrl+"?"+query.Encode(), nil)
	if err != nil {
		return false, fmt.Errorf("failed to create the request for %s: %w", e164, err)
	}
	res, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("failed to check phone number %s: %w", e164, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return false, fmt.Errorf("failed to read the check of phone number %s: %w", e164, err)
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("failed to check phone number %s: status %d: %.200s", e164, res.StatusCode, body)
	}

	var result phoneIntelligence
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("failed to decode the check of phone number %s: %w", e164, err)
	}
	return result.PhoneValidation.IsValid && !result.PhoneRisk.IsAbuseDetected && result.PhoneRisk.RiskLevel != "high", nil
}
