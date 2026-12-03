package ldspec

type DidFlagService interface {
	// CheckNumber checks the validity of a phone number.
	CheckNumber(number string) (bool, error)
}
