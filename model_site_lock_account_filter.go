// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// SiteLockAccountCondition is a condition of listSiteLockAccounts, what SiteLockAccountFilter builds.
type SiteLockAccountCondition = Filter[rtrSiteLockAccountCondition]

// rtrSiteLockAccountCondition marks what belongs to listSiteLockAccounts.
type rtrSiteLockAccountCondition struct{}

// SiteLockAccountFilter is the typed filter of listSiteLockAccounts: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a SiteLockAccountFilter. Field is the text handle
// for a name only known as text.
var SiteLockAccountFilter = struct {
	// Brand is `brand`, a string. The listing can also order by it.
	Brand TextField[rtrSiteLockAccountCondition]
	// Username is `username`, a string. The listing can also order by it.
	Username TextField[rtrSiteLockAccountCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrSiteLockAccountCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrSiteLockAccountCondition]
	// Site is `site`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Site TextField[rtrSiteLockAccountCondition]
	// Plan is `plan`, a string.
	Plan TextField[rtrSiteLockAccountCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrSiteLockAccountCondition]
}{
	Brand:       TextField[rtrSiteLockAccountCondition]{field: "brand"},
	Username:    TextField[rtrSiteLockAccountCondition]{field: "username"},
	CreatedDate: TimeField[rtrSiteLockAccountCondition]{field: "createdDate"},
	UpdatedDate: TimeField[rtrSiteLockAccountCondition]{field: "updatedDate"},
	Site:        TextField[rtrSiteLockAccountCondition]{field: "site"},
	Plan:        TextField[rtrSiteLockAccountCondition]{field: "plan"},
	Field:       rtrFilterField[rtrSiteLockAccountCondition],
}
