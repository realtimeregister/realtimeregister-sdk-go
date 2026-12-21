// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// SSLCertificateNotification A notification about an SSL certificate
type SSLCertificateNotification struct {
	Notification
	// The provider of the certificate
	Provider *string `json:"provider,omitempty"`
	// The validation type of the certificate
	ValidationType SSLValidationType `json:"validationType"`
	// The product of the certificate
	Product string `json:"product"`
	// The ID of the certificate at the provider
	ProviderID string `json:"providerId"`
	// The end of the validity period of the certificate
	ExpiryDate *time.Time `json:"expiryDate,omitempty"`
	// The ID of the certificate
	CertificateID *int64 `json:"certificateId,omitempty"`
}

type _SslCertificateNotification SSLCertificateNotification

// NewSSLCertificateNotification returns a SSLCertificateNotification with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLCertificateNotification(validationType SSLValidationType, product string, providerID string, iD int64, fireDate time.Time, message string, eventType string, notificationType string, isAsync bool) *SSLCertificateNotification {
	this := SSLCertificateNotification{}
	this.ID = iD
	this.FireDate = fireDate
	this.Message = message
	this.EventType = eventType
	this.NotificationType = notificationType
	this.IsAsync = isAsync
	this.ValidationType = validationType
	this.Product = product
	this.ProviderID = providerID
	return &this
}

// GetProvider returns the Provider field value if set, zero value otherwise.
func (o *SSLCertificateNotification) GetProvider() string {
	if o == nil || isNil(o.Provider) {
		var ret string
		return ret
	}
	return *o.Provider
}

// GetValidationType returns the ValidationType field value
func (o *SSLCertificateNotification) GetValidationType() SSLValidationType {
	if o == nil {
		var ret SSLValidationType
		return ret
	}

	return o.ValidationType
}

// GetProduct returns the Product field value
func (o *SSLCertificateNotification) GetProduct() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Product
}

// GetProviderID returns the ProviderID field value
func (o *SSLCertificateNotification) GetProviderID() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.ProviderID
}

// GetExpiryDate returns the ExpiryDate field value if set, zero value otherwise.
func (o *SSLCertificateNotification) GetExpiryDate() time.Time {
	if o == nil || isNil(o.ExpiryDate) {
		var ret time.Time
		return ret
	}
	return *o.ExpiryDate
}

// GetCertificateID returns the CertificateID field value if set, zero value otherwise.
func (o *SSLCertificateNotification) GetCertificateID() int64 {
	if o == nil || isNil(o.CertificateID) {
		var ret int64
		return ret
	}
	return *o.CertificateID
}

func (o SSLCertificateNotification) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLCertificateNotification) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	serializedNotification, errNotification := json.Marshal(o.Notification)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	errNotification = json.Unmarshal([]byte(serializedNotification), &toSerialize)
	if errNotification != nil {
		return map[string]interface{}{}, errNotification
	}
	if !isNil(o.Provider) {
		toSerialize["provider"] = o.Provider
	}
	toSerialize["validationType"] = o.ValidationType
	toSerialize["product"] = o.Product
	toSerialize["providerId"] = o.ProviderID
	if !isNil(o.ExpiryDate) {
		toSerialize["expiryDate"] = o.ExpiryDate
	}
	if !isNil(o.CertificateID) {
		toSerialize["certificateId"] = o.CertificateID
	}
	return toSerialize, nil
}

func (o *SSLCertificateNotification) UnmarshalJSON(data []byte) (err error) {
	// _SslCertificateNotification embeds Notification, whose UnmarshalJSON is
	// promoted onto it and took the whole decode - every field this type adds was dropped.
	// The parent reads itself, then the fields this type adds are read beside it.
	*o = SSLCertificateNotification{}
	if err = rtrUnmarshal(data, &o.Notification); err != nil {
		return err
	}
	var own struct {
		Provider       *string           `json:"provider,omitempty"`
		ValidationType SSLValidationType `json:"validationType"`
		Product        string            `json:"product"`
		ProviderID     string            `json:"providerId"`
		ExpiryDate     *time.Time        `json:"expiryDate,omitempty"`
		CertificateID  *int64            `json:"certificateId,omitempty"`
	}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	if err = decoder.Decode(&own); err != nil {
		return err
	}
	o.Provider = own.Provider
	o.ValidationType = own.ValidationType
	o.Product = own.Product
	o.ProviderID = own.ProviderID
	o.ExpiryDate = own.ExpiryDate
	o.CertificateID = own.CertificateID
	return nil
}
