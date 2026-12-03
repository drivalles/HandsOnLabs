package ldtenant

import (
	"errors"
	"fmt"
	"ld-backend/internal/spec"
	"strings"
)

// The validations below reject the records that are obviously wrong before
// they reach the tenant database: the missing identity of a record, the
// missing references it cannot exist without, and the empty strings saved
// in a unique column, which would collide with each other. They check only
// what every caller must set; the fields some records lack in practice, as
// the phone number of a call imported from GHL, are not required.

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

// isMissingRef tells if the reference has no id and no record to save with
// it.
func isMissingRef[T any](id uint, ref *T) bool {
	return id == 0 && ref == nil
}

// isMissingRefPtr tells if the optional-typed reference has no id and no
// record to save with it.
func isMissingRefPtr[T any](id *uint, ref *T) bool {
	return (id == nil || *id == 0) && ref == nil
}

func validateDialerSession(session *ldspec.DbDialerSession) error {
	if session == nil {
		return errors.New("dialer session is nil")
	}
	if isBlank(session.CompanyId) {
		return required("company id")
	}
	if isBlank(session.LocationId) {
		return required("location id")
	}
	if isBlank(session.NodeId) {
		return required("node id")
	}
	if isBlank(session.SessionId) {
		return required("session id")
	}
	if isBlank(session.SessionDate) {
		return required("session date")
	}
	if isEmptyPtr(session.LastCallsSIPSessionId) {
		return errors.New("last call SIP session id is empty")
	}
	return nil
}

// validateCall requires the call to be identified, by its GHL id or by the
// SIP session id of the dialer; the phone number, the user and the contact
// may be missing in the calls imported from GHL.
func validateCall(call *ldspec.DbCall) error {
	if call == nil {
		return errors.New("call is nil")
	}
	if isEmptyPtr(call.GHLId) {
		return errors.New("call GHL id is empty")
	}
	if isEmptyPtr(call.SIPSessionId) {
		return errors.New("call SIP session id is empty")
	}
	if call.PhoneNumber == "" {
		return errors.New("call phone number is empty")
	}
	if call.DidNumber == nil || isEmptyPtr(call.DidNumber) {
		return errors.New("call did number is empty")
	}
	return nil
}

func validateCallScript(script *ldspec.DbCallScript) error {
	if script == nil {
		return errors.New("call script is nil")
	}
	if isBlank(script.Name) {
		return required("call script name")
	}
	return nil
}

func validateDisposition(disposition *ldspec.DbDisposition) error {
	if disposition == nil {
		return errors.New("disposition is nil")
	}
	if isBlank(disposition.Name) {
		return required("disposition name")
	}
	if isEmptyPtr(disposition.GHLId) {
		return errors.New("disposition GHL id is empty")
	}
	return nil
}

func validatePipeline(pipeline *ldspec.DbPipeline) error {
	if pipeline == nil {
		return errors.New("pipeline is nil")
	}
	if isBlank(pipeline.GHLId) {
		return required("pipeline GHL id")
	}
	return nil
}

func validateStage(stage *ldspec.DbPipelineStage) error {
	if stage == nil {
		return errors.New("stage is nil")
	}
	if isBlank(stage.GHLId) {
		return required("stage GHL id")
	}
	if isMissingRef(stage.PipelineId, stage.Pipeline) {
		return required("stage pipeline")
	}
	return nil
}

func validateOpportunity(opportunity *ldspec.DbOpportunity) error {
	if opportunity == nil {
		return errors.New("opportunity is nil")
	}
	if isBlank(opportunity.GHLId) {
		return required("opportunity GHL id")
	}
	if isMissingRef(opportunity.ContactId, opportunity.Contact) {
		return required("opportunity contact")
	}
	if isMissingRef(opportunity.PipelineId, opportunity.Pipeline) {
		return required("opportunity pipeline")
	}
	if isMissingRef(opportunity.StageId, opportunity.Stage) {
		return required("opportunity stage")
	}
	return nil
}

func validateTransferContact(contact *ldspec.DbTransferContact) error {
	if contact == nil {
		return errors.New("transfer contact is nil")
	}
	if isBlank(contact.Name) {
		return required("transfer contact name")
	}
	if isBlankPtr(contact.PhoneNumber) {
		return required("transfer contact phone number")
	}
	return nil
}

func validateUser(user *ldspec.DbUser) error {
	if user == nil {
		return errors.New("user is nil")
	}
	if isBlankPtr(user.GHLId) {
		return required("user GHL id")
	}
	if user.LDAccessType != nil && !user.LDAccessType.IsValid() {
		return fmt.Errorf("invalid user access %q", *user.LDAccessType)
	}
	return nil
}

// validateContact requires only the GHL id: GHL has contacts without names
// or phone numbers.
func validateContact(contact *ldspec.DbContact) error {
	if contact == nil {
		return errors.New("contact is nil")
	}
	if isBlank(contact.GHLId) {
		return required("contact GHL id")
	}
	return nil
}

func validateDid(did *ldspec.DbDid) error {
	if did == nil {
		return errors.New("did is nil")
	}
	if isBlank(did.DidNumber) {
		return required("did number")
	}
	return nil
}

func validateDidGroup(group *ldspec.DbDidGroup) error {
	if group == nil {
		return errors.New("did group is nil")
	}
	if isBlank(group.Name) {
		return required("did group name")
	}
	return nil
}

func validateDidHealthReport(report *ldspec.DbDidHealthReport) error {
	if report == nil {
		return errors.New("did health report is nil")
	}
	if isMissingRefPtr(report.DidId, report.Did) {
		return required("did health report did")
	}
	return nil
}
