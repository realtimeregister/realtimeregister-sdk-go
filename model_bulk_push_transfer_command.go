// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// BulkPushTransferCommand The command of a customer bulkPushTransfer process.
type BulkPushTransferCommand struct {
	Customer      string              `json:"customer"`
	FromCustomer  string              `json:"fromCustomer"`
	Prefix        *string             `json:"prefix,omitempty"`
	BrandHandling BulkPushBrandOption `json:"brandHandling"`
	BrandToUse    *string             `json:"brandToUse,omitempty"`
	DomainNames   []string            `json:"domainNames"`
}

type _BulkPushTransferCommand BulkPushTransferCommand

// NewBulkPushTransferCommand returns a BulkPushTransferCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBulkPushTransferCommand(customer string, fromCustomer string, brandHandling BulkPushBrandOption, domainNames []string) *BulkPushTransferCommand {
	this := BulkPushTransferCommand{}
	this.Customer = customer
	this.FromCustomer = fromCustomer
	this.BrandHandling = brandHandling
	this.DomainNames = domainNames
	return &this
}

// GetCustomer returns the Customer field value
func (o *BulkPushTransferCommand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetFromCustomer returns the FromCustomer field value
func (o *BulkPushTransferCommand) GetFromCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.FromCustomer
}

// GetPrefix returns the Prefix field value if set, zero value otherwise.
func (o *BulkPushTransferCommand) GetPrefix() string {
	if o == nil || isNil(o.Prefix) {
		var ret string
		return ret
	}
	return *o.Prefix
}

// GetBrandHandling returns the BrandHandling field value
func (o *BulkPushTransferCommand) GetBrandHandling() BulkPushBrandOption {
	if o == nil {
		var ret BulkPushBrandOption
		return ret
	}

	return o.BrandHandling
}

// GetBrandToUse returns the BrandToUse field value if set, zero value otherwise.
func (o *BulkPushTransferCommand) GetBrandToUse() string {
	if o == nil || isNil(o.BrandToUse) {
		var ret string
		return ret
	}
	return *o.BrandToUse
}

// GetDomainNames returns the DomainNames field value
func (o *BulkPushTransferCommand) GetDomainNames() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.DomainNames
}

func (o BulkPushTransferCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BulkPushTransferCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["fromCustomer"] = o.FromCustomer
	if !isNil(o.Prefix) {
		toSerialize["prefix"] = o.Prefix
	}
	toSerialize["brandHandling"] = o.BrandHandling
	if !isNil(o.BrandToUse) {
		toSerialize["brandToUse"] = o.BrandToUse
	}
	toSerialize["domainNames"] = o.DomainNames
	return toSerialize, nil
}

func (o *BulkPushTransferCommand) UnmarshalJSON(data []byte) (err error) {
	varBulkPushTransferCommand := _BulkPushTransferCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varBulkPushTransferCommand)

	if err != nil {
		return err
	}

	*o = BulkPushTransferCommand(varBulkPushTransferCommand)

	return err
}
