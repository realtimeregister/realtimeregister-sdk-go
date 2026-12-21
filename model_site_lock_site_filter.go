// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// SiteLockSiteCondition is a condition of listSiteLockSites, what SiteLockSiteFilter builds.
type SiteLockSiteCondition = Filter[rtrSiteLockSiteCondition]

// rtrSiteLockSiteCondition marks what belongs to listSiteLockSites.
type rtrSiteLockSiteCondition struct{}

// SiteLockSiteFilter is the typed filter of listSiteLockSites: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a SiteLockSiteFilter. Field is the text handle
// for a name only known as text.
var SiteLockSiteFilter = struct {
	// DomainName is `domainName`, a string. The listing can also order by it.
	DomainName TextField[rtrSiteLockSiteCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrSiteLockSiteCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrSiteLockSiteCondition]
	// RenewalDate is `renewalDate`, a timestamp. The listing can also order by it.
	RenewalDate TimeField[rtrSiteLockSiteCondition]
	// Account is `account`, a string. The listing can also order by it.
	Account TextField[rtrSiteLockSiteCondition]
	// Plan is `plan`, a string. The listing can also order by it.
	Plan TextField[rtrSiteLockSiteCondition]
	// AddOnID is `addOnId`, a list of values, each an integer. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	AddOnID NumberField[int64, rtrSiteLockSiteCondition]
	// AddOnRenewalDate is `addOnRenewalDate`, a list of values, each a timestamp. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	AddOnRenewalDate TimeField[rtrSiteLockSiteCondition]
	// AddOnProduct is `addOnProduct`, a string.
	AddOnProduct TextField[rtrSiteLockSiteCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrSiteLockSiteCondition]
}{
	DomainName:       TextField[rtrSiteLockSiteCondition]{field: "domainName"},
	CreatedDate:      TimeField[rtrSiteLockSiteCondition]{field: "createdDate"},
	UpdatedDate:      TimeField[rtrSiteLockSiteCondition]{field: "updatedDate"},
	RenewalDate:      TimeField[rtrSiteLockSiteCondition]{field: "renewalDate"},
	Account:          TextField[rtrSiteLockSiteCondition]{field: "account"},
	Plan:             TextField[rtrSiteLockSiteCondition]{field: "plan"},
	AddOnID:          NumberField[int64, rtrSiteLockSiteCondition]{field: "addOnId"},
	AddOnRenewalDate: TimeField[rtrSiteLockSiteCondition]{field: "addOnRenewalDate"},
	AddOnProduct:     TextField[rtrSiteLockSiteCondition]{field: "addOnProduct"},
	Field:            rtrFilterField[rtrSiteLockSiteCondition],
}
