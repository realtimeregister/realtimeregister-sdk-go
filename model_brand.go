// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// Brand A brand
type Brand struct {
	// The customer handle
	Customer string `json:"customer"`
	// The brand handle
	Handle string `json:"handle"`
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
	// The date the brand was created
	CreatedDate time.Time `json:"createdDate"`
	// The date the brand was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The locale used for the brand templates
	Locale string `json:"locale"`
	// The handle of the contact used for abuse reports
	AbuseContact *string `json:"abuseContact,omitempty"`
	// Whether or not optional terms are hidden in the brand templates
	HideOptionalTerms bool `json:"hideOptionalTerms"`
	// The date the SPF record of the brand email domain became invalid
	SPFInvalidSince *time.Time `json:"spfInvalidSince,omitempty"`
	// The date the DKIM record of the brand email domain became invalid
	DKIMInvalidSince *time.Time `json:"dkimInvalidSince,omitempty"`
	// The date the brand email domain was first seen without an MX, A or AAAA record
	MissingMailRecordSince *time.Time `json:"missingMailRecordSince,omitempty"`
	// The DKIM selector of the brand email domain
	DKIMSelector *string `json:"dkimSelector,omitempty"`
}

type _Brand Brand

// NewBrand returns a Brand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBrand(customer string, handle string, organization string, addressLine []string, postalCode string, city string, country string, email string, voice string, createdDate time.Time, locale string, hideOptionalTerms bool) *Brand {
	this := Brand{}
	this.Customer = customer
	this.Handle = handle
	this.Organization = organization
	this.AddressLine = addressLine
	this.PostalCode = postalCode
	this.City = city
	this.Country = country
	this.Email = email
	this.Voice = voice
	this.CreatedDate = createdDate
	this.Locale = locale
	this.HideOptionalTerms = hideOptionalTerms
	return &this
}

// GetCustomer returns the Customer field value
func (o *Brand) GetCustomer() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Customer
}

// GetHandle returns the Handle field value
func (o *Brand) GetHandle() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Handle
}

// GetOrganization returns the Organization field value
func (o *Brand) GetOrganization() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Organization
}

// GetAddressLine returns the AddressLine field value
func (o *Brand) GetAddressLine() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value
func (o *Brand) GetPostalCode() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.PostalCode
}

// GetCity returns the City field value
func (o *Brand) GetCity() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *Brand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value
func (o *Brand) GetCountry() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Country
}

// GetEmail returns the Email field value
func (o *Brand) GetEmail() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Email
}

// GetContactEmail returns the ContactEmail field value if set, zero value otherwise.
func (o *Brand) GetContactEmail() string {
	if o == nil || isNil(o.ContactEmail) {
		var ret string
		return ret
	}
	return *o.ContactEmail
}

// GetReplyToEmail returns the ReplyToEmail field value if set, zero value otherwise.
func (o *Brand) GetReplyToEmail() string {
	if o == nil || isNil(o.ReplyToEmail) {
		var ret string
		return ret
	}
	return *o.ReplyToEmail
}

// GetContactURL returns the ContactURL field value if set, zero value otherwise.
func (o *Brand) GetContactURL() string {
	if o == nil || isNil(o.ContactURL) {
		var ret string
		return ret
	}
	return *o.ContactURL
}

// GetURL returns the URL field value if set, zero value otherwise.
func (o *Brand) GetURL() string {
	if o == nil || isNil(o.URL) {
		var ret string
		return ret
	}
	return *o.URL
}

// GetVoice returns the Voice field value
func (o *Brand) GetVoice() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *Brand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetPrivacyContact returns the PrivacyContact field value if set, zero value otherwise.
func (o *Brand) GetPrivacyContact() string {
	if o == nil || isNil(o.PrivacyContact) {
		var ret string
		return ret
	}
	return *o.PrivacyContact
}

// GetCreatedDate returns the CreatedDate field value
func (o *Brand) GetCreatedDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *Brand) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetLocale returns the Locale field value
func (o *Brand) GetLocale() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Locale
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *Brand) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// GetHideOptionalTerms returns the HideOptionalTerms field value
func (o *Brand) GetHideOptionalTerms() bool {
	if o == nil {
		var ret bool
		return ret
	}

	return o.HideOptionalTerms
}

// GetSPFInvalidSince returns the SPFInvalidSince field value if set, zero value otherwise.
func (o *Brand) GetSPFInvalidSince() time.Time {
	if o == nil || isNil(o.SPFInvalidSince) {
		var ret time.Time
		return ret
	}
	return *o.SPFInvalidSince
}

// GetDKIMInvalidSince returns the DKIMInvalidSince field value if set, zero value otherwise.
func (o *Brand) GetDKIMInvalidSince() time.Time {
	if o == nil || isNil(o.DKIMInvalidSince) {
		var ret time.Time
		return ret
	}
	return *o.DKIMInvalidSince
}

// GetMissingMailRecordSince returns the MissingMailRecordSince field value if set, zero value otherwise.
func (o *Brand) GetMissingMailRecordSince() time.Time {
	if o == nil || isNil(o.MissingMailRecordSince) {
		var ret time.Time
		return ret
	}
	return *o.MissingMailRecordSince
}

// GetDKIMSelector returns the DKIMSelector field value if set, zero value otherwise.
func (o *Brand) GetDKIMSelector() string {
	if o == nil || isNil(o.DKIMSelector) {
		var ret string
		return ret
	}
	return *o.DKIMSelector
}

func (o Brand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o Brand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["customer"] = o.Customer
	toSerialize["handle"] = o.Handle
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
	toSerialize["createdDate"] = o.CreatedDate
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
	}
	toSerialize["locale"] = o.Locale
	if !isNil(o.AbuseContact) {
		toSerialize["abuseContact"] = o.AbuseContact
	}
	toSerialize["hideOptionalTerms"] = o.HideOptionalTerms
	if !isNil(o.SPFInvalidSince) {
		toSerialize["spfInvalidSince"] = o.SPFInvalidSince
	}
	if !isNil(o.DKIMInvalidSince) {
		toSerialize["dkimInvalidSince"] = o.DKIMInvalidSince
	}
	if !isNil(o.MissingMailRecordSince) {
		toSerialize["missingMailRecordSince"] = o.MissingMailRecordSince
	}
	if !isNil(o.DKIMSelector) {
		toSerialize["dkimSelector"] = o.DKIMSelector
	}
	return toSerialize, nil
}

func (o *Brand) UnmarshalJSON(data []byte) (err error) {
	varBrand := _Brand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varBrand)

	if err != nil {
		return err
	}

	*o = Brand(varBrand)

	return err
}
