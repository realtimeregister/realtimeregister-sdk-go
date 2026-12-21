// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SiteLockAddOn A SiteLock add-on product sold with a site.
type SiteLockAddOn struct {
	// The ID of the addOn
	ID int64 `json:"id"`
	// The date the addOn was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the addOn was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The product of the addOn
	Product string `json:"product"`
	// The date the addOn is renewed
	RenewalDate time.Time `json:"renewalDate"`
}

type _SiteLockAddOn SiteLockAddOn

// NewSiteLockAddOn returns a SiteLockAddOn with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockAddOn(iD int64, createdDate time.Time, product string, renewalDate time.Time) *SiteLockAddOn {
	this := SiteLockAddOn{}
	this.ID = iD
	this.CreatedDate = createdDate
	this.Product = product
	this.RenewalDate = renewalDate
	return &this
}

// GetID returns the ID field value
func (o *SiteLockAddOn) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetCreatedDate returns the CreatedDate field value
func (o *SiteLockAddOn) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SiteLockAddOn) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetProduct returns the Product field value
func (o *SiteLockAddOn) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetRenewalDate returns the RenewalDate field value
func (o *SiteLockAddOn) GetRenewalDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.RenewalDate
}

func (o SiteLockAddOn) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockAddOn) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["product"] = o.Product
	toSerialize["renewalDate"] = o.RenewalDate
	return toSerialize, nil
}

func (o *SiteLockAddOn) UnmarshalJSON(data []byte) (err error) {
	varSiteLockAddOn := _SiteLockAddOn{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSiteLockAddOn)

	if err != nil {
		return err
	}

	*o = SiteLockAddOn(varSiteLockAddOn)

	return err
}
