// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SparseSiteLockSitesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
//
// The shape a `fields` selection answers with: SiteLockSitesList with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full SiteLockSitesList and its guarantees back.
type SparseSiteLockSitesList struct {
	Pagination Pagination `json:"pagination"`
	// The SiteLock sites matching the request
	Entities []SparseSiteLockSite `json:"entities"`
}

type _SparseSiteLockSitesList SparseSiteLockSitesList

// NewSparseSiteLockSitesList returns a SparseSiteLockSitesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseSiteLockSitesList(pagination Pagination, entities []SparseSiteLockSite) *SparseSiteLockSitesList {
	this := SparseSiteLockSitesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SparseSiteLockSitesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SparseSiteLockSitesList) GetEntities() []SparseSiteLockSite {
	if o == nil {
		var ret []SparseSiteLockSite
		return ret
	}

	return o.Entities
}

func (o SparseSiteLockSitesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseSiteLockSitesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SparseSiteLockSitesList) UnmarshalJSON(data []byte) (err error) {
	varSparseSiteLockSitesList := _SparseSiteLockSitesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSparseSiteLockSitesList)

	if err != nil {
		return err
	}

	*o = SparseSiteLockSitesList(varSparseSiteLockSitesList)
	if o.Entities == nil {
		o.Entities = []SparseSiteLockSite{}
	}

	return err
}
