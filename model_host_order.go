// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// HostOrderValue is one value listHosts sorts on, what HostOrder holds.
type HostOrderValue = Order[rtrHostCondition]

// HostOrder is how listHosts can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a HostOrder.
var HostOrder = struct {
	// HostName: By hostName, ascending.
	HostName HostOrderValue
	// HostNameDesc: By hostName, descending.
	HostNameDesc HostOrderValue
	// Domain: By domain, ascending.
	Domain HostOrderValue
	// DomainDesc: By domain, descending.
	DomainDesc HostOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate HostOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc HostOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate HostOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc HostOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) HostOrderValue
}{
	HostName:        HostOrderValue{value: "hostName"},
	HostNameDesc:    HostOrderValue{value: "-hostName"},
	Domain:          HostOrderValue{value: "domain"},
	DomainDesc:      HostOrderValue{value: "-domain"},
	CreatedDate:     HostOrderValue{value: "createdDate"},
	CreatedDateDesc: HostOrderValue{value: "-createdDate"},
	UpdatedDate:     HostOrderValue{value: "updatedDate"},
	UpdatedDateDesc: HostOrderValue{value: "-updatedDate"},
	FromText:        rtrOrderText[rtrHostCondition],
}
