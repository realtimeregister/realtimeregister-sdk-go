// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// BillableAction is one of the values listed below.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type BillableAction string

// The values of BillableAction.
const (
	BillableActionCreate            BillableAction = "CREATE"
	BillableActionTransfer          BillableAction = "TRANSFER"
	BillableActionRenew             BillableAction = "RENEW"
	BillableActionRestore           BillableAction = "RESTORE"
	BillableActionTransferRestore   BillableAction = "TRANSFER_RESTORE"
	BillableActionUpdate            BillableAction = "UPDATE"
	BillableActionRegistrantChange  BillableAction = "REGISTRANT_CHANGE"
	BillableActionPrivacyProtect    BillableAction = "PRIVACY_PROTECT"
	BillableActionLocalContact      BillableAction = "LOCAL_CONTACT"
	BillableActionNegativeMarkup    BillableAction = "NEGATIVE_MARKUP"
	BillableActionRequest           BillableAction = "REQUEST"
	BillableActionExtraWildcard     BillableAction = "EXTRA_WILDCARD"
	BillableActionExtraDomain       BillableAction = "EXTRA_DOMAIN"
	BillableActionRegistryLock      BillableAction = "REGISTRY_LOCK"
	BillableActionExtraUser         BillableAction = "EXTRA_USER"
	BillableActionExtraBrand        BillableAction = "EXTRA_BRAND"
	BillableActionExtraRecords      BillableAction = "EXTRA_RECORDS"
	BillableActionRoundingRemainder BillableAction = "ROUNDING_REMAINDER"
	BillableActionDomain            BillableAction = "DOMAIN"
	BillableActionWildcard          BillableAction = "WILDCARD"
)

// rtrBillableActionValues are the values of BillableAction, in the order the api lists them.
var rtrBillableActionValues = []BillableAction{
	"CREATE",
	"TRANSFER",
	"RENEW",
	"RESTORE",
	"TRANSFER_RESTORE",
	"UPDATE",
	"REGISTRANT_CHANGE",
	"PRIVACY_PROTECT",
	"LOCAL_CONTACT",
	"NEGATIVE_MARKUP",
	"REQUEST",
	"EXTRA_WILDCARD",
	"EXTRA_DOMAIN",
	"REGISTRY_LOCK",
	"EXTRA_USER",
	"EXTRA_BRAND",
	"EXTRA_RECORDS",
	"ROUNDING_REMAINDER",
	"DOMAIN",
	"WILDCARD",
}

// BillableActionValues returns the values of BillableAction this client knows.
func BillableActionValues() []BillableAction {
	return append([]BillableAction(nil), rtrBillableActionValues...)
}

func (v *BillableAction) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("BillableAction: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = BillableAction(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v BillableAction) IsValid() bool {
	for _, existing := range rtrBillableActionValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v BillableAction) Ptr() *BillableAction {
	return &v
}
