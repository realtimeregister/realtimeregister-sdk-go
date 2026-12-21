// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateACMESubscriptionCommand Command to update an ACME subscription.
type UpdateACMESubscriptionCommand struct {
	// Acknowledgment of billables for this request
	Billables []CommandBillable `json:"billables,omitempty"`
	// The domain names to include in the subscription
	DomainNames []string `json:"domainNames,omitempty"`
	// The organization, see requiredFields/optionalFields in the SSL product metadata for supported usage
	Organization *string `json:"organization,omitempty"`
	// The ISO 3166-1 alpha-2 country code, see requiredFields/optionalFields in the SSL product metadata for supported usage
	Country *string `json:"country,omitempty"`
	// The state, see requiredFields/optionalFields in the SSL product metadata for supported usage
	State *string `json:"state,omitempty"`
	// The address, see requiredFields/optionalFields in the SSL product metadata for supported usage
	Address *string `json:"address,omitempty"`
	// The postal code, see requiredFields/optionalFields in the SSL product metadata for supported usage
	PostalCode *string `json:"postalCode,omitempty"`
	// The city, see requiredFields/optionalFields in the SSL product metadata for supported usage
	City *string `json:"city,omitempty"`
	// The approver of the ACME subscription, see requiredFields/optionalFields in the SSL product metadata for usage
	Approver *CertificateApprover `json:"approver,omitempty"`
	// Automatically renew the subscription
	AutoRenew *bool `json:"autoRenew,omitempty"`
	// The validity period to use for auto renewal of the subscription in months
	Period *int32 `json:"period,omitempty"`
}

// NewUpdateACMESubscriptionCommand returns a UpdateACMESubscriptionCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateACMESubscriptionCommand() *UpdateACMESubscriptionCommand {
	this := UpdateACMESubscriptionCommand{}
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *UpdateACMESubscriptionCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetDomainNames returns the DomainNames field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetDomainNames() []string {
	if o == nil || isNil(o.DomainNames) {
		var ret []string
		return ret
	}
	return o.DomainNames
}

// SetDomainNames sets the DomainNames field.
func (o *UpdateACMESubscriptionCommand) SetDomainNames(v []string) {
	o.DomainNames = v
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// SetOrganization sets the Organization field.
func (o *UpdateACMESubscriptionCommand) SetOrganization(v string) {
	o.Organization = &v
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// SetCountry sets the Country field.
func (o *UpdateACMESubscriptionCommand) SetCountry(v string) {
	o.Country = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *UpdateACMESubscriptionCommand) SetState(v string) {
	o.State = &v
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetAddress() string {
	if o == nil || isNil(o.Address) {
		var ret string
		return ret
	}
	return *o.Address
}

// SetAddress sets the Address field.
func (o *UpdateACMESubscriptionCommand) SetAddress(v string) {
	o.Address = &v
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// SetPostalCode sets the PostalCode field.
func (o *UpdateACMESubscriptionCommand) SetPostalCode(v string) {
	o.PostalCode = &v
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// SetCity sets the City field.
func (o *UpdateACMESubscriptionCommand) SetCity(v string) {
	o.City = &v
}

// GetApprover returns the Approver field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetApprover() CertificateApprover {
	if o == nil || isNil(o.Approver) {
		var ret CertificateApprover
		return ret
	}
	return *o.Approver
}

// SetApprover sets the Approver field.
func (o *UpdateACMESubscriptionCommand) SetApprover(v CertificateApprover) {
	o.Approver = &v
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// SetAutoRenew sets the AutoRenew field.
func (o *UpdateACMESubscriptionCommand) SetAutoRenew(v bool) {
	o.AutoRenew = &v
}

// GetPeriod returns the Period field value if set, zero value otherwise.
func (o *UpdateACMESubscriptionCommand) GetPeriod() int32 {
	if o == nil || isNil(o.Period) {
		var ret int32
		return ret
	}
	return *o.Period
}

// SetPeriod sets the Period field.
func (o *UpdateACMESubscriptionCommand) SetPeriod(v int32) {
	o.Period = &v
}

func (o UpdateACMESubscriptionCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateACMESubscriptionCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Billables) {
		toSerialize["billables"] = o.Billables
	}
	if !isNil(o.DomainNames) {
		toSerialize["domainNames"] = o.DomainNames
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Address) {
		toSerialize["address"] = o.Address
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.Approver) {
		toSerialize["approver"] = o.Approver
	}
	if !isNil(o.AutoRenew) {
		toSerialize["autoRenew"] = o.AutoRenew
	}
	if !isNil(o.Period) {
		toSerialize["period"] = o.Period
	}
	return toSerialize, nil
}
