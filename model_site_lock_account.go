// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SiteLockAccount A SiteLock account
type SiteLockAccount struct {
	// The date the account was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the account was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The customer the account belongs to
	Customer string `json:"customer"`
	// The brand the account belongs to, absent on some older accounts
	Brand *string `json:"brand,omitempty"`
	// The username of the account
	Username string `json:"username"`
	// The sites of the account
	Sites []SiteLockSite `json:"sites,omitempty"`
}

type _SiteLockAccount SiteLockAccount

// NewSiteLockAccount returns a SiteLockAccount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockAccount(createdDate time.Time, customer string, username string) *SiteLockAccount {
	this := SiteLockAccount{}
	this.CreatedDate = createdDate
	this.Customer = customer
	this.Username = username
	return &this
}

// GetCreatedDate returns the CreatedDate field value
func (o *SiteLockAccount) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SiteLockAccount) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetCustomer returns the Customer field value
func (o *SiteLockAccount) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SiteLockAccount) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetUsername returns the Username field value
func (o *SiteLockAccount) GetUsername() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Username
}

// GetSites returns the Sites field value if set, zero value otherwise.
func (o *SiteLockAccount) GetSites() []SiteLockSite {
	if o == nil || isNil(o.Sites) {
		var ret []SiteLockSite
		return ret
	}
	return o.Sites
}

func (o SiteLockAccount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockAccount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["customer"] = o.Customer
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	toSerialize["username"] = o.Username
	if !isNil(o.Sites) {
		toSerialize["sites"] = o.Sites
	}
	return toSerialize, nil
}

func (o *SiteLockAccount) UnmarshalJSON(data []byte) (err error) {
	varSiteLockAccount := _SiteLockAccount{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSiteLockAccount)

	if err != nil {
		return err
	}

	*o = SiteLockAccount(varSiteLockAccount)

	return err
}
