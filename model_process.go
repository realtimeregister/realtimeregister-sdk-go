// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Process A process
type Process struct {
	// Account reservation made for this process, map of currency and amount in cents
	Reservation map[string]int64 `json:"reservation,omitempty"`
	// Account transaction made for this process, map of currency and amount in cents
	Transaction map[string]int64 `json:"transaction,omitempty"`
	// Account refund made for this process, map of currency and amount in cents
	Refund map[string]int64 `json:"refund,omitempty"`
	// The content of the command used to start the process, its shape depends on the commandType
	Command map[string]interface{} `json:"command"`
	// The process ID
	ID int64 `json:"id"`
	// The user that initiated the process, formatted as `{customerHandle}/{loginName}`
	User string `json:"user"`
	// The customer the process belongs to
	Customer string `json:"customer"`
	// Status of the process
	Status ProcessStatus `json:"status"`
	// The date the process was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the process was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The date the process was started
	StartedDate *time.Time `json:"startedDate,omitempty"`
	// The type of entity this process relates to, one of: `acme`, `billing`, `brand`, `brandTemplate`, `certificate`, `contact`, `contract`, `customer`, `dnstemplate`, `domain`, `host`, `notificationRule`, `notificationSchedule`, `process`, `registry-contact`, `role`, `sitelockAccount`, `sitelockSite`, `user`, `userrole`, `zone`
	Type string `json:"type"`
	// The identifier of entity this process relates to (e.g. the domain name or contact handle)
	Identifier *string `json:"identifier,omitempty"`
	// The action performed on the entity this process relates to, one of: `activate`, `addwebauthn`, `autoDelete`, `autoRenew`, `autoUpdate`, `bulkPushTransfer`, `charge`, `create`, `createapikey`, `createhmackey`, `createrecoverykeys`, `credit`, `deactivate`, `deactivatemfa`, `deactivatetotp`, `delete`, `deleteapikey`, `deletewebauthn`, `deposit`, `import`, `incomingInternalTransfer`, `incomingTransfer`, `keyRollover`, `minimumDepositAmount`, `negativeBalance`, `negativeBalanceReached`, `outgoingInternalTransfer`, `outgoingTransfer`, `pushTransfer`, `refund`, `reissue`, `renew`, `request`, `resetPassword`, `restore`, `revoke`, `setuptotp`, `sign`, `split`, `sync`, `update`, `validate`, `watermarks`
	Action string `json:"action"`
	// The possible resume types for the process
	ResumeTypes []ResumeType `json:"resumeTypes,omitempty"`
	// The products billed in this process
	Billables []ProcessBillable `json:"billables,omitempty"`
	// The content of the error returned by the process
	Error *SrsDetails `json:"error,omitempty"`
	// Status detail of the process, a more detailed explanation why a process is in current status
	StatusDetail *string `json:"statusDetail,omitempty"`
	// The type of the command used to start the process, which determines the shape of the command
	CommandType string `json:"commandType"`
	// the json this was read from, for Concrete() - the fields of the type the
	// commandType names are not on this one
	rtrRaw json.RawMessage
}

type _Process Process

// NewProcess returns a Process with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProcess(command map[string]interface{}, iD int64, user string, customer string, status ProcessStatus, createdDate time.Time, type_ string, action string, commandType string) *Process {
	this := Process{}
	this.Command = command
	this.ID = iD
	this.User = user
	this.Customer = customer
	this.Status = status
	this.CreatedDate = createdDate
	this.Type = type_
	this.Action = action
	this.CommandType = commandType
	return &this
}

// GetReservation returns the Reservation field value if set, zero value otherwise.
func (o *Process) GetReservation() map[string]int64 {
	if o == nil || isNil(o.Reservation) {
		var ret map[string]int64
		return ret
	}
	return o.Reservation
}

// GetTransaction returns the Transaction field value if set, zero value otherwise.
func (o *Process) GetTransaction() map[string]int64 {
	if o == nil || isNil(o.Transaction) {
		var ret map[string]int64
		return ret
	}
	return o.Transaction
}

// GetRefund returns the Refund field value if set, zero value otherwise.
func (o *Process) GetRefund() map[string]int64 {
	if o == nil || isNil(o.Refund) {
		var ret map[string]int64
		return ret
	}
	return o.Refund
}

// GetCommand returns the Command field value
func (o *Process) GetCommand() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}

	return o.Command
}

// GetID returns the ID field value
func (o *Process) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetUser returns the User field value
func (o *Process) GetUser() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.User
}

