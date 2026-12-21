// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// HostAddress An IP address of a host.
type HostAddress struct {
	// Version of the IP protocol
	IPVersion IPVersion `json:"ipVersion"`
	// The IP Address
	Address string `json:"address"`
}

type _HostAddress HostAddress

// NewHostAddress returns a HostAddress with the properties the api requires, and no
// other: a property left unset is not sent.
func NewHostAddress(ipVersion IPVersion, address string) *HostAddress {
	this := HostAddress{}
	this.IPVersion = ipVersion
	this.Address = address
	return &this
}

// GetIPVersion returns the IPVersion field value
func (o *HostAddress) GetIPVersion() IPVersion {
	if o == nil {
		var ret IPVersion
		return ret
	}

	return o.IPVersion
}

// SetIPVersion sets field value
func (o *HostAddress) SetIPVersion(v IPVersion) {
	o.IPVersion = v
}

// GetAddress returns the Address field value
func (o *HostAddress) GetAddress() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Address
}

// SetAddress sets field value
func (o *HostAddress) SetAddress(v string) {
	o.Address = v
}

func (o HostAddress) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o HostAddress) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["ipVersion"] = o.IPVersion
	toSerialize["address"] = o.Address
	return toSerialize, nil
}

func (o *HostAddress) UnmarshalJSON(data []byte) (err error) {
	varHostAddress := _HostAddress{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varHostAddress)

	if err != nil {
		return err
	}

	*o = HostAddress(varHostAddress)

	return err
}
