// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// WebhookSettings The settings for webhook notifications
type WebhookSettings struct {
	// Whether an HMAC key has been generated
	HmacKey bool `json:"hmacKey"`
	// The username for authenticating webhook requests
	Username *string `json:"username,omitempty"`
	// The password for authenticating webhook requests
	Password *string `json:"password,omitempty"`
}

type _WebhookSettings WebhookSettings

// NewWebhookSettings returns a WebhookSettings with the properties the api requires, and no
// other: a property left unset is not sent.
func NewWebhookSettings(hmacKey bool) *WebhookSettings {
	this := WebhookSettings{}
	this.HmacKey = hmacKey
	return &this
}

// GetHmacKey returns the HmacKey field value
func (o *WebhookSettings) GetHmacKey() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.HmacKey
}

// GetUsername returns the Username field value if set, zero value otherwise.
func (o *WebhookSettings) GetUsername() string {
	if o == nil || isNil(o.Username) {
		var ret string
		return ret
	}
	return *o.Username
}

// GetPassword returns the Password field value if set, zero value otherwise.
func (o *WebhookSettings) GetPassword() string {
	if o == nil || isNil(o.Password) {
		var ret string
		return ret
	}
	return *o.Password
}

func (o WebhookSettings) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o WebhookSettings) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["hmacKey"] = o.HmacKey
	if !isNil(o.Username) {
		toSerialize["username"] = o.Username
	}
	if !isNil(o.Password) {
		toSerialize["password"] = o.Password
	}
	return toSerialize, nil
}

func (o *WebhookSettings) UnmarshalJSON(data []byte) (err error) {
	varWebhookSettings := _WebhookSettings{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varWebhookSettings)

	if err != nil {
		return err
	}

	*o = WebhookSettings(varWebhookSettings)

	return err
}
