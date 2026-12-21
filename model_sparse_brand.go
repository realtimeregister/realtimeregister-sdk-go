// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"time"
)

// SparseBrand A brand
//
// The shape a `fields` selection answers with: Brand with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full Brand and its guarantees back.
type SparseBrand struct {
	// The customer handle
	Customer *string `json:"customer,omitempty"`
	// The brand handle
	Handle *string `json:"handle,omitempty"`
	// The name of the organization
	Organization *string `json:"organization,omitempty"`
	// The address lines
	AddressLine []string `json:"addressLine,omitempty"`
	// The postal code
	PostalCode *string `json:"postalCode,omitempty"`
	// The city
	City *string `json:"city,omitempty"`
	// The state or province
	State *string `json:"state,omitempty"`
	// The ISO 3166-1 alpha-2 country code
	Country *string `json:"country,omitempty"`
	// The email address of the brand
	Email *string `json:"email,omitempty"`
	// The contact email address shown to end users
	ContactEmail *string `json:"contactEmail,omitempty"`
	// The reply-to email address used in brand emails
	ReplyToEmail *string `json:"replyToEmail,omitempty"`
	// The contact url shown to end users
	ContactURL *string `json:"contactUrl,omitempty"`
	// The website url of the brand
	URL *string `json:"url,omitempty"`
	// The telephone number
	Voice *string `json:"voice,omitempty"`
	// The fax number
	Fax *string `json:"fax,omitempty"`
	// The handle of the contact used for privacy protection
	PrivacyContact *string `json:"privacyContact,omitempty"`
	// The date the brand was created
	CreatedDate *time.Time `json:"createdDate,omitempty"`
	// The date the brand was last updated
	UpdatedDate *time.Time `json:"updatedDate,omitempty"`
	// The locale used for the brand templates
	Locale *string `json:"locale,omitempty"`
	// The handle of the contact used for abuse reports
	AbuseContact *string `json:"abuseContact,omitempty"`
	// Whether or not optional terms are hidden in the brand templates
	HideOptionalTerms *bool `json:"hideOptionalTerms,omitempty"`
	// The date the SPF record of the brand email domain became invalid
	SPFInvalidSince *time.Time `json:"spfInvalidSince,omitempty"`
	// The date the DKIM record of the brand email domain became invalid
	DKIMInvalidSince *time.Time `json:"dkimInvalidSince,omitempty"`
	// The date the brand email domain was first seen without an MX, A or AAAA record
	MissingMailRecordSince *time.Time `json:"missingMailRecordSince,omitempty"`
	// The DKIM selector of the brand email domain
	DKIMSelector *string `json:"dkimSelector,omitempty"`
}

// NewSparseBrand returns a SparseBrand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseBrand() *SparseBrand {
	this := SparseBrand{}
	return &this
}

// GetCustomer returns the Customer field value if set, zero value otherwise.
func (o *SparseBrand) GetCustomer() string {
	if o == nil || isNil(o.Customer) {
		var ret string
		return ret
	}
	return *o.Customer
}

// GetHandle returns the Handle field value if set, zero value otherwise.
func (o *SparseBrand) GetHandle() string {
	if o == nil || isNil(o.Handle) {
		var ret string
		return ret
	}
	return *o.Handle
}

// GetOrganization returns the Organization field value if set, zero value otherwise.
func (o *SparseBrand) GetOrganization() string {
	if o == nil || isNil(o.Organization) {
		var ret string
		return ret
	}
	return *o.Organization
}

// GetAddressLine returns the AddressLine field value if set, zero value otherwise.
func (o *SparseBrand) GetAddressLine() []string {
	if o == nil || isNil(o.AddressLine) {
		var ret []string
		return ret
	}
	return o.AddressLine
}

// GetPostalCode returns the PostalCode field value if set, zero value otherwise.
func (o *SparseBrand) GetPostalCode() string {
	if o == nil || isNil(o.PostalCode) {
		var ret string
		return ret
	}
	return *o.PostalCode
}

// GetCity returns the City field value if set, zero value otherwise.
func (o *SparseBrand) GetCity() string {
	if o == nil || isNil(o.City) {
		var ret string
		return ret
	}
	return *o.City
}

// GetState returns the State field value if set, zero value otherwise.
func (o *SparseBrand) GetState() string {
	if o == nil || isNil(o.State) {
		var ret string
		return ret
	}
	return *o.State
}

// GetCountry returns the Country field value if set, zero value otherwise.
func (o *SparseBrand) GetCountry() string {
	if o == nil || isNil(o.Country) {
		var ret string
		return ret
	}
	return *o.Country
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *SparseBrand) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetContactEmail returns the ContactEmail field value if set, zero value otherwise.
func (o *SparseBrand) GetContactEmail() string {
	if o == nil || isNil(o.ContactEmail) {
		var ret string
		return ret
	}
	return *o.ContactEmail
}

// GetReplyToEmail returns the ReplyToEmail field value if set, zero value otherwise.
func (o *SparseBrand) GetReplyToEmail() string {
	if o == nil || isNil(o.ReplyToEmail) {
		var ret string
		return ret
	}
	return *o.ReplyToEmail
}

