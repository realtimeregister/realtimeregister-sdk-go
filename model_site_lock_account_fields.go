// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrSiteLockAccountFields marks the values of SiteLockAccountFields, so that they fit no other selection.
type rtrSiteLockAccountFields struct{}

// SiteLockAccountFieldValue is one name a selection of SiteLockAccount can make, what SiteLockAccountFields holds.
type SiteLockAccountFieldValue = Field[rtrSiteLockAccountFields]

// SiteLockAccountFields is what a Fields selection of SiteLockAccount can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a SiteLockAccountFields.
var SiteLockAccountFields = struct {
	CreatedDate SiteLockAccountFieldValue
	UpdatedDate SiteLockAccountFieldValue
	Customer    SiteLockAccountFieldValue
	Brand       SiteLockAccountFieldValue
	Username    SiteLockAccountFieldValue
	Sites       SiteLockAccountFieldValue
	// FromText is a name only known as text.
	FromText func(text string) SiteLockAccountFieldValue
}{
	CreatedDate: SiteLockAccountFieldValue{value: "createdDate"},
	UpdatedDate: SiteLockAccountFieldValue{value: "updatedDate"},
	Customer:    SiteLockAccountFieldValue{value: "customer"},
	Brand:       SiteLockAccountFieldValue{value: "brand"},
	Username:    SiteLockAccountFieldValue{value: "username"},
	Sites:       SiteLockAccountFieldValue{value: "sites"},
	FromText:    rtrFieldText[rtrSiteLockAccountFields],
}
