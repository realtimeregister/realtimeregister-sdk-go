// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// SiteLockAccountOrderValue is one value listSiteLockAccounts sorts on, what SiteLockAccountOrder holds.
type SiteLockAccountOrderValue = Order[rtrSiteLockAccountCondition]

// SiteLockAccountOrder is how listSiteLockAccounts can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a SiteLockAccountOrder.
var SiteLockAccountOrder = struct {
	// Brand: By brand, ascending.
	Brand SiteLockAccountOrderValue
	// BrandDesc: By brand, descending.
	BrandDesc SiteLockAccountOrderValue
	// Username: By username, ascending.
	Username SiteLockAccountOrderValue
	// UsernameDesc: By username, descending.
	UsernameDesc SiteLockAccountOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate SiteLockAccountOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc SiteLockAccountOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate SiteLockAccountOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc SiteLockAccountOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) SiteLockAccountOrderValue
}{
	Brand:           SiteLockAccountOrderValue{value: "brand"},
	BrandDesc:       SiteLockAccountOrderValue{value: "-brand"},
	Username:        SiteLockAccountOrderValue{value: "username"},
	UsernameDesc:    SiteLockAccountOrderValue{value: "-username"},
	CreatedDate:     SiteLockAccountOrderValue{value: "createdDate"},
	CreatedDateDesc: SiteLockAccountOrderValue{value: "-createdDate"},
	UpdatedDate:     SiteLockAccountOrderValue{value: "updatedDate"},
	UpdatedDateDesc: SiteLockAccountOrderValue{value: "-updatedDate"},
	FromText:        rtrOrderText[rtrSiteLockAccountCondition],
}
