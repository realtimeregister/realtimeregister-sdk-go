// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// SiteLockSiteOrderValue is one value listSiteLockSites sorts on, what SiteLockSiteOrder holds.
type SiteLockSiteOrderValue = Order[rtrSiteLockSiteCondition]

// SiteLockSiteOrder is how listSiteLockSites can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a SiteLockSiteOrder.
var SiteLockSiteOrder = struct {
	// DomainName: By domainName, ascending.
	DomainName SiteLockSiteOrderValue
	// DomainNameDesc: By domainName, descending.
	DomainNameDesc SiteLockSiteOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate SiteLockSiteOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc SiteLockSiteOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate SiteLockSiteOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc SiteLockSiteOrderValue
	// RenewalDate: By renewalDate, ascending.
	RenewalDate SiteLockSiteOrderValue
	// RenewalDateDesc: By renewalDate, descending.
	RenewalDateDesc SiteLockSiteOrderValue
	// Account: By account, ascending.
	Account SiteLockSiteOrderValue
	// AccountDesc: By account, descending.
	AccountDesc SiteLockSiteOrderValue
	// Plan: By plan, ascending.
	Plan SiteLockSiteOrderValue
	// PlanDesc: By plan, descending.
	PlanDesc SiteLockSiteOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) SiteLockSiteOrderValue
}{
	DomainName:      SiteLockSiteOrderValue{value: "domainName"},
	DomainNameDesc:  SiteLockSiteOrderValue{value: "-domainName"},
	CreatedDate:     SiteLockSiteOrderValue{value: "createdDate"},
	CreatedDateDesc: SiteLockSiteOrderValue{value: "-createdDate"},
	UpdatedDate:     SiteLockSiteOrderValue{value: "updatedDate"},
	UpdatedDateDesc: SiteLockSiteOrderValue{value: "-updatedDate"},
	RenewalDate:     SiteLockSiteOrderValue{value: "renewalDate"},
	RenewalDateDesc: SiteLockSiteOrderValue{value: "-renewalDate"},
	Account:         SiteLockSiteOrderValue{value: "account"},
	AccountDesc:     SiteLockSiteOrderValue{value: "-account"},
	Plan:            SiteLockSiteOrderValue{value: "plan"},
	PlanDesc:        SiteLockSiteOrderValue{value: "-plan"},
	FromText:        rtrOrderText[rtrSiteLockSiteCondition],
}
