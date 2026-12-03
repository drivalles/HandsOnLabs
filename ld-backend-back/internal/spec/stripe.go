package ldspec

import "github.com/stripe/stripe-go/v87"

type StripeService interface {
	FindLastPayments(count int64) ([]*stripe.PaymentIntent, error)
}

type StripeSimulator interface {
	LDServer
}
