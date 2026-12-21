// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateSiteLockSiteCommand Command to update a SiteLock site.
type UpdateSiteLockSiteCommand struct {
	// The SiteLock plan for the site
	Plan *string `json:"plan,omitempty"`
	// The username of the account to move the site to
	Account *string `json:"account,omitempty"`
}

// NewUpdateSiteLockSiteCommand returns a UpdateSiteLockSiteCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateSiteLockSiteCommand() *UpdateSiteLockSiteCommand {
	this := UpdateSiteLockSiteCommand{}
	return &this
}

// GetPlan returns the Plan field value if set, zero value otherwise.
func (o *UpdateSiteLockSiteCommand) GetPlan() string {
	if o == nil || isNil(o.Plan) {
		var ret string
		return ret
	}
	return *o.Plan
}

// SetPlan sets the Plan field.
func (o *UpdateSiteLockSiteCommand) SetPlan(v string) {
	o.Plan = &v
}

// GetAccount returns the Account field value if set, zero value otherwise.
func (o *UpdateSiteLockSiteCommand) GetAccount() string {
	if o == nil || isNil(o.Account) {
		var ret string
		return ret
	}
	return *o.Account
}

// SetAccount sets the Account field.
func (o *UpdateSiteLockSiteCommand) SetAccount(v string) {
	o.Account = &v
}

func (o UpdateSiteLockSiteCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateSiteLockSiteCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Plan) {
		toSerialize["plan"] = o.Plan
	}
	if !isNil(o.Account) {
		toSerialize["account"] = o.Account
	}
	return toSerialize, nil
}
