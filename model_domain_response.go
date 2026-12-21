// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// DomainResponse A domain and its registration details, as returned by the API.
type DomainResponse struct {
	// The domain name
	DomainName string `json:"domainName"`
	// The expiry date of the domain name
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
}

type _DomainResponse DomainResponse

// NewDomainResponse returns a DomainResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDomainResponse(domainName string) *DomainResponse {
	this := DomainResponse{}
	this.DomainName = domainName
	return &this
}

// GetDomainName returns the DomainName field value
func (o *DomainResponse) GetDomainName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DomainName
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *DomainResponse) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

func (o DomainResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DomainResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["domainName"] = o.DomainName
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	return toSerialize, nil
}

func (o *DomainResponse) UnmarshalJSON(data []byte) (err error) {
	varDomainResponse := _DomainResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDomainResponse)

	if err != nil {
		return err
	}

	*o = DomainResponse(varDomainResponse)

	return err
}
