package ldcore

import (
	"errors"
	"fmt"
	"ld-backend/internal/spec"
	"strings"
)

// The validations below reject the records that are obviously wrong before
// they reach the core database: the missing identity of a record, what it
// cannot be used without, and the empty strings saved in a unique column,
// which would collide with each other. They check only what every caller
// must set; the tokens of a location installed through its company, the
// password of an admin or the status of a node may be missing.

// required is the error of the required field that is empty.
func required(field string) error {
	return fmt.Errorf("%s is required", field)
}

// isBlank tells if the text has nothing but spaces.
func isBlank(text string) bool {
	return strings.TrimSpace(text) == ""
}

// isBlankPtr tells if the text is nil or has nothing but spaces.
func isBlankPtr(text *string) bool {
	return text == nil || isBlank(*text)
}

// isEmptyPtr tells if the text is set but empty; a unique column must hold
// nil instead, as an empty string collides with the other empty ones.
func isEmptyPtr(text *string) bool {
	return text != nil && isBlank(*text)
}

// validateTenant requires what connecting to the tenant database needs.
func validateTenant(tenant *ldspec.DbTenant) error {
	if tenant == nil {
		return errors.New("tenant is nil")
	}
	if isBlank(tenant.BusinessId) {
		return required("tenant business id")
	}
	if isBlank(tenant.DbName) {
		return required("tenant database name")
	}
	if isBlank(tenant.Url) {
		return required("tenant database url")
	}
	if isBlank(tenant.Driver) {
		return required("tenant database driver")
	}
	return nil
}

func validateCompany(company *ldspec.DbGHLCompany) error {
	if company == nil {
		return errors.New("company is nil")
	}
	if isBlank(company.CompanyId) {
		return required("company id")
	}
	if isEmptyPtr(company.InstallAuthCode) {
		return errors.New("company install auth code is empty")
	}
	return nil
}

func validateLocation(location *ldspec.DbGHLLocation) error {
	if location == nil {
		return errors.New("location is nil")
	}
	if isBlank(location.LocationId) {
		return required("location id")
	}
	if isBlank(location.CompanyId) {
		return required("location company id")
	}
	switch location.InstallType {
	case ldspec.DbGHLInstallTypeCompany, ldspec.DbGHLInstallTypeLocation:
	default:
		return fmt.Errorf("invalid location install type %q", location.InstallType)
	}
	if isEmptyPtr(location.InstallAuthCode) {
		return errors.New("location install auth code is empty")
	}
	return nil
}

func validateServiceAccount(account *ldspec.DbServiceAccount) error {
	if account == nil {
		return errors.New("service account is nil")
	}
	if isBlank(account.ClientId) {
		return required("service account client id")
	}
	return nil
}

// validateSystemAdmin requires only the username: an admin without a
// password cannot log in until one is set.
func validateSystemAdmin(admin *ldspec.DbSystemAdmin) error {
	if admin == nil {
		return errors.New("system admin is nil")
	}
	if isBlank(admin.Username) {
		return required("system admin username")
	}
	return nil
}

// validateNode requires only the node id: a node without a status is down.
func validateNode(node *ldspec.DbServerNode) error {
	if node == nil {
		return errors.New("node is nil")
	}
	if isBlank(node.NodeId) {
		return required("node id")
	}
	return nil
}

// validatePayment requires what the payments of a location are listed by:
// the location, the amount and when it was paid.
func validatePayment(payment *ldspec.DbPaymentRecord) error {
	if payment == nil {
		return errors.New("payment is nil")
	}
	if isBlankPtr(payment.LocationId) {
		return required("payment location id")
	}
	if payment.Amount == nil {
		return required("payment amount")
	}
	if payment.DateTime == nil || payment.DateTime.IsZero() {
		return required("payment date")
	}
	return nil
}

func validatePaidSubscription(subscription *ldspec.DbPaidSubscription) error {
	if subscription == nil {
		return errors.New("paid subscription is nil")
	}
	if isBlank(subscription.LocationId) {
		return required("paid subscription location id")
	}
	if isBlank(subscription.BusinessId) {
		return required("paid subscription business id")
	}
	return nil
}