// GetCustomer returns the Customer field value
func (o *Process) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetStatus returns the Status field value
func (o *Process) GetStatus() ProcessStatus {
	if o == nil {
		var ret ProcessStatus
		return ret
	}

	return o.Status
}

// GetCreatedDate returns the CreatedDate field value
func (o *Process) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *Process) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetStartedDate returns the StartedDate field value if set, zero value otherwise.
func (o *Process) GetStartedDate() time.Time {
	if o == nil || isNil(o.StartedDate) {
		var ret time.Time
		return ret
	}
	return *o.StartedDate
}

// GetType returns the Type field value
func (o *Process) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetIdentifier returns the Identifier field value if set, zero value otherwise.
func (o *Process) GetIdentifier() string {
	if o == nil || isNil(o.Identifier) {
		var ret string
		return ret
	}
	return *o.Identifier
}

// GetAction returns the Action field value
func (o *Process) GetAction() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Action
}

// GetResumeTypes returns the ResumeTypes field value if set, zero value otherwise.
func (o *Process) GetResumeTypes() []ResumeType {
	if o == nil || isNil(o.ResumeTypes) {
		var ret []ResumeType
		return ret
	}
	return o.ResumeTypes
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *Process) GetBillables() []ProcessBillable {
	if o == nil || isNil(o.Billables) {
		var ret []ProcessBillable
		return ret
	}
	return o.Billables
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *Process) GetError() SrsDetails {
	if o == nil || isNil(o.Error) {
		var ret SrsDetails
		return ret
	}
	return *o.Error
}

// GetStatusDetail returns the StatusDetail field value if set, zero value otherwise.
func (o *Process) GetStatusDetail() string {
	if o == nil || isNil(o.StatusDetail) {
		var ret string
		return ret
	}
	return *o.StatusDetail
}

// GetCommandType returns the CommandType field value
func (o *Process) GetCommandType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CommandType
}

func (o Process) MarshalJSON() ([]byte, error) {
	// one read from the api is written as it was sent: the fields of the type its
	// commandType names are not on this one, and toMap would leave them out
	if o.rtrRaw != nil {
		return o.rtrRaw, nil
	}
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Process) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Reservation) {
		toSerialize["reservation"] = o.Reservation
	}
	if !isNil(o.Transaction) {
		toSerialize["transaction"] = o.Transaction
	}
	if !isNil(o.Refund) {
		toSerialize["refund"] = o.Refund
	}
	toSerialize["command"] = o.Command
	toSerialize["id"] = o.ID
	toSerialize["user"] = o.User
	toSerialize["customer"] = o.Customer
	toSerialize["status"] = o.Status
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.StartedDate) {
		toSerialize["startedDate"] = o.StartedDate
	}
	toSerialize["type"] = o.Type
	if !isNil(o.Identifier) {
		toSerialize["identifier"] = o.Identifier
	}
	toSerialize["action"] = o.Action
	if !isNil(o.ResumeTypes) {
		toSerialize["resumeTypes"] = o.ResumeTypes
	}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.Error) {
		toSerialize["error"] = o.Error
	}
	if !isNil(o.StatusDetail) {
		toSerialize["statusDetail"] = o.StatusDetail
	}
	toSerialize["commandType"] = o.CommandType
	return toSerialize, nil
}

func (o *Process) UnmarshalJSON(data []byte) (err error) {
	varProcess := _Process{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varProcess)

	if err != nil {
		return err
	}

	*o = Process(varProcess)
	// a copy: data is the decoder's buffer, not this value's to keep
	o.rtrRaw = append(json.RawMessage(nil), data...)

	return err
}

// AnyProcess is a *Process, or a pointer to a type that extends it: what
// Concrete returns, for a type switch.
type AnyProcess interface {
	rtrProcess() *Process
}

func (o *Process) rtrProcess() *Process {
	return o
}

