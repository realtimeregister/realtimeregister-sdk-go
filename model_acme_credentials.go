// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ACMECredentials The ACME external account binding credentials
type ACMECredentials struct {
	// The ID of the subscription, only returned when the subscription is created
	ID *int64 `json:"id,omitempty"`
	// The ACME directory URL
	DirectoryURL string `json:"directoryUrl"`
	// Key identifier for the external account binding. Securely store this credential, it is only returned in this call.
	AccountKey string `json:"accountKey"`
	// HMAC key for the external account binding. Securely store this credential, it is only returned in this call.
	HmacKey string `json:"hmacKey"`
}

type _AcmeCredentials ACMECredentials

// NewACMECredentials returns a ACMECredentials with the properties the api requires, and no
// other: a property left unset is not sent.
func NewACMECredentials(directoryURL string, accountKey string, hmacKey string) *ACMECredentials {
	this := ACMECredentials{}
	this.DirectoryURL = directoryURL
	this.AccountKey = accountKey
	this.HmacKey = hmacKey
	return &this
}

// GetID returns the ID field value if set, zero value otherwise.
func (o *ACMECredentials) GetID() int64 {
	if o == nil || isNil(o.ID) {
		var ret int64
		return ret
	}
	return *o.ID
}

// GetDirectoryURL returns the DirectoryURL field value
func (o *ACMECredentials) GetDirectoryURL() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.DirectoryURL
}

// GetAccountKey returns the AccountKey field value
func (o *ACMECredentials) GetAccountKey() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.AccountKey
}

// GetHmacKey returns the HmacKey field value
func (o *ACMECredentials) GetHmacKey() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.HmacKey
}

func (o ACMECredentials) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ACMECredentials) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.ID) {
		toSerialize["id"] = o.ID
	}
	toSerialize["directoryUrl"] = o.DirectoryURL
	toSerialize["accountKey"] = o.AccountKey
	toSerialize["hmacKey"] = o.HmacKey
	return toSerialize, nil
}

func (o *ACMECredentials) UnmarshalJSON(data []byte) (err error) {
	varAcmeCredentials := _AcmeCredentials{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varAcmeCredentials)

	if err != nil {
		return err
	}

	*o = ACMECredentials(varAcmeCredentials)

	return err
}
