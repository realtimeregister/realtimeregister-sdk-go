// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// ACMESubscriptionsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type ACMESubscriptionsList struct {
	Pagination Pagination `json:"pagination"`
	// The ACME subscriptions matching the request
	Entities []ACMESubscription `json:"entities"`
}

type _AcmeSubscriptionsList ACMESubscriptionsList

// NewACMESubscriptionsList returns a ACMESubscriptionsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewACMESubscriptionsList(pagination Pagination, entities []ACMESubscription) *ACMESubscriptionsList {
	this := ACMESubscriptionsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *ACMESubscriptionsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *ACMESubscriptionsList) GetEntities() []ACMESubscription {
	if o == nil {
		var ret []ACMESubscription
		return ret
	}

	return o.Entities
}

func (o ACMESubscriptionsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ACMESubscriptionsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *ACMESubscriptionsList) UnmarshalJSON(data []byte) (err error) {
	varAcmeSubscriptionsList := _AcmeSubscriptionsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varAcmeSubscriptionsList)

	if err != nil {
		return err
	}

	*o = ACMESubscriptionsList(varAcmeSubscriptionsList)
	if o.Entities == nil {
		o.Entities = []ACMESubscription{}
	}

	return err
}
