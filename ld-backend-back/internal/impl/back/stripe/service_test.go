package ldstripe_test

import (
	ldstripe "ld-backend/internal/impl/back/stripe"
	ldspec "ld-backend/internal/spec"
	"log/slog"
	"testing"
)

func TestFindLastPaymentsForReal(t *testing.T) {
	cfg := ldspec.StripeConfig{
		ApiKey:  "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",
		BaseURL: "",
	}
	service := ldstripe.NewStripeService(cfg)
	_, err := service.FindLastPayments(2)
	if err != nil {
		slog.Error(err.Error())
	}
}
