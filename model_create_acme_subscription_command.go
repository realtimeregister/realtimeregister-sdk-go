// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateACMESubscriptionCommand Command to create an ACME subscription.
type CreateACMESubscriptionCommand struct {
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
	// The product defines the type of certificate to create
	Product string `json:"product"`
	// The validity period of the subscription in months
	Period int32 `json:"period"`
	// The customer handle
	Customer *string `json:"customer,omitempty"`
}

type _CreateACMESubscriptionCommand CreateACMESubscriptionCommand

// NewCreateACMESubscriptionCommand returns a CreateACMESubscriptionCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateACMESubscriptionCommand(product string, period int32) *CreateACMESubscriptionCommand {
	this := CreateACMESubscriptionCommand{}
	this.Product = product
	this.Period = period
	return &this
}

// GetBillables returns the Billables field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetBillables() []CommandBillable {
	if o == nil || isNil(o.Billables) {
		var ret []CommandBillable
		return ret
	}
	return o.Billables
}

// SetBillables sets the Billables field.
func (o *CreateACMESubscriptionCommand) SetBillables(v []CommandBillable) {
	o.Billables = v
}

// GetDomainNames returns the DomainNames field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetDomainNames() []string {
	if o == nil || isNil(o.DomainNames) {
		var ret []string
		return ret
	}
	return o.DomainNames
}

// SetDomainNames sets the DomainNames field.
func (o *CreateACMESubscriptionCommand) SetDomainNames(v []string) {
	o.DomainNames = v
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// SetOrganization sets the Organization field.
func (o *CreateACMESubscriptionCommand) SetOrganization(v string) {
	o.Organization = &v
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// SetCountry sets the Country field.
func (o *CreateACMESubscriptionCommand) SetCountry(v string) {
	o.Country = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *CreateACMESubscriptionCommand) SetState(v string) {
	o.State = &v
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetAddress() string {
	if o == nil || isNil(o.Address) {
		var ret string
		return ret
	}
	return *o.Address
}

// SetAddress sets the Address field.
func (o *CreateACMESubscriptionCommand) SetAddress(v string) {
	o.Address = &v
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// SetPostalCode sets the PostalCode field.
func (o *CreateACMESubscriptionCommand) SetPostalCode(v string) {
	o.PostalCode = &v
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// SetCity sets the City field.
func (o *CreateACMESubscriptionCommand) SetCity(v string) {
	o.City = &v
}

// GetApprover returns the Approver field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetApprover() CertificateApprover {
	if o == nil || isNil(o.Approver) {
		var ret CertificateApprover
		return ret
	}
	return *o.Approver
}

// SetApprover sets the Approver field.
func (o *CreateACMESubscriptionCommand) SetApprover(v CertificateApprover) {
	o.Approver = &v
}

// GetAutoRenew returns the AutoRenew field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetAutoRenew() bool {
	if o == nil || isNil(o.AutoRenew) {
		var ret bool
		return ret
	}
	return *o.AutoRenew
}

// SetAutoRenew sets the AutoRenew field.
func (o *CreateACMESubscriptionCommand) SetAutoRenew(v bool) {
	o.AutoRenew = &v
}

// GetProduct returns the Product field value
func (o *CreateACMESubscriptionCommand) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// SetProduct sets field value
func (o *CreateACMESubscriptionCommand) SetProduct(v string) {
	o.Product = v
}

// GetPeriod returns the Period field value
func (o *CreateACMESubscriptionCommand) GetPeriod() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Period
}

// SetPeriod sets field value
func (o *CreateACMESubscriptionCommand) SetPeriod(v int32) {
	o.Period = v
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *CreateACMESubscriptionCommand) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// SetCustomer sets the Customer field.
func (o *CreateACMESubscriptionCommand) SetCustomer(v string) {
	o.Customer = &v
}

func (o CreateACMESubscriptionCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateACMESubscriptionCommand) toMap() (map[string]interface{}, error) {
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
	toSerialize["product"] = o.Product
	toSerialize["period"] = o.Period
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	return toSerialize, nil
}

func (o *CreateACMESubscriptionCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateACMESubscriptionCommand := _CreateACMESubscriptionCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateACMESubscriptionCommand)

	if err != nil {
		return err
	}

	*o = CreateACMESubscriptionCommand(varCreateACMESubscriptionCommand)

	return err
}
