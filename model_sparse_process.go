// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseProcess A process
//
// The shape a `fields` selection answers with: Process with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Process and its guarantees back.
type SparseProcess struct {
	// Account reservation made for this process, map of currency and amount in cents
	Reservation map[string]int64 `json:"reservation,omitempty"`
	// Account transaction made for this process, map of currency and amount in cents
	Transaction map[string]int64 `json:"transaction,omitempty"`
	// Account refund made for this process, map of currency and amount in cents
	Refund map[string]int64 `json:"refund,omitempty"`
	// The content of the command used to start the process, its shape depends on the commandType
	Command map[string]interface{} `json:"command,omitempty"`
	// The process ID
	ID *int64 `json:"id,omitempty"`
	// The user that initiated the process, formatted as `{customerHandle}/{loginName}`
	User *string `json:"user,omitempty"`
	// The customer the process belongs to
	Customer *string `json:"customer,omitempty"`
	// Status of the process
	Status *ProcessStatus `json:"status,omitempty"`
	// The date the process was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the process was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The date the process was started
	StartedDate *time.Time `json:"startedDate,omitempty"`
	// The type of entity this process relates to, one of: `acme`, `billing`, `brand`, `brandTemplate`, `certificate`, `contact`, `contract`, `customer`, `dnstemplate`, `domain`, `host`, `notificationRule`, `notificationSchedule`, `process`, `registry-contact`, `role`, `sitelockAccount`, `sitelockSite`, `user`, `userrole`, `zone`
	Type *string `json:"type,omitempty"`
	// The identifier of entity this process relates to (e.g. the domain name or contact handle)
	Identifier *string `json:"identifier,omitempty"`
	// The action performed on the entity this process relates to, one of: `activate`, `addwebauthn`, `autoDelete`, `autoRenew`, `autoUpdate`, `bulkPushTransfer`, `charge`, `create`, `createapikey`, `createhmackey`, `createrecoverykeys`, `credit`, `deactivate`, `deactivatemfa`, `deactivatetotp`, `delete`, `deleteapikey`, `deletewebauthn`, `deposit`, `import`, `incomingInternalTransfer`, `incomingTransfer`, `keyRollover`, `minimumDepositAmount`, `negativeBalance`, `negativeBalanceReached`, `outgoingInternalTransfer`, `outgoingTransfer`, `pushTransfer`, `refund`, `reissue`, `renew`, `request`, `resetPassword`, `restore`, `revoke`, `setuptotp`, `sign`, `split`, `sync`, `update`, `validate`, `watermarks`
	Action *string `json:"action,omitempty"`
	// The possible resume types for the process
	ResumeTypes []ResumeType `json:"resumeTypes,omitempty"`
	// The products billed in this process
	Billables []ProcessBillable `json:"billables,omitempty"`
	// The content of the error returned by the process
	Error *SrsDetails `json:"error,omitempty"`
	// Status detail of the process, a more detailed explanation why a process is in current status
	StatusDetail *string `json:"statusDetail,omitempty"`
	// The type of the command used to start the process, which determines the shape of the command
	CommandType *string `json:"commandType,omitempty"`
}

// NewSparseProcess returns a SparseProcess with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseProcess() *SparseProcess {
	this := SparseProcess{}
	return &this
}

// GetReservation returns the Reservation field value if set, zero value otherwise.
func (o *SparseProcess) GetReservation() map[string]int64 {
	if o == nil || isNil(o.Reservation) {
		var ret map[string]int64
		return ret
	}
	return o.Reservation
}

// GetTransaction returns the Transaction field value if set, zero value otherwise.
func (o *SparseProcess) GetTransaction() map[string]int64 {
	if o == nil || isNil(o.Transaction) {
		var ret map[string]int64
		return ret
	}
	return o.Transaction
}

// GetRefund returns the Refund field value if set, zero value otherwise.
func (o *SparseProcess) GetRefund() map[string]int64 {
	if o == nil || isNil(o.Refund) {
		var ret map[string]int64
		return ret
	}
	return o.Refund
}

// GetCommand returns the Command field value if set, zero value otherwise.
func (o *SparseProcess) GetCommand() map[string]interface{} {
	if o == nil || isNil(o.Command) {
		var ret map[string]interface{}
		return ret
	}
	return o.Command
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *SparseProcess) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetUser returns the User field value if set, zero value otherwise.
func (o *SparseProcess) GetUser() string {
	if o == nil || isNil(o.User) {
		var ret string
		return ret
	}
	return *o.User
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseProcess) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SparseProcess) GetStatus() ProcessStatus {
	if o == nil || isNil(o.Status) {
		var ret ProcessStatus
		return ret
	}
	return *o.Status
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseProcess) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseProcess) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetStartedDate returns the StartedDate field value if set, zero value otherwise.
func (o *SparseProcess) GetStartedDate() time.Time {
	if o == nil || isNil(o.StartedDate) {
		var ret time.Time
		return ret
	}
	return *o.StartedDate
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *SparseProcess) GetType() string {
	if o == nil || isNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetIdentifier returns the Identifier field value if set, zero value otherwise.
func (o *SparseProcess) GetIdentifier() string {
	if o == nil || isNil(o.Identifier) {
		var ret string
		return ret
	}
	return *o.Identifier
}

// GetAction returns the Action field value if set, zero value otherwise.
func (o *SparseProcess) GetAction() string {
	if o == nil || isNil(o.Action) {
		var ret string
		return ret
	}
	return *o.Action
}

// GetResumeTypes returns the ResumeTypes field value if set, zero value otherwise.
func (o *SparseProcess) GetResumeTypes() []ResumeType {
	if o == nil || isNil(o.ResumeTypes) {
		var ret []ResumeType
		return ret
	}
	return o.ResumeTypes
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *SparseProcess) GetBillables() []ProcessBillable {
	if o == nil || isNil(o.Billables) {
		var ret []ProcessBillable
		return ret
	}
	return o.Billables
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *SparseProcess) GetError() SrsDetails {
	if o == nil || isNil(o.Error) {
		var ret SrsDetails
		return ret
	}
	return *o.Error
}

// GetStatusDetail returns the StatusDetail field value if set, zero value otherwise.
func (o *SparseProcess) GetStatusDetail() string {
	if o == nil || isNil(o.StatusDetail) {
		var ret string
		return ret
	}
	return *o.StatusDetail
}

// GetCommandType returns the CommandType field value if set, zero value otherwise.
func (o *SparseProcess) GetCommandType() string {
	if o == nil || isNil(o.CommandType) {
		var ret string
		return ret
	}
	return *o.CommandType
}

func (o SparseProcess) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseProcess) toMap() (map[string]interface{}, error) {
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
	if !isNil(o.Command) {
		toSerialize["command"] = o.Command
	}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	if !isNil(o.User) {
		toSerialize["user"] = o.User
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.StartedDate) {
		toSerialize["startedDate"] = o.StartedDate
	}
	if !isNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	if !isNil(o.Identifier) {
		toSerialize["identifier"] = o.Identifier
	}
	if !isNil(o.Action) {
		toSerialize["action"] = o.Action
	}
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
	if !isNil(o.CommandType) {
		toSerialize["commandType"] = o.CommandType
	}
	return toSerialize, nil
}
