// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// BrandTemplateName Identifies a brand notification template.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type BrandTemplateName string

// The values of BrandTemplateName.
const (
	BrandTemplateNameERRPWeek                          BrandTemplateName = "ERRP_WEEK"
	BrandTemplateNameERRPMonth                         BrandTemplateName = "ERRP_MONTH"
	BrandTemplateNameERRPCustom                        BrandTemplateName = "ERRP_CUSTOM"
	BrandTemplateNameERRPExpired                       BrandTemplateName = "ERRP_EXPIRED"
	BrandTemplateNameExpiredPage                       BrandTemplateName = "EXPIRED_PAGE"
	BrandTemplateNameEmailHeader                       BrandTemplateName = "EMAIL_HEADER"
	BrandTemplateNameEmailFooter                       BrandTemplateName = "EMAIL_FOOTER"
	BrandTemplateNameIncomingFoa                       BrandTemplateName = "INCOMING_FOA"
	BrandTemplateNameIncomingToken                     BrandTemplateName = "INCOMING_TOKEN"
	BrandTemplateNameOutgoingFoa                       BrandTemplateName = "OUTGOING_FOA"
	BrandTemplateNameInternalFoa                       BrandTemplateName = "INTERNAL_FOA"
	BrandTemplateNameWebHeader                         BrandTemplateName = "WEB_HEADER"
	BrandTemplateNameWebFooter                         BrandTemplateName = "WEB_FOOTER"
	BrandTemplateNameIncomingFoaForm                   BrandTemplateName = "INCOMING_FOA_FORM"
	BrandTemplateNameIncomingTokenForm                 BrandTemplateName = "INCOMING_TOKEN_FORM"
	BrandTemplateNameOutgoingFoaForm                   BrandTemplateName = "OUTGOING_FOA_FORM"
	BrandTemplateNameUpdateDomainTokenForm             BrandTemplateName = "UPDATE_DOMAIN_TOKEN_FORM"
	BrandTemplateNameInternalFoaForm                   BrandTemplateName = "INTERNAL_FOA_FORM"
	BrandTemplateNameInternalTokenForm                 BrandTemplateName = "INTERNAL_TOKEN_FORM"
	BrandTemplateNameConfirmBrand                      BrandTemplateName = "CONFIRM_BRAND"
	BrandTemplateNameConfirmBrandForm                  BrandTemplateName = "CONFIRM_BRAND_FORM"
	BrandTemplateNameValidateContact                   BrandTemplateName = "VALIDATE_CONTACT"
	BrandTemplateNameValidateContactForm               BrandTemplateName = "VALIDATE_CONTACT_FORM"
	BrandTemplateNameWDRP                              BrandTemplateName = "WDRP"
	BrandTemplateNameThankYouPage                      BrandTemplateName = "THANK_YOU_PAGE"
	BrandTemplateNameErrorPage                         BrandTemplateName = "ERROR_PAGE"
	BrandTemplateNamePendingValidation                 BrandTemplateName = "PENDING_VALIDATION"
	BrandTemplateNameTmchClaimAck                      BrandTemplateName = "TMCH_CLAIM_ACK"
	BrandTemplateNameTmchClaimAckForm                  BrandTemplateName = "TMCH_CLAIM_ACK_FORM"
	BrandTemplateNameTmchClaimAckAndValidation         BrandTemplateName = "TMCH_CLAIM_ACK_AND_VALIDATION"
	BrandTemplateNameTmchClaimAckAndValidationForm     BrandTemplateName = "TMCH_CLAIM_ACK_AND_VALIDATION_FORM"
	BrandTemplateNameClearDomainRegistrant             BrandTemplateName = "CLEAR_DOMAIN_REGISTRANT"
	BrandTemplateNameClearDomainRegistrantForm         BrandTemplateName = "CLEAR_DOMAIN_REGISTRANT_FORM"
	BrandTemplateNameClearDomainRegistrantConfirmation BrandTemplateName = "CLEAR_DOMAIN_REGISTRANT_CONFIRMATION"
	BrandTemplateNameUpdateDomain                      BrandTemplateName = "UPDATE_DOMAIN"
	BrandTemplateNameUpdateDomainOldRegistrant         BrandTemplateName = "UPDATE_DOMAIN_OLD_REGISTRANT"
	BrandTemplateNameUpdateDomainOldRegistrantForm     BrandTemplateName = "UPDATE_DOMAIN_OLD_REGISTRANT_FORM"
	BrandTemplateNameUpdateDomainNewRegistrant         BrandTemplateName = "UPDATE_DOMAIN_NEW_REGISTRANT"
	BrandTemplateNameUpdateDomainNewRegistrantForm     BrandTemplateName = "UPDATE_DOMAIN_NEW_REGISTRANT_FORM"
	BrandTemplateNameOldRegistrantChangeNotification   BrandTemplateName = "OLD_REGISTRANT_CHANGE_NOTIFICATION"
	BrandTemplateNameNewRegistrantChangeNotification   BrandTemplateName = "NEW_REGISTRANT_CHANGE_NOTIFICATION"
	BrandTemplateNameUpdateContactOldRegistrant        BrandTemplateName = "UPDATE_CONTACT_OLD_REGISTRANT"
	BrandTemplateNameUpdateContactOldRegistrantForm    BrandTemplateName = "UPDATE_CONTACT_OLD_REGISTRANT_FORM"
	BrandTemplateNameUpdateContactNewRegistrant        BrandTemplateName = "UPDATE_CONTACT_NEW_REGISTRANT"
	BrandTemplateNameUpdateContactNewRegistrantForm    BrandTemplateName = "UPDATE_CONTACT_NEW_REGISTRANT_FORM"
	BrandTemplateNameInternalTransferNewRegistrant     BrandTemplateName = "INTERNAL_TRANSFER_NEW_REGISTRANT"
	BrandTemplateNameInternalTransferNewRegistrantForm BrandTemplateName = "INTERNAL_TRANSFER_NEW_REGISTRANT_FORM"
	BrandTemplateNameIncomingTransferNewRegistrant     BrandTemplateName = "INCOMING_TRANSFER_NEW_REGISTRANT"
	BrandTemplateNameIncomingTransferNewRegistrantForm BrandTemplateName = "INCOMING_TRANSFER_NEW_REGISTRANT_FORM"
	BrandTemplateNameOutgoingTransferPrivacyProtect    BrandTemplateName = "OUTGOING_TRANSFER_PRIVACY_PROTECT"
)

