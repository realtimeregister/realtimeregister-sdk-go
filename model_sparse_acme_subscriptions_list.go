// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseACMESubscriptionsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: ACMESubscriptionsList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full ACMESubscriptionsList and its guarantees back.
type SparseACMESubscriptionsList struct {
	Pagination Pagination `json:"pagination"`
	// The ACME subscriptions matching the request
	Entities []SparseACMESubscription `json:"entities"`
}

type _SparseAcmeSubscriptionsList SparseACMESubscriptionsList

// NewSparseACMESubscriptionsList returns a SparseACMESubscriptionsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseACMESubscriptionsList(pagination Pagination, entities []SparseACMESubscription) *SparseACMESubscriptionsList {
	this := SparseACMESubscriptionsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseACMESubscriptionsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseACMESubscriptionsList) GetEntities() []SparseACMESubscription {
	if o == nil {
		var ret []SparseACMESubscription
		return ret
	}

	return o.Entities
}

func (o SparseACMESubscriptionsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseACMESubscriptionsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseACMESubscriptionsList) UnmarshalJSON(data []byte) (err error) {
	varSparseAcmeSubscriptionsList := _SparseAcmeSubscriptionsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseAcmeSubscriptionsList)

	if err != nil {
		return err
	}

	*o = SparseACMESubscriptionsList(varSparseAcmeSubscriptionsList)
	if o.Entities == nil {
		o.Entities = []SparseACMESubscription{}
	}

	return err
}
