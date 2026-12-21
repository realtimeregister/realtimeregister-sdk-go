// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// WarningResponse The result of a request that can succeed with a warning
type WarningResponse struct {
	// The warning the request succeeded with, absent when there is none
	Warning *string `json:"warning,omitempty"`
}

// NewWarningResponse returns a WarningResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewWarningResponse() *WarningResponse {
	this := WarningResponse{}
	return &this
}

// GetWarning returns the Warning field value if set, zero value otherwise.
func (o *WarningResponse) GetWarning() string {
	if o == nil || isNil(o.Warning) {
		var ret string
		return ret
	}
	return *o.Warning
}

func (o WarningResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o WarningResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Warning) {
		toSerialize["warning"] = o.Warning
	}
	return toSerialize, nil
}