// rtrBrandTemplateNameValues are the values of BrandTemplateName, in the order the api lists them.
var rtrBrandTemplateNameValues = []BrandTemplateName{
	"ERRP_WEEK",
	"ERRP_MONTH",
	"ERRP_CUSTOM",
	"ERRP_EXPIRED",
	"EXPIRED_PAGE",
	"EMAIL_HEADER",
	"EMAIL_FOOTER",
	"INCOMING_FOA",
	"INCOMING_TOKEN",
	"OUTGOING_FOA",
	"INTERNAL_FOA",
	"WEB_HEADER",
	"WEB_FOOTER",
	"INCOMING_FOA_FORM",
	"INCOMING_TOKEN_FORM",
	"OUTGOING_FOA_FORM",
	"UPDATE_DOMAIN_TOKEN_FORM",
	"INTERNAL_FOA_FORM",
	"INTERNAL_TOKEN_FORM",
	"CONFIRM_BRAND",
	"CONFIRM_BRAND_FORM",
	"VALIDATE_CONTACT",
	"VALIDATE_CONTACT_FORM",
	"WDRP",
	"THANK_YOU_PAGE",
	"ERROR_PAGE",
	"PENDING_VALIDATION",
	"TMCH_CLAIM_ACK",
	"TMCH_CLAIM_ACK_FORM",
	"TMCH_CLAIM_ACK_AND_VALIDATION",
	"TMCH_CLAIM_ACK_AND_VALIDATION_FORM",
	"CLEAR_DOMAIN_REGISTRANT",
	"CLEAR_DOMAIN_REGISTRANT_FORM",
	"CLEAR_DOMAIN_REGISTRANT_CONFIRMATION",
	"UPDATE_DOMAIN",
	"UPDATE_DOMAIN_OLD_REGISTRANT",
	"UPDATE_DOMAIN_OLD_REGISTRANT_FORM",
	"UPDATE_DOMAIN_NEW_REGISTRANT",
	"UPDATE_DOMAIN_NEW_REGISTRANT_FORM",
	"OLD_REGISTRANT_CHANGE_NOTIFICATION",
	"NEW_REGISTRANT_CHANGE_NOTIFICATION",
	"UPDATE_CONTACT_OLD_REGISTRANT",
	"UPDATE_CONTACT_OLD_REGISTRANT_FORM",
	"UPDATE_CONTACT_NEW_REGISTRANT",
	"UPDATE_CONTACT_NEW_REGISTRANT_FORM",
	"INTERNAL_TRANSFER_NEW_REGISTRANT",
	"INTERNAL_TRANSFER_NEW_REGISTRANT_FORM",
	"INCOMING_TRANSFER_NEW_REGISTRANT",
	"INCOMING_TRANSFER_NEW_REGISTRANT_FORM",
	"OUTGOING_TRANSFER_PRIVACY_PROTECT",
}

// BrandTemplateNameValues returns the values of BrandTemplateName this client knows.
func BrandTemplateNameValues() []BrandTemplateName {
	return append([]BrandTemplateName(nil), rtrBrandTemplateNameValues...)
}

func (v *BrandTemplateName) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("BrandTemplateName: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = BrandTemplateName(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v BrandTemplateName) IsValid() bool {
	for _, existing := range rtrBrandTemplateNameValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v BrandTemplateName) Ptr() *BrandTemplateName {
	return &v
}
