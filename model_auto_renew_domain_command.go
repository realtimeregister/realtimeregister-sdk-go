// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// AutoRenewDomainCommand The command of a domain autoRenew process.
type AutoRenewDomainCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
}

// NewAutoRenewDomainCommand returns a AutoRenewDomainCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewAutoRenewDomainCommand() *AutoRenewDomainCommand {
	this := AutoRenewDomainCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *AutoRenewDomainCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

func (o AutoRenewDomainCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o AutoRenewDomainCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	return toSerialize, nil
}
