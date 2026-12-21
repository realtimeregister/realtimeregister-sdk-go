// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SSLDCVValidationResponse is a model of the api.
type SSLDCVValidationResponse struct {
	CommonName      *string           `json:"commonName,omitempty"`
	Type            *DCVType          `json:"type,omitempty"`
	Email           *string           `json:"email,omitempty"`
	Status          *ValidationStatus `json:"status,omitempty"`
	DNSRecord       *string           `json:"dnsRecord,omitempty"`
	DNSType         *DNSRecordType    `json:"dnsType,omitempty"`
	DNSContents     *string           `json:"dnsContents,omitempty"`
	FileLocation    *string           `json:"fileLocation,omitempty"`
	FileContents    *string           `json:"fileContents,omitempty"`
	CAARecordStatus *CAARecordStatus  `json:"caaRecordStatus,omitempty"`
	RiskStatus      *RiskStatus       `json:"riskStatus,omitempty"`
}

// NewSSLDCVValidationResponse returns a SSLDCVValidationResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSSLDCVValidationResponse() *SSLDCVValidationResponse {
	this := SSLDCVValidationResponse{}
	return &this
}

// GetCommonName returns the CommonName field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetCommonName() string {
	if o == nil || isNil(o.CommonName) {
		var ret string
		return ret
	}
	return *o.CommonName
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetType() DCVType {
	if o == nil || isNil(o.Type) {
		var ret DCVType
		return ret
	}
	return *o.Type
}

// GetEmail returns the Email field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetEmail() string {
	if o == nil || isNil(o.Email) {
		var ret string
		return ret
	}
	return *o.Email
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetStatus() ValidationStatus {
	if o == nil || isNil(o.Status) {
		var ret ValidationStatus
		return ret
	}
	return *o.Status
}

// GetDNSRecord returns the DNSRecord field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetDNSRecord() string {
	if o == nil || isNil(o.DNSRecord) {
		var ret string
		return ret
	}
	return *o.DNSRecord
}

// GetDNSType returns the DNSType field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetDNSType() DNSRecordType {
	if o == nil || isNil(o.DNSType) {
		var ret DNSRecordType
		return ret
	}
	return *o.DNSType
}

// GetDNSContents returns the DNSContents field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetDNSContents() string {
	if o == nil || isNil(o.DNSContents) {
		var ret string
		return ret
	}
	return *o.DNSContents
}

// GetFileLocation returns the FileLocation field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetFileLocation() string {
	if o == nil || isNil(o.FileLocation) {
		var ret string
		return ret
	}
	return *o.FileLocation
}

// GetFileContents returns the FileContents field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetFileContents() string {
	if o == nil || isNil(o.FileContents) {
		var ret string
		return ret
	}
	return *o.FileContents
}

// GetCAARecordStatus returns the CAARecordStatus field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetCAARecordStatus() CAARecordStatus {
	if o == nil || isNil(o.CAARecordStatus) {
		var ret CAARecordStatus
		return ret
	}
	return *o.CAARecordStatus
}

// GetRiskStatus returns the RiskStatus field value if set, zero value otherwise.
func (o *SSLDCVValidationResponse) GetRiskStatus() RiskStatus {
	if o == nil || isNil(o.RiskStatus) {
		var ret RiskStatus
		return ret
	}
	return *o.RiskStatus
}

func (o SSLDCVValidationResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SSLDCVValidationResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.CommonName) {
		toSerialize["commonName"] = o.CommonName
	}
	if !isNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	if !isNil(o.Email) {
		toSerialize["email"] = o.Email
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.DNSRecord) {
		toSerialize["dnsRecord"] = o.DNSRecord
	}
	if !isNil(o.DNSType) {
		toSerialize["dnsType"] = o.DNSType
	}
	if !isNil(o.DNSContents) {
		toSerialize["dnsContents"] = o.DNSContents
	}
	if !isNil(o.FileLocation) {
		toSerialize["fileLocation"] = o.FileLocation
	}
	if !isNil(o.FileContents) {
		toSerialize["fileContents"] = o.FileContents
	}
	if !isNil(o.CAARecordStatus) {
		toSerialize["caaRecordStatus"] = o.CAARecordStatus
	}
	if !isNil(o.RiskStatus) {
		toSerialize["riskStatus"] = o.RiskStatus
	}
	return toSerialize, nil
}