// Concrete returns the Process as the type its commandType names, for a type
// switch: a *Process for a value that names Process itself, for one this client
// does not know yet (a type the api adds later still reads), and for one built in code
// rather than read from the api.
func (o *Process) Concrete() (AnyProcess, error) {
	if o == nil || o.rtrRaw == nil {
		return o, nil
	}
	var concrete AnyProcess
	switch o.GetCommandType() {
	case "ActivateCustomerCommand":
		concrete = &ActivateCustomerProcess{}
	case "ActivateUserCommand":
		concrete = &ActivateUserProcess{}
	case "AddContactRegistryPropertiesCommand":
		concrete = &AddContactRegistryPropertiesProcess{}
	case "AddWebAuthnCommand":
		concrete = &AddWebAuthnProcess{}
	case "AllotMarketingCreditCommand":
		concrete = &AllotMarketingCreditProcess{}
	case "AutoDeleteDomainCommand":
		concrete = &AutoDeleteDomainProcess{}
	case "AutoRenewDomainCommand":
		concrete = &AutoRenewDomainProcess{}
	case "AutoUpdateDomainCommand":
		concrete = &AutoUpdateDomainProcess{}
	case "BulkPushTransferCommand":
		concrete = &BulkPushTransferProcess{}
	case "ChargeCustomerCommand":
		concrete = &ChargeCustomerProcess{}
	case "CreateACMESubscriptionCommand":
		concrete = &CreateACMESubscriptionProcess{}
	case "CreateApiKeyCommand":
		concrete = &CreateAPIKeyProcess{}
	case "CreateBrandCommand":
		concrete = &CreateBrandProcess{}
	case "CreateContactCommand":
		concrete = &CreateContactProcess{}
	case "CreateCustomerCommand":
		concrete = &CreateCustomerProcess{}
	case "CreateDepositCommand":
		concrete = &CreateDepositProcess{}
	case "CreateDomainCommand":
		concrete = &CreateDomainProcess{}
	case "CreateHmacKeyCommand":
		concrete = &CreateHmacKeyProcess{}
	case "CreateHostCommand":
		concrete = &CreateHostProcess{}
	case "CreateNotificationRuleCommand":
		concrete = &CreateNotificationRuleProcess{}
	case "CreateNotificationScheduleCommand":
		concrete = &CreateNotificationScheduleProcess{}
	case "CreateRecoveryKeysCommand":
		concrete = &CreateRecoveryKeysProcess{}
	case "CreateSiteLockAccountCommand":
		concrete = &CreateSiteLockAccountProcess{}
	case "CreateSiteLockSiteCommand":
		concrete = &CreateSiteLockSiteProcess{}
	case "CreateTemplateCommand":
		concrete = &CreateTemplateProcess{}
	case "CreateUserCommand":
		concrete = &CreateUserProcess{}
	case "CreateUserRoleCommand":
		concrete = &CreateUserRoleProcess{}
	case "CreateZoneCommand":
		concrete = &CreateZoneProcess{}
	case "CreditPaymentCommand":
		concrete = &CreditPaymentProcess{}
	case "DeactivateCustomerCommand":
		concrete = &DeactivateCustomerProcess{}
	case "DeactivateMFACommand":
		concrete = &DeactivateMFAProcess{}
	case "DeactivateTOTPCommand":
		concrete = &DeactivateTOTPProcess{}
	case "DeactivateUserCommand":
		concrete = &DeactivateUserProcess{}
	case "DeleteACMESubscriptionCommand":
		concrete = &DeleteACMESubscriptionProcess{}
	case "DeleteApiKeyCommand":
		concrete = &DeleteAPIKeyProcess{}
	case "DeleteBrandCommand":
		concrete = &DeleteBrandProcess{}
	case "DeleteContactCommand":
		concrete = &DeleteContactProcess{}
	case "DeleteContactRegistryAccountCommand":
		concrete = &DeleteContactRegistryAccountProcess{}
	case "DeleteDomainCommand":
		concrete = &DeleteDomainProcess{}
	case "DeleteHostCommand":
		concrete = &DeleteHostProcess{}
	case "DeleteNotificationRuleCommand":
		concrete = &DeleteNotificationRuleProcess{}
	case "DeleteNotificationScheduleCommand":
		concrete = &DeleteNotificationScheduleProcess{}
	case "DeleteSiteLockAccountCommand":
		concrete = &DeleteSiteLockAccountProcess{}
	case "DeleteSiteLockSiteCommand":
		concrete = &DeleteSiteLockSiteProcess{}
	case "DeleteTemplateCommand":
		concrete = &DeleteTemplateProcess{}
	case "DeleteUserRoleCommand":
		concrete = &DeleteUserRoleProcess{}
	case "DeleteWebAuthnCommand":
		concrete = &DeleteWebAuthnProcess{}
	case "DeleteZoneCommand":
		concrete = &DeleteZoneProcess{}
	case "ImportCertificateCommand":
		concrete = &ImportCertificateProcess{}
	case "IncomingTransferDomainCommand":
		concrete = &IncomingTransferDomainProcess{}
	case "InternalOutgoingTransferDomainCommand":
		concrete = &InternalOutgoingTransferDomainProcess{}
	case "InternalTransferDomainCommand":
		concrete = &InternalTransferDomainProcess{}
	case "KeyRolloverZoneCommand":
		concrete = &KeyRolloverZoneProcess{}
	case "NegativeBalanceReachedCommand":
		concrete = &NegativeBalanceReachedProcess{}
	case "OutgoingTransferDomainCommand":
		concrete = &OutgoingTransferDomainProcess{}
	case "PushTransferDomainCommand":
		concrete = &PushTransferDomainProcess{}
	case "ReissueCertificateCommand":
		concrete = &ReissueCertificateProcess{}
	case "RenewACMESubscriptionCommand":
		concrete = &RenewACMESubscriptionProcess{}
	case "RenewCertificateCommand":
		concrete = &RenewCertificateProcess{}
	case "RenewDomainCommand":
		concrete = &RenewDomainProcess{}
	case "RenewSiteLockSiteCommand":
		concrete = &RenewSiteLockSiteProcess{}
	case "RequestCertificateCommand":
		concrete = &RequestCertificateProcess{}
	case "ResetSiteLockAccountPasswordCommand":
		concrete = &ResetSiteLockAccountPasswordProcess{}
	case "ResetUserPasswordCommand":
		concrete = &ResetUserPasswordProcess{}
	case "RestoreDomainCommand":
		concrete = &RestoreDomainProcess{}
	case "RevokeCertificateCommand":
		concrete = &RevokeCertificateProcess{}
	case "RevokeCustomerCommand":
		concrete = &RevokeCustomerProcess{}
	case "SetCustomerMinimumDepositAmountCommand":
		concrete = &SetCustomerMinimumDepositAmountProcess{}
	case "SetCustomerWatermarksCommand":
		concrete = &SetCustomerWatermarksProcess{}
	case "SetNegativeBalanceCommand":
		concrete = &SetNegativeBalanceProcess{}
	case "SetupTOTPCommand":
		concrete = &SetupTOTPProcess{}
	case "SignCustomerContractCommand":
		concrete = &SignCustomerContractProcess{}
	case "SplitContactCommand":
		concrete = &SplitContactProcess{}
	case "SyncContactCommand":
		concrete = &SyncContactProcess{}
	case "SyncDomainCommand":
		concrete = &SyncDomainProcess{}
	case "SyncHostCommand":
		concrete = &SyncHostProcess{}
	case "UpdateACMESubscriptionCommand":
		concrete = &UpdateACMESubscriptionProcess{}
	case "UpdateBrandCommand":
		concrete = &UpdateBrandProcess{}
	case "UpdateBrandTemplateCommand":
		concrete = &UpdateBrandTemplateProcess{}
	case "UpdateContactCommand":
		concrete = &UpdateContactProcess{}
	case "UpdateContactRegistryPropertiesCommand":
		concrete = &UpdateContactRegistryPropertiesProcess{}
	case "UpdateCustomerCommand":
		concrete = &UpdateCustomerProcess{}
	case "UpdateDomainCommand":
		concrete = &UpdateDomainProcess{}
	case "UpdateHostCommand":
		concrete = &UpdateHostProcess{}
	case "UpdateNotificationRuleCommand":
		concrete = &UpdateNotificationRuleProcess{}
	case "UpdateNotificationScheduleCommand":
		concrete = &UpdateNotificationScheduleProcess{}
	case "UpdatePrivacyContactCommand":
		concrete = &UpdatePrivacyContactProcess{}
	case "UpdateSiteLockSiteCommand":
		concrete = &UpdateSiteLockSiteProcess{}
	case "UpdateTemplateCommand":
		concrete = &UpdateTemplateProcess{}
	case "UpdateUserCommand":
		concrete = &UpdateUserProcess{}
	case "UpdateUserRoleCommand":
		concrete = &UpdateUserRoleProcess{}
	case "UpdateZoneCommand":
		concrete = &UpdateZoneProcess{}
	case "ValidateACMESubscriptionCommand":
		concrete = &ValidateACMESubscriptionProcess{}
	case "ValidateContactCommand":
		concrete = &ValidateContactProcess{}
	default:
		return o, nil
	}
	if err := rtrUnmarshal(o.rtrRaw, concrete); err != nil {
		return nil, err
	}
	return concrete, nil
}
