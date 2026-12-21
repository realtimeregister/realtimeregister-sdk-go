// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateBrandCommand Command to create a brand.
type CreateBrandCommand struct {
	// The name of the organization
	Organization string `json:"organization"`
	// The address lines
	AddressLine []string `json:"addressLine"`
	// The postal code
	PostalCode string `json:"postalCode"`
	// The city
	City string `json:"city"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country string `json:"country"`
	// The email address of the brand
	Email string `json:"email"`
	// The contact email address shown to end users
	ContactEmail *string `json:"contactEmail,omitempty"`
	// The reply-to email address used in brand emails
	ReplyToEmail *string `json:"replyToEmail,omitempty"`
	// The contact url shown to end users
	ContactURL *string `json:"contactUrl,omitempty"`
	// The website url of the brand
	URL *string `json:"url,omitempty"`
	// The telephone number
	Voice string `json:"voice"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The handle of the contact used for privacy protection
	PrivacyContact *string `json:"privacyContact,omitempty"`
	// The locale used for the brand templates
	Locale *string `json:"locale,omitempty"`
	// The handle of the contact used for abuse reports
	AbuseContact *string `json:"abuseContact,omitempty"`
	// Whether or not optional terms are hidden in the brand templates
	HideOptionalTerms *bool `json:"hideOptionalTerms,omitempty"`
}

type _CreateBrandCommand CreateBrandCommand

// NewCreateBrandCommand returns a CreateBrandCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateBrandCommand(organization string, addressLine []string, postalCode string, city string, country string, email string, voice string) *CreateBrandCommand {
	this := CreateBrandCommand{}
	this.Organization = organization
	this.AddressLine = addressLine
	this.PostalCode = postalCode
	this.City = city
	this.Country = country
	this.Email = email
	this.Voice = voice
	return &this
}

// GetOrganization returns the Organization field value
func (o *CreateBrandCommand) GetOrganization() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Organization
}

// SetOrganization sets field value
func (o *CreateBrandCommand) SetOrganization(v string) {
	o.Organization = v
}

// GetAddressLine returns the AddressLine field value
func (o *CreateBrandCommand) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.AddressLine
}

// SetAddressLine sets field value
func (o *CreateBrandCommand) SetAddressLine(v []string) {
	o.AddressLine = v
}

// GetPostalCode returns the PostalCode field value
func (o *CreateBrandCommand) GetPostalCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PostalCode
}

// SetPostalCode sets field value
func (o *CreateBrandCommand) SetPostalCode(v string) {
	o.PostalCode = v
}

// GetCity returns the City field value
func (o *CreateBrandCommand) GetCity() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.City
}

// SetCity sets field value
func (o *CreateBrandCommand) SetCity(v string) {
	o.City = v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// SetState sets the State field.
func (o *CreateBrandCommand) SetState(v string) {
	o.State = &v
}

// GetCountry returns the Country field value
func (o *CreateBrandCommand) GetCountry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Country
}

// SetCountry sets field value
func (o *CreateBrandCommand) SetCountry(v string) {
	o.Country = v
}

// GetEmail returns the Email field value
func (o *CreateBrandCommand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// SetEmail sets field value
func (o *CreateBrandCommand) SetEmail(v string) {
	o.Email = v
}

// GetContactEmail returns the ContactEmail field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetContactEmail() string {
	if o == nil || isNil(o.ContactEmail) {
		var ret string
		return ret
	}
	return *o.ContactEmail
}

// SetContactEmail sets the ContactEmail field.
func (o *CreateBrandCommand) SetContactEmail(v string) {
	o.ContactEmail = &v
}

// GetReplyToEmail returns the ReplyToEmail field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetReplyToEmail() string {
	if o == nil || isNil(o.ReplyToEmail) {
		var ret string
		return ret
	}
	return *o.ReplyToEmail
}

