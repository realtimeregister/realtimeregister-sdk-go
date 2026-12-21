// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// DecodeCSRCommand A Certificate Signing Request to decode
type DecodeCSRCommand struct {
	// A valid Certificate Signing Request
	CSR string `json:"csr"`
}

type _DecodeCsrCommand DecodeCSRCommand

// NewDecodeCSRCommand returns a DecodeCSRCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewDecodeCSRCommand(csr string) *DecodeCSRCommand {
	this := DecodeCSRCommand{}
	this.CSR = csr
	return &this
}

// GetCSR returns the CSR field value
func (o *DecodeCSRCommand) GetCSR() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.CSR
}

// SetCSR sets field value
func (o *DecodeCSRCommand) SetCSR(v string) {
	o.CSR = v
}

func (o DecodeCSRCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o DecodeCSRCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["csr"] = o.CSR
	return toSerialize, nil
}

func (o *DecodeCSRCommand) UnmarshalJSON(data []byte) (err error) {
	varDecodeCsrCommand := _DecodeCsrCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varDecodeCsrCommand)

	if err != nil {
		return err
	}

	*o = DecodeCSRCommand(varDecodeCsrCommand)

	return err
}
