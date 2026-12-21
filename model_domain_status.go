// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// DomainStatus The domain status:
//   - `OK` - Ok
//   - `INACTIVE` - Inactive
//   - `PENDING_TRANSFER` - Pending transfer
//   - `PENDING_RENEW` - Pending renew
//   - `PENDING_UPDATE` - Pending update
//   - `DELETE_REQUESTED` - Delete requested
//   - `PENDING_DELETE` - Pending delete
//   - `ADD_PERIOD` - Add period
//   - `RENEW_PERIOD` - Renew period
//   - `AUTO_RENEW_PERIOD` - Auto renew period
//   - `TRANSFER_PERIOD` - Transfer period
//   - `REDEMPTION_PERIOD` - Redemption period
//   - `PENDING_RESTORE` - Pending restore
//   - `CLIENT_HOLD` - Client hold
//   - `CLIENT_DELETE_PROHIBITED` - Client delete prohibited
//   - `CLIENT_UPDATE_PROHIBITED` - Client update prohibited
//   - `CLIENT_RENEW_PROHIBITED` - Client renew prohibited
//   - `CLIENT_TRANSFER_PROHIBITED` - Client transfer prohibited
//   - `REGISTRAR_HOLD` - Registrar hold
//   - `REGISTRAR_DELETE_PROHIBITED` - Registrar delete prohibited
//   - `REGISTRAR_UPDATE_PROHIBITED` - Registrar update prohibited
//   - `REGISTRAR_RENEW_PROHIBITED` - Registrar renew prohibited
//   - `REGISTRAR_TRANSFER_PROHIBITED` - Registrar transfer prohibited
//   - `SERVER_HOLD` - Server hold
//   - `SERVER_DELETE_PROHIBITED` - Server delete prohibited
//   - `SERVER_UPDATE_PROHIBITED` - Server update prohibited
//   - `SERVER_RENEW_PROHIBITED` - Server renew prohibited
//   - `SERVER_TRANSFER_PROHIBITED` - Server transfer prohibited
//   - `PENDING_VALIDATION` - Domain pending registrant validation
//   - `PRIVACY_PROTECT_PROHIBITED` - Privacy protect prohibited
//   - `EXPIRED` - Domain has expired
//   - `IRTPC_TRANSFER_PROHIBITED` - Transfer prohibited due to IRTP-C
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type DomainStatus string

// The values of DomainStatus.
const (
	DomainStatusOk                          DomainStatus = "OK"
	DomainStatusInactive                    DomainStatus = "INACTIVE"
	DomainStatusPendingTransfer             DomainStatus = "PENDING_TRANSFER"
	DomainStatusClientTransferProhibited    DomainStatus = "CLIENT_TRANSFER_PROHIBITED"
	DomainStatusServerTransferProhibited    DomainStatus = "SERVER_TRANSFER_PROHIBITED"
	DomainStatusRegistrarTransferProhibited DomainStatus = "REGISTRAR_TRANSFER_PROHIBITED"
	DomainStatusPendingRenew                DomainStatus = "PENDING_RENEW"
	DomainStatusClientRenewProhibited       DomainStatus = "CLIENT_RENEW_PROHIBITED"
	DomainStatusServerRenewProhibited       DomainStatus = "SERVER_RENEW_PROHIBITED"
	DomainStatusRegistrarRenewProhibited    DomainStatus = "REGISTRAR_RENEW_PROHIBITED"
	DomainStatusPendingUpdate               DomainStatus = "PENDING_UPDATE"
	DomainStatusClientUpdateProhibited      DomainStatus = "CLIENT_UPDATE_PROHIBITED"
	DomainStatusServerUpdateProhibited      DomainStatus = "SERVER_UPDATE_PROHIBITED"
	DomainStatusRegistrarUpdateProhibited   DomainStatus = "REGISTRAR_UPDATE_PROHIBITED"
	DomainStatusClientHold                  DomainStatus = "CLIENT_HOLD"
	DomainStatusServerHold                  DomainStatus = "SERVER_HOLD"
	DomainStatusRegistrarHold               DomainStatus = "REGISTRAR_HOLD"
	DomainStatusDeleteRequested             DomainStatus = "DELETE_REQUESTED"
	DomainStatusAddPeriod                   DomainStatus = "ADD_PERIOD"
	DomainStatusAutoRenewPeriod             DomainStatus = "AUTO_RENEW_PERIOD"
	DomainStatusRenewPeriod                 DomainStatus = "RENEW_PERIOD"
	DomainStatusTransferPeriod              DomainStatus = "TRANSFER_PERIOD"
	DomainStatusRedemptionPeriod            DomainStatus = "REDEMPTION_PERIOD"
	DomainStatusPendingRestore              DomainStatus = "PENDING_RESTORE"
	DomainStatusPendingDelete               DomainStatus = "PENDING_DELETE"
	DomainStatusClientDeleteProhibited      DomainStatus = "CLIENT_DELETE_PROHIBITED"
	DomainStatusServerDeleteProhibited      DomainStatus = "SERVER_DELETE_PROHIBITED"
	DomainStatusRegistrarDeleteProhibited   DomainStatus = "REGISTRAR_DELETE_PROHIBITED"
	DomainStatusPendingValidation           DomainStatus = "PENDING_VALIDATION"
	DomainStatusPrivacyProtectProhibited    DomainStatus = "PRIVACY_PROTECT_PROHIBITED"
	DomainStatusExpired                     DomainStatus = "EXPIRED"
	DomainStatusIrtpcTransferProhibited     DomainStatus = "IRTPC_TRANSFER_PROHIBITED"
)

// rtrDomainStatusValues are the values of DomainStatus, in the order the api lists them.
var rtrDomainStatusValues = []DomainStatus{
	"OK",
	"INACTIVE",
	"PENDING_TRANSFER",
	"CLIENT_TRANSFER_PROHIBITED",
	"SERVER_TRANSFER_PROHIBITED",
	"REGISTRAR_TRANSFER_PROHIBITED",
	"PENDING_RENEW",
	"CLIENT_RENEW_PROHIBITED",
	"SERVER_RENEW_PROHIBITED",
	"REGISTRAR_RENEW_PROHIBITED",
	"PENDING_UPDATE",
	"CLIENT_UPDATE_PROHIBITED",
	"SERVER_UPDATE_PROHIBITED",
	"REGISTRAR_UPDATE_PROHIBITED",
	"CLIENT_HOLD",
	"SERVER_HOLD",
	"REGISTRAR_HOLD",
	"DELETE_REQUESTED",
	"ADD_PERIOD",
	"AUTO_RENEW_PERIOD",
	"RENEW_PERIOD",
	"TRANSFER_PERIOD",
	"REDEMPTION_PERIOD",
	"PENDING_RESTORE",
	"PENDING_DELETE",
	"CLIENT_DELETE_PROHIBITED",
	"SERVER_DELETE_PROHIBITED",
	"REGISTRAR_DELETE_PROHIBITED",
	"PENDING_VALIDATION",
	"PRIVACY_PROTECT_PROHIBITED",
	"EXPIRED",
	"IRTPC_TRANSFER_PROHIBITED",
}

// DomainStatusValues returns the values of DomainStatus this client knows.
func DomainStatusValues() []DomainStatus {
	return append([]DomainStatus(nil), rtrDomainStatusValues...)
}

func (v *DomainStatus) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("DomainStatus: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = DomainStatus(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v DomainStatus) IsValid() bool {
	for _, existing := range rtrDomainStatusValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v DomainStatus) Ptr() *DomainStatus {
	return &v
}
