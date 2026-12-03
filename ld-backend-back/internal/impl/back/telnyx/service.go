package ldtelnyx

import (
	"context"
	"errors"
	"fmt"
	"ld-backend/internal/impl/core/data"
	"ld-backend/internal/spec"
	"time"

	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
)

type telnyxService struct {
	client telnyx.Client
}

// newTelnyxDemo creates the demo with a placeholder API key, the real
// authentication is not used yet; the options are added after it, e.g. the
// base URL of a test server.
func NewTelnyxService(cfg ldspec.TelnyxConfig) ldspec.TelnyxService {
	var opts []option.RequestOption
	opts = append([]option.RequestOption{option.WithAPIKey(cfg.ApiKey)}, opts...)
	return &telnyxService{client: telnyx.NewClient(opts...)}
}

// ListAvailableNumbers returns up to limit local US phone numbers available to
// buy in the area code, e.g. "305".
func (td *telnyxService) ListAvailableNumbers(areaCode string, limit int) ([]string, error) {
	if areaCode == "" {
		return nil, errors.New("area code is empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	response, err := td.client.AvailablePhoneNumbers.List(ctx, telnyx.AvailablePhoneNumberListParams{
		Filter: telnyx.AvailablePhoneNumberListParamsFilter{
			CountryCode:             telnyx.String("US"),
			NationalDestinationCode: telnyx.String(areaCode),
			PhoneNumberType:         "local",
			Features:                []string{"voice"},
			Limit:                   telnyx.Int(int64(limit)),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list available numbers in area code %s: %w", areaCode, err)
	}

	result := make([]string, 0, len(response.Data))
	for _, number := range response.Data {
		result = append(result, number.PhoneNumber)
	}
	return result, nil
}

// BuyNumber orders the phone number, one returned by ListAvailableNumbers;
// the order is fulfilled asynchronously, so it is usually still pending.
func (td *telnyxService) BuyNumber(phoneNumber string) (*ldspec.NumberOrder, error) {
	number, err := lddata.ValidatePhoneNumber(phoneNumber)
	if err != nil {
		return nil, err
	}
	e164 := "+" + number

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// a retry after a request that reached Telnyx would buy the number twice:
	// the API has no idempotency key
	response, err := td.client.NumberOrders.New(ctx, telnyx.NumberOrderNewParams{
		PhoneNumbers: []telnyx.NumberOrderNewParamsPhoneNumber{{PhoneNumber: e164}},
	}, option.WithMaxRetries(0))
	if err != nil {
		return nil, fmt.Errorf("failed to buy phone number %s: %w", e164, err)
	}

	order := response.Data
	if order.ID == "" {
		return nil, fmt.Errorf("no order was returned for phone number %s", e164)
	}
	return &ldspec.NumberOrder{Id: order.ID, PhoneNumber: e164, Status: string(order.Status)}, nil
}
