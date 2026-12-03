package ldspec

// NumberOrder is the order of a phone number bought.
type NumberOrder struct {
	Id          string
	PhoneNumber string
	// Status is pending until Telnyx fulfills the order, then success or
	// failure
	Status string
}

type TelnyxService interface {
	ListAvailableNumbers(areaCode string, limit int) ([]string, error)
	BuyNumber(phoneNumber string) (*NumberOrder, error)
}

type TelnyxSimulator interface {
	LDServer
}
