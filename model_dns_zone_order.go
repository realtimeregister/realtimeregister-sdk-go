// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// DNSZoneOrderValue is one value listDnsZones sorts on, what DNSZoneOrder holds.
type DNSZoneOrderValue = Order[rtrDnsZoneCondition]

// DNSZoneOrder is how listDnsZones can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a DNSZoneOrder.
var DNSZoneOrder = struct {
	// ID: By id, ascending.
	ID DNSZoneOrderValue
	// IDDesc: By id, descending.
	IDDesc DNSZoneOrderValue
	// Name: By name, ascending.
	Name DNSZoneOrderValue
	// NameDesc: By name, descending.
	NameDesc DNSZoneOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate DNSZoneOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc DNSZoneOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate DNSZoneOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc DNSZoneOrderValue
	// DeletionDate: By deletionDate, ascending.
	DeletionDate DNSZoneOrderValue
	// DeletionDateDesc: By deletionDate, descending.
	DeletionDateDesc DNSZoneOrderValue
	// Service: By service, ascending.
	Service DNSZoneOrderValue
	// ServiceDesc: By service, descending.
	ServiceDesc DNSZoneOrderValue
	// Template: By template, ascending.
	Template DNSZoneOrderValue
	// TemplateDesc: By template, descending.
	TemplateDesc DNSZoneOrderValue
	// Master: By master, ascending.
	Master DNSZoneOrderValue
	// MasterDesc: By master, descending.
	MasterDesc DNSZoneOrderValue
	// DNSSEC: By dnssec, ascending.
	DNSSEC DNSZoneOrderValue
	// DNSSECDesc: By dnssec, descending.
	DNSSECDesc DNSZoneOrderValue
	// Managed: By managed, ascending.
	Managed DNSZoneOrderValue
	// ManagedDesc: By managed, descending.
	ManagedDesc DNSZoneOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) DNSZoneOrderValue
}{
	ID:               DNSZoneOrderValue{value: "id"},
	IDDesc:           DNSZoneOrderValue{value: "-id"},
	Name:             DNSZoneOrderValue{value: "name"},
	NameDesc:         DNSZoneOrderValue{value: "-name"},
	CreatedDate:      DNSZoneOrderValue{value: "createdDate"},
	CreatedDateDesc:  DNSZoneOrderValue{value: "-createdDate"},
	UpdatedDate:      DNSZoneOrderValue{value: "updatedDate"},
	UpdatedDateDesc:  DNSZoneOrderValue{value: "-updatedDate"},
	DeletionDate:     DNSZoneOrderValue{value: "deletionDate"},
	DeletionDateDesc: DNSZoneOrderValue{value: "-deletionDate"},
	Service:          DNSZoneOrderValue{value: "service"},
	ServiceDesc:      DNSZoneOrderValue{value: "-service"},
	Template:         DNSZoneOrderValue{value: "template"},
	TemplateDesc:     DNSZoneOrderValue{value: "-template"},
	Master:           DNSZoneOrderValue{value: "master"},
	MasterDesc:       DNSZoneOrderValue{value: "-master"},
	DNSSEC:           DNSZoneOrderValue{value: "dnssec"},
	DNSSECDesc:       DNSZoneOrderValue{value: "-dnssec"},
	Managed:          DNSZoneOrderValue{value: "managed"},
	ManagedDesc:      DNSZoneOrderValue{value: "-managed"},
	FromText:         rtrOrderText[rtrDnsZoneCondition],
}
