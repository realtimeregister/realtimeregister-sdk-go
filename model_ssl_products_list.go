// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SSLProductsList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type SSLProductsList struct {
	Pagination Pagination `json:"pagination"`
	// The SSL products matching the request
	Entities []SSLProduct `json:"entities"`
}

type _SslProductsList SSLProductsList

// NewSSLProductsList returns a SSLProductsList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLProductsList(pagination Pagination, entities []SSLProduct) *SSLProductsList {
	this := SSLProductsList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *SSLProductsList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *SSLProductsList) GetEntities() []SSLProduct {
	if o == nil {
		var ret []SSLProduct
		return ret
	}

	return o.Entities
}

func (o SSLProductsList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLProductsList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *SSLProductsList) UnmarshalJSON(data []byte) (err error) {
	varSslProductsList := _SslProductsList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSslProductsList)

	if err != nil {
		return err
	}

	*o = SSLProductsList(varSslProductsList)
	if o.Entities == nil {
		o.Entities = []SSLProduct{}
	}

	return err
}
