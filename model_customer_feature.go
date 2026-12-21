// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// CustomerFeature A feature that can be enabled for a customer
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type CustomerFeature string

// The values of CustomerFeature.
const (
	CustomerFeatureDomainAddPeriod          CustomerFeature = "DOMAIN_ADD_PERIOD"
	CustomerFeatureDomainRenewPeriod        CustomerFeature = "DOMAIN_RENEW_PERIOD"
	CustomerFeatureDomainAutoRenewPeriod    CustomerFeature = "DOMAIN_AUTO_RENEW_PERIOD"
	CustomerFeatureDomainTransferPeriod     CustomerFeature = "DOMAIN_TRANSFER_PERIOD"
	CustomerFeatureDomainExcludeParking     CustomerFeature = "DOMAIN_EXCLUDE_PARKING"
	CustomerFeatureDomainExcludeAftermarket CustomerFeature = "DOMAIN_EXCLUDE_AFTERMARKET"
)

// rtrCustomerFeatureValues are the values of CustomerFeature, in the order the api lists them.
var rtrCustomerFeatureValues = []CustomerFeature{
	"DOMAIN_ADD_PERIOD",
	"DOMAIN_RENEW_PERIOD",
	"DOMAIN_AUTO_RENEW_PERIOD",
	"DOMAIN_TRANSFER_PERIOD",
	"DOMAIN_EXCLUDE_PARKING",
	"DOMAIN_EXCLUDE_AFTERMARKET",
}

// CustomerFeatureValues returns the values of CustomerFeature this client knows.
func CustomerFeatureValues() []CustomerFeature {
	return append([]CustomerFeature(nil), rtrCustomerFeatureValues...)
}

func (v *CustomerFeature) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("CustomerFeature: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = CustomerFeature(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v CustomerFeature) IsValid() bool {
	for _, existing := range rtrCustomerFeatureValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v CustomerFeature) Ptr() *CustomerFeature {
	return &v
}
