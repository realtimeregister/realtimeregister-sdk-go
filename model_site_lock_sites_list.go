// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SiteLockSitesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type SiteLockSitesList struct {
	Pagination Pagination `json:"pagination"`
	// The SiteLock sites matching the request
	Entities []SiteLockSite `json:"entities"`
}

type _SiteLockSitesList SiteLockSitesList

// NewSiteLockSitesList returns a SiteLockSitesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockSitesList(pagination Pagination, entities []SiteLockSite) *SiteLockSitesList {
	this := SiteLockSitesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SiteLockSitesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SiteLockSitesList) GetEntities() []SiteLockSite {
	if o == nil {
		var ret []SiteLockSite
		return ret
	}

	return o.Entities
}

func (o SiteLockSitesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockSitesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SiteLockSitesList) UnmarshalJSON(data []byte) (err error) {
	varSiteLockSitesList := _SiteLockSitesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSiteLockSitesList)

	if err != nil {
		return err
	}

	*o = SiteLockSitesList(varSiteLockSitesList)
	if o.Entities == nil {
		o.Entities = []SiteLockSite{}
	}

	return err
}