// GetContactURL returns the ContactURL field value if set, zero value otherwise.
func (o *SparseBrand) GetContactURL() string {
	if o == nil || isNil(o.ContactURL) {
		var ret string
		return ret
	}
	return *o.ContactURL
}

// GetURL returns the URL field value if set, zero value otherwise.
func (o *SparseBrand) GetURL() string {
	if o == nil || isNil(o.URL) {
		var ret string
		return ret
	}
	return *o.URL
}

// GetVoice returns the Voice field value if set, zero value otherwise.
func (o *SparseBrand) GetVoice() string {
	if o == nil || isNil(o.Voice) {
		var ret string
		return ret
	}
	return *o.Voice
}

// GetFax returns the Fax field value if set, zero value otherwise.
func (o *SparseBrand) GetFax() string {
	if o == nil || isNil(o.Fax) {
		var ret string
		return ret
	}
	return *o.Fax
}

// GetPrivacyContact returns the PrivacyContact field value if set, zero value otherwise.
func (o *SparseBrand) GetPrivacyContact() string {
	if o == nil || isNil(o.PrivacyContact) {
		var ret string
		return ret
	}
	return *o.PrivacyContact
}

// GetCreatedDate returns the CreatedDate field value if set, zero value otherwise.
func (o *SparseBrand) GetCreatedDate() time.Time {
	if o == nil || isNil(o.CreatedDate) {
		var ret time.Time
		return ret
	}
	return *o.CreatedDate
}

// GetUpdatedDate returns the UpdatedDate field value if set, zero value otherwise.
func (o *SparseBrand) GetUpdatedDate() time.Time {
	if o == nil || isNil(o.UpdatedDate) {
		var ret time.Time
		return ret
	}
	return *o.UpdatedDate
}

// GetLocale returns the Locale field value if set, zero value otherwise.
func (o *SparseBrand) GetLocale() string {
	if o == nil || isNil(o.Locale) {
		var ret string
		return ret
	}
	return *o.Locale
}

// GetAbuseContact returns the AbuseContact field value if set, zero value otherwise.
func (o *SparseBrand) GetAbuseContact() string {
	if o == nil || isNil(o.AbuseContact) {
		var ret string
		return ret
	}
	return *o.AbuseContact
}

// GetHideOptionalTerms returns the HideOptionalTerms field value if set, zero value otherwise.
func (o *SparseBrand) GetHideOptionalTerms() bool {
	if o == nil || isNil(o.HideOptionalTerms) {
		var ret bool
		return ret
	}
	return *o.HideOptionalTerms
}

// GetSPFInvalidSince returns the SPFInvalidSince field value if set, zero value otherwise.
func (o *SparseBrand) GetSPFInvalidSince() time.Time {
	if o == nil || isNil(o.SPFInvalidSince) {
		var ret time.Time
		return ret
	}
	return *o.SPFInvalidSince
}

// GetDKIMInvalidSince returns the DKIMInvalidSince field value if set, zero value otherwise.
func (o *SparseBrand) GetDKIMInvalidSince() time.Time {
	if o == nil || isNil(o.DKIMInvalidSince) {
		var ret time.Time
		return ret
	}
	return *o.DKIMInvalidSince
}

// GetMissingMailRecordSince returns the MissingMailRecordSince field value if set, zero value otherwise.
func (o *SparseBrand) GetMissingMailRecordSince() time.Time {
	if o == nil || isNil(o.MissingMailRecordSince) {
		var ret time.Time
		return ret
	}
	return *o.MissingMailRecordSince
}

// GetDKIMSelector returns the DKIMSelector field value if set, zero value otherwise.
func (o *SparseBrand) GetDKIMSelector() string {
	if o == nil || isNil(o.DKIMSelector) {
		var ret string
		return ret
	}
	return *o.DKIMSelector
}

func (o SparseBrand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseBrand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Customer) {
		toSerialize["customer"] = o.Customer
	}
	if !isNil(o.Handle) {
		toSerialize["handle"] = o.Handle
	}
	if !isNil(o.Organization) {
		toSerialize["organization"] = o.Organization
	}
	if !isNil(o.AddressLine) {
		toSerialize["addressLine"] = o.AddressLine
	}
	if !isNil(o.PostalCode) {
		toSerialize["postalCode"] = o.PostalCode
	}
	if !isNil(o.City) {
		toSerialize["city"] = o.City
	}
	if !isNil(o.State) {
		toSerialize["state"] = o.State
	}
	if !isNil(o.Country) {
		toSerialize["country"] = o.Country
	}
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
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
	if !isNil(o.Voice) {
		toSerialize["voice"] = o.Voice
	}
	if !isNil(o.Fax) {
		toSerialize["fax"] = o.Fax
	}
	if !isNil(o.PrivacyContact) {
		toSerialize["privacyContact"] = o.PrivacyContact
	}
	if !isNil(o.CreatedDate) {
		toSerialize["createdDate"] = o.CreatedDate
	}
	if !isNil(o.UpdatedDate) {
		toSerialize["updatedDate"] = o.UpdatedDate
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
