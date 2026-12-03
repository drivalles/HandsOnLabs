package ldstripe

import (
	"context"
	"fmt"
	ldspec "ld-backend/internal/spec"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v87"
)

type stripeService struct {
	client *stripe.Client
}

func NewStripeService(config ldspec.StripeConfig) ldspec.StripeService {
	return newStripeService(config.ApiKey)
}

// newStripeService creates the service with the API key; the options are
// passed to the client, e.g. the backends of a test server.
func newStripeService(key string, opts ...stripe.ClientOption) *stripeService {
	return &stripeService{client: stripe.NewClient(key, opts...)}
}

// FindLastPayments prints the last count payments, the newest first, and
// returns them.
func (sd *stripeService) FindLastPayments(count int64) ([]*stripe.PaymentIntent, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	params := &stripe.PaymentIntentListParams{}
	// one page with all of them
	params.Limit = stripe.Int64(count)

	result := make([]*stripe.PaymentIntent, 0, count)
	for payment, err := range sd.client.V1PaymentIntents.List(ctx, params).All(ctx) {
		if err != nil {
			return nil, fmt.Errorf("failed to list payments: %w", err)
		}
		result = append(result, payment)
		if int64(len(result)) == count {
			break
		}
	}

	fmt.Printf("last %d payments:\n", len(result))
	for _, payment := range result {
		fmt.Println(formatPayment(payment))
	}
	return result, nil
}

// formatPayment is one line with the date, amount, status, id, customer and
// description of the payment.
func formatPayment(payment *stripe.PaymentIntent) string {
	created := time.Unix(payment.Created, 0).Format("2006-01-02 15:04:05")
	amount := fmt.Sprintf("%d.%02d %s", payment.Amount/100, payment.Amount%100, strings.ToUpper(string(payment.Currency)))
	customer := "-"
	if payment.Customer != nil && payment.Customer.ID != "" {
		customer = payment.Customer.ID
	}
	if payment.ReceiptEmail != "" {
		customer += " " + payment.ReceiptEmail
	}
	return fmt.Sprintf("%s  %12s  %-24s %s  %s  %s", created, amount, payment.Status, payment.ID, customer, payment.Description)
}
