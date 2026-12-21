// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// TransferDomainResponse Response returned when transferring a domain.
type TransferDomainResponse struct {
	// The domain name
	DomainName string `json:"domainName"`
	// The expiry date of the domain name
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The date the transfer was initiated
	RequestedDate time.Time `json:"requestedDate"`
	// The date the current status will expire
	ActionDate *time.Time `json:"actionDate,omitempty"`
	// The name of the new registrar, only available if this is an outgoing transfer
	Registrar *string `json:"registrar,omitempty"`
	// The type of transfer:
	//   * `IN` - Transfer to your account
	//   * `OUT` - Transfer away from your account
	Type string `json:"type"`
	// The log messages recorded during the transfer
	Log []ProcessLog `json:"log,omitempty"`
	// The process ID of the transfer
	ProcessID int64 `json:"processId"`
	// The status of the transfer:
	//   * `pendingfoa` - Transfer is pending approval from authorized contact
	//   * `pendingvalidation` - Transfer is pending registrant validation
	//   * `pending` - Transfer is pending at the registry
	//   * `approved` - Transfer has been approved by authorized contact
	//   * `cancelled` - Transfer has been cancelled by customer
	//   * `rejected` - Transfer has been rejected by registry or registrant
	//   * `failed` - Transfer has failed
	//   * `completed` - Transfer is completed
	Status string `json:"status"`
}

type _TransferDomainResponse TransferDomainResponse

// NewTransferDomainResponse returns a TransferDomainResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewTransferDomainResponse(domainName string, requestedDate time.Time, type_ string, processID int64, status string) *TransferDomainResponse {
	this := TransferDomainResponse{}
	this.DomainName = domainName
	this.RequestedDate = requestedDate
	this.Type = type_
	this.ProcessID = processID
	this.Status = status
	return &this
}

// GetDomainName returns the DomainName field value
func (o *TransferDomainResponse) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *TransferDomainResponse) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetRequestedDate returns the RequestedDate field value
func (o *TransferDomainResponse) GetRequestedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.RequestedDate
}

// GetActionDate returns the ActionDate field value if set, zero value otherwise.
func (o *TransferDomainResponse) GetActionDate() time.Time {
	if o == nil || isNil(o.ActionDate) {
		var ret time.Time
		return ret
	}
	return *o.ActionDate
}

// GetRegistrar returns the Registrar field value if set, zero value otherwise.
func (o *TransferDomainResponse) GetRegistrar() string {
	if o == nil || isNil(o.Registrar) {
		var ret string
		return ret
	}
	return *o.Registrar
}

// GetType returns the Type field value
func (o *TransferDomainResponse) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

// GetLog returns the Log field value if set, zero value otherwise.
func (o *TransferDomainResponse) GetLog() []ProcessLog {
	if o == nil || isNil(o.Log) {
		var ret []ProcessLog
		return ret
	}
	return o.Log
}

// GetProcessID returns the ProcessID field value
func (o *TransferDomainResponse) GetProcessID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ProcessID
}

// GetStatus returns the Status field value
func (o *TransferDomainResponse) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

func (o TransferDomainResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o TransferDomainResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["domainName"] = o.DomainName
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	toSerialize["requestedDate"] = o.RequestedDate
	if !isNil(o.ActionDate) {
		toSerialize["actionDate"] = o.ActionDate
	}
	if !isNil(o.Registrar) {
		toSerialize["registrar"] = o.Registrar
	}
	toSerialize["type"] = o.Type
	if !isNil(o.Log) {
		toSerialize["log"] = o.Log
	}
	toSerialize["processId"] = o.ProcessID
	toSerialize["status"] = o.Status
	return toSerialize, nil
}

func (o *TransferDomainResponse) UnmarshalJSON(data []byte) (err error) {
	varTransferDomainResponse := _TransferDomainResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varTransferDomainResponse)

	if err != nil {
		return err
	}

	*o = TransferDomainResponse(varTransferDomainResponse)

	return err
}
