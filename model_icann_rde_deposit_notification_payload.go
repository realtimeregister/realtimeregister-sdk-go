// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// ICANNRDEDepositNotificationPayload The payload of an ICANNRDEDepositNotification
type ICANNRDEDepositNotificationPayload struct {
	NotificationPayload
	// The Java exception the deposit failed with, as serialised, including its stack trace
	Error map[string]interface{} `json:"error,omitempty"`
	// The status of the deposit
	Status *string `json:"status,omitempty"`
	// The IANA ID of the registrar
	IANAID *int32 `json:"ianaId,omitempty"`
	// The start of the deposit
	StartDate *time.Time `json:"startDate,omitempty"`
	// The end of the deposit
	EndDate *time.Time `json:"endDate,omitempty"`
	// The number of domains in the deposit, by TLD
	DomainCountPerTLD map[string]int32 `json:"domainCountPerTld,omitempty"`
	// The highest domain ID in the deposit
	MaxDomainID *int64 `json:"maxDomainId,omitempty"`
	// Whether the deposit is incremental
	Incremental *bool `json:"incremental,omitempty"`
	// The files of the deposit: their size in bytes, by file name
	Files map[string]int64 `json:"files,omitempty"`
	// The number of domains in the deposit
	DomainCount *int32 `json:"domainCount,omitempty"`
	// The number of contacts in the deposit
	ContactCount *int32 `json:"contactCount,omitempty"`
}

// NewICANNRDEDepositNotificationPayload returns a ICANNRDEDepositNotificationPayload with the properties the api requires, and no
// other: a property left unset is not sent.
func NewICANNRDEDepositNotificationPayload() *ICANNRDEDepositNotificationPayload {
	this := ICANNRDEDepositNotificationPayload{}
	return &this
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetError() map[string]interface{} {
	if o == nil || isNil(o.Error) {
		var ret map[string]interface{}
		return ret
	}
	return o.Error
}

// SetError sets the Error field.
func (o *ICANNRDEDepositNotificationPayload) SetError(v map[string]interface{}) {
	o.Error = v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetStatus() string {
	if o == nil || isNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// SetStatus sets the Status field.
func (o *ICANNRDEDepositNotificationPayload) SetStatus(v string) {
	o.Status = &v
}

// GetIANAID returns the IANAID field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetIANAID() int32 {
	if o == nil || isNil(o.IANAID) {
		var ret int32
		return ret
	}
	return *o.IANAID
}

// SetIANAID sets the IANAID field.
func (o *ICANNRDEDepositNotificationPayload) SetIANAID(v int32) {
	o.IANAID = &v
}

// GetStartDate returns the StartDate field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetStartDate() time.Time {
	if o == nil || isNil(o.StartDate) {
		var ret time.Time
		return ret
	}
	return *o.StartDate
}

// SetStartDate sets the StartDate field.
func (o *ICANNRDEDepositNotificationPayload) SetStartDate(v time.Time) {
	o.StartDate = &v
}

// GetEndDate returns the EndDate field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetEndDate() time.Time {
	if o == nil || isNil(o.EndDate) {
		var ret time.Time
		return ret
	}
	return *o.EndDate
}

// SetEndDate sets the EndDate field.
func (o *ICANNRDEDepositNotificationPayload) SetEndDate(v time.Time) {
	o.EndDate = &v
}

// GetDomainCountPerTLD returns the DomainCountPerTLD field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetDomainCountPerTLD() map[string]int32 {
	if o == nil || isNil(o.DomainCountPerTLD) {
		var ret map[string]int32
		return ret
	}
	return o.DomainCountPerTLD
}

// SetDomainCountPerTLD sets the DomainCountPerTLD field.
func (o *ICANNRDEDepositNotificationPayload) SetDomainCountPerTLD(v map[string]int32) {
	o.DomainCountPerTLD = v
}

// GetMaxDomainID returns the MaxDomainID field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetMaxDomainID() int64 {
	if o == nil || isNil(o.MaxDomainID) {
		var ret int64
		return ret
	}
	return *o.MaxDomainID
}

// SetMaxDomainID sets the MaxDomainID field.
func (o *ICANNRDEDepositNotificationPayload) SetMaxDomainID(v int64) {
	o.MaxDomainID = &v
}

// GetIncremental returns the Incremental field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetIncremental() bool {
	if o == nil || isNil(o.Incremental) {
		var ret bool
		return ret
	}
	return *o.Incremental
}

// SetIncremental sets the Incremental field.
func (o *ICANNRDEDepositNotificationPayload) SetIncremental(v bool) {
	o.Incremental = &v
}

// GetFiles returns the Files field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetFiles() map[string]int64 {
	if o == nil || isNil(o.Files) {
		var ret map[string]int64
		return ret
	}
	return o.Files
}

// SetFiles sets the Files field.
func (o *ICANNRDEDepositNotificationPayload) SetFiles(v map[string]int64) {
	o.Files = v
}

// GetDomainCount returns the DomainCount field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetDomainCount() int32 {
	if o == nil || isNil(o.DomainCount) {
		var ret int32
		return ret
	}
	return *o.DomainCount
}

// SetDomainCount sets the DomainCount field.
func (o *ICANNRDEDepositNotificationPayload) SetDomainCount(v int32) {
	o.DomainCount = &v
}

// GetContactCount returns the ContactCount field value if set, zero value otherwise.
func (o *ICANNRDEDepositNotificationPayload) GetContactCount() int32 {
	if o == nil || isNil(o.ContactCount) {
		var ret int32
		return ret
	}
	return *o.ContactCount
}

// SetContactCount sets the ContactCount field.
func (o *ICANNRDEDepositNotificationPayload) SetContactCount(v int32) {
	o.ContactCount = &v
}

func (o ICANNRDEDepositNotificationPayload) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ICANNRDEDepositNotificationPayload) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotificationPayload, errNotificationPayload := json.Marshal(o.NotificationPayload)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	errNotificationPayload = json.Unmarshal([]byte(serializedNotificationPayload), &toSerialize)
	if errNotificationPayload != nil {
		return map[string]interface{}{}, errNotificationPayload
	}
	if !isNil(o.Error) {
		toSerialize["error"] = o.Error
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.IANAID) {
		toSerialize["ianaId"] = o.IANAID
	}
	if !isNil(o.StartDate) {
		toSerialize["startDate"] = o.StartDate
	}
	if !isNil(o.EndDate) {
		toSerialize["endDate"] = o.EndDate
	}
	if !isNil(o.DomainCountPerTLD) {
		toSerialize["domainCountPerTld"] = o.DomainCountPerTLD
	}
	if !isNil(o.MaxDomainID) {
		toSerialize["maxDomainId"] = o.MaxDomainID
	}
	if !isNil(o.Incremental) {
		toSerialize["incremental"] = o.Incremental
	}
	if !isNil(o.Files) {
		toSerialize["files"] = o.Files
	}
	if !isNil(o.DomainCount) {
		toSerialize["domainCount"] = o.DomainCount
	}
	if !isNil(o.ContactCount) {
		toSerialize["contactCount"] = o.ContactCount
	}
	return toSerialize, nil
}
