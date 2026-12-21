// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseSiteLockAccount A SiteLock account
//
// The shape a `fields` selection answers with: SiteLockAccount with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full SiteLockAccount and its guarantees back.
type SparseSiteLockAccount struct {
	// The date the account was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the account was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The customer the account belongs to
	Customer *string `json:"customer,omitempty"`
	// The brand the account belongs to, absent on some older accounts
	Brand *string `json:"brand,omitempty"`
	// The username of the account
	Username *string `json:"username,omitempty"`
	// The sites of the account
	Sites []SparseSiteLockSite `json:"sites,omitempty"`
}

// NewSparseSiteLockAccount returns a SparseSiteLockAccount with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseSiteLockAccount() *SparseSiteLockAccount {
	this := SparseSiteLockAccount{}
	return &this
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseSiteLockAccount) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseSiteLockAccount) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseSiteLockAccount) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SparseSiteLockAccount) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetUsername returns the Username field value if set, zero value otherwise.
func (o *SparseSiteLockAccount) GetUsername() string {
	if o == nil || isNil(o.Username) {
		var ret string
		return ret
	}
	return *o.Username
}

// GetSites returns the Sites field value if set, zero value otherwise.
func (o *SparseSiteLockAccount) GetSites() []SparseSiteLockSite {
	if o == nil || isNil(o.Sites) {
		var ret []SparseSiteLockSite
		return ret
	}
	return o.Sites
}

func (o SparseSiteLockAccount) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseSiteLockAccount) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.Username) {
		toSerialize["username"] = o.Username
	}
	if !isNil(o.Sites) {
		toSerialize["sites"] = o.Sites
	}
	return toSerialize, nil
}