// SetReplyToEmail sets the ReplyToEmail field.
func (o *CreateBrandCommand) SetReplyToEmail(v string) {
	o.ReplyToEmail = &v
}

// GetContactURL returns the ContactURL field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetContactURL() string {
	if o == nil || isNil(o.ContactURL) {
		var ret string
		return ret
	}
	return *o.ContactURL
}

// SetContactURL sets the ContactURL field.
func (o *CreateBrandCommand) SetContactURL(v string) {
	o.ContactURL = &v
}

// GetURL returns the URL field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetURL() string {
	if o == nil || isNil(o.URL) {
		var ret string
		return ret
	}
	return *o.URL
}

// SetURL sets the URL field.
func (o *CreateBrandCommand) SetURL(v string) {
	o.URL = &v
}

// GetVoice returns the Voice field value
func (o *CreateBrandCommand) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// SetVoice sets field value
func (o *CreateBrandCommand) SetVoice(v string) {
	o.Voice = v
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// SetFax sets the Fax field.
func (o *CreateBrandCommand) SetFax(v string) {
	o.Fax = &v
}

// GetPrivacyContact returns the PrivacyContact field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetPrivacyContact() string {
	if o == nil || isNil(o.PrivacyContact) {
		var ret string
		return ret
	}
	return *o.PrivacyContact
}

// SetPrivacyContact sets the PrivacyContact field.
func (o *CreateBrandCommand) SetPrivacyContact(v string) {
	o.PrivacyContact = &v
}

// GetLocale returns the Locale field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetLocale() string {
	if o == nil || isNil(o.Locale) {
		var ret string
		return ret
	}
	return *o.Locale
}

// SetLocale sets the Locale field.
func (o *CreateBrandCommand) SetLocale(v string) {
	o.Locale = &v
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// SetAbuseContact sets the AbuseContact field.
func (o *CreateBrandCommand) SetAbuseContact(v string) {
	o.AbuseContact = &v
}

// GetHideOptionalTerms returns the HideOptionalTerms field value if set, zero value otherwise.
func (o *CreateBrandCommand) GetHideOptionalTerms() bool {
	if o == nil || isNil(o.HideOptionalTerms) {
		var ret bool
		return ret
	}
	return *o.HideOptionalTerms
}

// SetHideOptionalTerms sets the HideOptionalTerms field.
func (o *CreateBrandCommand) SetHideOptionalTerms(v bool) {
	o.HideOptionalTerms = &v
}

func (o CreateBrandCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateBrandCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["organization"] = o.Organization
	toSerialize["addressLine"] = o.AddressLine
	toSerialize["postalCode"] = o.PostalCode
	toSerialize["city"] = o.City
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	toSerialize["country"] = o.Country
	toSerialize["email"] = o.Email
	if !isNil(o.ContactEmail) {
		toSerialize["contactEmail"] = o.ContactEmail
	}
	if !isNil(o.ReplyToEmail) {
		toSerialize["replyToEmail"] = o.ReplyToEmail
	}
	if !isNil(o.ContactURL) {
		toSerialize["contactUrl"] = o.ContactURL
	}
	if !isNil(o.URL) {
		toSerialize["url"] = o.URL
	}
	toSerialize["voice"] = o.Voice
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.PrivacyContact) {
		toSerialize["privacyContact"] = o.PrivacyContact
	}
	if !isNil(o.Locale) {
		toSerialize["locale"] = o.Locale
	}
	if !isNil(o.AbuseContact) {
		toSerialize["abuseContact"] = o.AbuseContact
	}
	if !isNil(o.HideOptionalTerms) {
		toSerialize["hideOptionalTerms"] = o.HideOptionalTerms
	}
	return toSerialize, nil
}

func (o *CreateBrandCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateBrandCommand := _CreateBrandCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateBrandCommand)

	if err != nil {
		return err
	}

	*o = CreateBrandCommand(varCreateBrandCommand)

	return err
}
