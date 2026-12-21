// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateNotificationRuleCommandMethod is a model of the api.
type CreateNotificationRuleCommandMethod struct {
	Method     NotificationRuleMethod `json:"method"`
	Recipients []string               `json:"recipients,omitempty"`
	WebhookURL *string                `json:"webhookUrl,omitempty"`
}

type _CreateNotificationRuleCommandMethod CreateNotificationRuleCommandMethod

// NewCreateNotificationRuleCommandMethod returns a CreateNotificationRuleCommandMethod with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateNotificationRuleCommandMethod(method NotificationRuleMethod) *CreateNotificationRuleCommandMethod {
	this := CreateNotificationRuleCommandMethod{}
	this.Method = method
	return &this
}

// GetMethod returns the Method field value
func (o *CreateNotificationRuleCommandMethod) GetMethod() NotificationRuleMethod {
	if o == nil {
		var ret NotificationRuleMethod
		return ret
	}

	return o.Method
}

// GetRecipients returns the Recipients field value if set, zero value otherwise.
func (o *CreateNotificationRuleCommandMethod) GetRecipients() []string {
	if o == nil || isNil(o.Recipients) {
		var ret []string
		return ret
	}
	return o.Recipients
}

// GetWebhookURL returns the WebhookURL field value if set, zero value otherwise.
func (o *CreateNotificationRuleCommandMethod) GetWebhookURL() string {
	if o == nil || isNil(o.WebhookURL) {
		var ret string
		return ret
	}
	return *o.WebhookURL
}

func (o CreateNotificationRuleCommandMethod) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateNotificationRuleCommandMethod) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["method"] = o.Method
	if !isNil(o.Recipients) {
		toSerialize["recipients"] = o.Recipients
	}
	if !isNil(o.WebhookURL) {
		toSerialize["webhookUrl"] = o.WebhookURL
	}
	return toSerialize, nil
}

func (o *CreateNotificationRuleCommandMethod) UnmarshalJSON(data []byte) (err error) {
	varCreateNotificationRuleCommandMethod := _CreateNotificationRuleCommandMethod{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateNotificationRuleCommandMethod)

	if err != nil {
		return err
	}

	*o = CreateNotificationRuleCommandMethod(varCreateNotificationRuleCommandMethod)

	return err
}
