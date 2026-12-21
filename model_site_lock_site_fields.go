// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrSiteLockSiteFields marks the values of SiteLockSiteFields, so that they fit no other selection.
type rtrSiteLockSiteFields struct{}

// SiteLockSiteFieldValue is one name a selection of SiteLockSite can make, what SiteLockSiteFields holds.
type SiteLockSiteFieldValue = Field[rtrSiteLockSiteFields]

// SiteLockSiteFields is what a Fields selection of SiteLockSite can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a SiteLockSiteFields.
var SiteLockSiteFields = struct {
	CreatedDate SiteLockSiteFieldValue
	UpdatedDate SiteLockSiteFieldValue
	Account     SiteLockSiteFieldValue
	DomainName  SiteLockSiteFieldValue
	Plan        SiteLockSiteFieldValue
	RenewalDate SiteLockSiteFieldValue
	AddOns      SiteLockSiteFieldValue
	Customer    SiteLockSiteFieldValue
	// FromText is a name only known as text.
	FromText func(text string) SiteLockSiteFieldValue
}{
	CreatedDate: SiteLockSiteFieldValue{value: "createdDate"},
	UpdatedDate: SiteLockSiteFieldValue{value: "updatedDate"},
	Account:     SiteLockSiteFieldValue{value: "account"},
	DomainName:  SiteLockSiteFieldValue{value: "domainName"},
	Plan:        SiteLockSiteFieldValue{value: "plan"},
	RenewalDate: SiteLockSiteFieldValue{value: "renewalDate"},
	AddOns:      SiteLockSiteFieldValue{value: "addOns"},
	Customer:    SiteLockSiteFieldValue{value: "customer"},
	FromText:    rtrFieldText[rtrSiteLockSiteFields],
}
