// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// AbuseDomainNotificationIndicator An abuse indicator found for a domain
type AbuseDomainNotificationIndicator struct {
	// The category of the abuse
	Category string `json:"category"`
	// A URL with the details of the abuse
	Details *string `json:"details,omitempty"`
	// The name of the feed that reported the abuse
	Feed string `json:"feed"`
	// The indicator, for example the URL that was flagged
	Indicator string `json:"indicator"`
	// The risk level
	Risk string `json:"risk"`
	// The type of the indicator
	Type string `json:"type"`
}

type _AbuseDomainNotificationIndicator AbuseDomainNotificationIndicator

// NewAbuseDomainNotificationIndicator returns a AbuseDomainNotificationIndicator with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAbuseDomainNotificationIndicator(category string, feed string, indicator string, risk string, type_ string) *AbuseDomainNotificationIndicator {
	this := AbuseDomainNotificationIndicator{}
	this.Category = category
	this.Feed = feed
	this.Indicator = indicator
	this.Risk = risk
	this.Type = type_
	return &this
}

// GetCategory returns the Category field value
func (o *AbuseDomainNotificationIndicator) GetCategory() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Category
}

// GetDetails returns the Details field value if set, zero value otherwise.
func (o *AbuseDomainNotificationIndicator) GetDetails() string {
	if o == nil || isNil(o.Details) {
		var ret string
		return ret
	}
	return *o.Details
}

// GetFeed returns the Feed field value
func (o *AbuseDomainNotificationIndicator) GetFeed() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Feed
}

// GetIndicator returns the Indicator field value
func (o *AbuseDomainNotificationIndicator) GetIndicator() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Indicator
}

// GetRisk returns the Risk field value
func (o *AbuseDomainNotificationIndicator) GetRisk() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Risk
}

// GetType returns the Type field value
func (o *AbuseDomainNotificationIndicator) GetType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Type
}

func (o AbuseDomainNotificationIndicator) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AbuseDomainNotificationIndicator) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["category"] = o.Category
	if !isNil(o.Details) {
		toSerialize["details"] = o.Details
	}
	toSerialize["feed"] = o.Feed
	toSerialize["indicator"] = o.Indicator
	toSerialize["risk"] = o.Risk
	toSerialize["type"] = o.Type
	return toSerialize, nil
}

func (o *AbuseDomainNotificationIndicator) UnmarshalJSON(data []byte) (err error) {
	varAbuseDomainNotificationIndicator := _AbuseDomainNotificationIndicator{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varAbuseDomainNotificationIndicator)

	if err != nil {
		return err
	}

	*o = AbuseDomainNotificationIndicator(varAbuseDomainNotificationIndicator)

	return err
}
