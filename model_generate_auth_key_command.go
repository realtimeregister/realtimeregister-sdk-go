// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// GenerateAuthKeyCommand Request to generate an auth key
type GenerateAuthKeyCommand struct {
	// A valid Certificate Signing Request
	CSR string `json:"csr"`
	// The SSL product identifier
	Product string `json:"product"`
}

type _GenerateAuthKeyCommand GenerateAuthKeyCommand

// NewGenerateAuthKeyCommand returns a GenerateAuthKeyCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewGenerateAuthKeyCommand(csr string, product string) *GenerateAuthKeyCommand {
	this := GenerateAuthKeyCommand{}
	this.CSR = csr
	this.Product = product
	return &this
}

// GetCSR returns the CSR field value
func (o *GenerateAuthKeyCommand) GetCSR() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CSR
}

// SetCSR sets field value
func (o *GenerateAuthKeyCommand) SetCSR(v string) {
	o.CSR = v
}

// GetProduct returns the Product field value
func (o *GenerateAuthKeyCommand) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// SetProduct sets field value
func (o *GenerateAuthKeyCommand) SetProduct(v string) {
	o.Product = v
}

func (o GenerateAuthKeyCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o GenerateAuthKeyCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["csr"] = o.CSR
	toSerialize["product"] = o.Product
	return toSerialize, nil
}

func (o *GenerateAuthKeyCommand) UnmarshalJSON(data []byte) (err error) {
	varGenerateAuthKeyCommand := _GenerateAuthKeyCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varGenerateAuthKeyCommand)

	if err != nil {
		return err
	}

	*o = GenerateAuthKeyCommand(varGenerateAuthKeyCommand)

	return err
}
