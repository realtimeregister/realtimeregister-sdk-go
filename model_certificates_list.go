// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CertificatesList The response follows the generic listing response format, each item in the entities element is in the response format of the get request
type CertificatesList struct {
	Pagination Pagination `json:"pagination"`
	// The certificates matching the request
	Entities []Certificate `json:"entities"`
}

type _CertificatesList CertificatesList

// NewCertificatesList returns a CertificatesList with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCertificatesList(pagination Pagination, entities []Certificate) *CertificatesList {
	this := CertificatesList{}
	this.Pagination = pagination
	this.Entities = entities
	return &this
}

// GetPagination returns the Pagination field value
func (o *CertificatesList) GetPagination() Pagination {
	if o == nil {
		var ret Pagination
		return ret
	}

	return o.Pagination
}

// GetEntities returns the Entities field value
func (o *CertificatesList) GetEntities() []Certificate {
	if o == nil {
		var ret []Certificate
		return ret
	}

	return o.Entities
}

func (o CertificatesList) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CertificatesList) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["pagination"] = o.Pagination
	toSerialize["entities"] = o.Entities
	return toSerialize, nil
}

func (o *CertificatesList) UnmarshalJSON(data []byte) (err error) {
	varCertificatesList := _CertificatesList{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCertificatesList)

	if err != nil {
		return err
	}

	*o = CertificatesList(varCertificatesList)
	if o.Entities == nil {
		o.Entities = []Certificate{}
	}

	return err
}
