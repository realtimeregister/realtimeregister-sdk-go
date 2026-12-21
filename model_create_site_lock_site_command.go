// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateSiteLockSiteCommand Command to create a SiteLock site.
type CreateSiteLockSiteCommand struct {
	// The username of the account the site belongs to
	Account string `json:"account"`
	// The SiteLock plan for the site
	Plan string `json:"plan"`
}

type _CreateSiteLockSiteCommand CreateSiteLockSiteCommand

// NewCreateSiteLockSiteCommand returns a CreateSiteLockSiteCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateSiteLockSiteCommand(account string, plan string) *CreateSiteLockSiteCommand {
	this := CreateSiteLockSiteCommand{}
	this.Account = account
	this.Plan = plan
	return &this
}

// GetAccount returns the Account field value
func (o *CreateSiteLockSiteCommand) GetAccount() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Account
}

// SetAccount sets field value
func (o *CreateSiteLockSiteCommand) SetAccount(v string) {
	o.Account = v
}

// GetPlan returns the Plan field value
func (o *CreateSiteLockSiteCommand) GetPlan() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Plan
}

// SetPlan sets field value
func (o *CreateSiteLockSiteCommand) SetPlan(v string) {
	o.Plan = v
}

func (o CreateSiteLockSiteCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateSiteLockSiteCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["account"] = o.Account
	toSerialize["plan"] = o.Plan
	return toSerialize, nil
}

func (o *CreateSiteLockSiteCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateSiteLockSiteCommand := _CreateSiteLockSiteCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateSiteLockSiteCommand)

	if err != nil {
		return err
	}

	*o = CreateSiteLockSiteCommand(varCreateSiteLockSiteCommand)

	return err
}
