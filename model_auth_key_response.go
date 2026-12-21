// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// AuthKeyResponse An authentication key for immediate certificate issuance.
type AuthKeyResponse struct {
	AuthKey  *string    `json:"authKey,omitempty"`
	Validity *time.Time `json:"validity,omitempty"`
}

// NewAuthKeyResponse returns a AuthKeyResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAuthKeyResponse() *AuthKeyResponse {
	this := AuthKeyResponse{}
	return &this
}

// GetAuthKey returns the AuthKey field value if set, zero value otherwise.
func (o *AuthKeyResponse) GetAuthKey() string {
	if o == nil || isNil(o.AuthKey) {
		var ret string
		return ret
	}
	return *o.AuthKey
}

// GetValidity returns the Validity field value if set, zero value otherwise.
func (o *AuthKeyResponse) GetValidity() time.Time {
	if o == nil || isNil(o.Validity) {
		var ret time.Time
		return ret
	}
	return *o.Validity
}

func (o AuthKeyResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AuthKeyResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.AuthKey) {
		toSerialize["authKey"] = o.AuthKey
	}
	if !isNil(o.Validity) {
		toSerialize["validity"] = o.Validity
	}
	return toSerialize, nil
}
