// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// CreateDomainResponse Response returned when creating a domain.
type CreateDomainResponse struct {
	// The domain name
	DomainName string `json:"domainName"`
	// The expiry date of the domain name
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The domain status
	Status []DomainStatus `json:"status,omitempty"`
}

type _CreateDomainResponse CreateDomainResponse

// NewCreateDomainResponse returns a CreateDomainResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateDomainResponse(domainName string) *CreateDomainResponse {
	this := CreateDomainResponse{}
	this.DomainName = domainName
	return &this
}

// GetDomainName returns the DomainName field value
func (o *CreateDomainResponse) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *CreateDomainResponse) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *CreateDomainResponse) GetStatus() []DomainStatus {
	if o == nil || isNil(o.Status) {
		var ret []DomainStatus
		return ret
	}
	return o.Status
}

func (o CreateDomainResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateDomainResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["domainName"] = o.DomainName
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	return toSerialize, nil
}

func (o *CreateDomainResponse) UnmarshalJSON(data []byte) (err error) {
	varCreateDomainResponse := _CreateDomainResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateDomainResponse)

	if err != nil {
		return err
	}

	*o = CreateDomainResponse(varCreateDomainResponse)

	return err
}
