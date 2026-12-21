// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// DNSTemplateOrderValue is one value listDnsTemplates sorts on, what DNSTemplateOrder holds.
type DNSTemplateOrderValue = Order[rtrDnsTemplateCondition]

// DNSTemplateOrder is how listDnsTemplates can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a DNSTemplateOrder.
var DNSTemplateOrder = struct {
	// Name: By name, ascending.
	Name DNSTemplateOrderValue
	// NameDesc: By name, descending.
	NameDesc DNSTemplateOrderValue
	// CreatedDate: By createdDate, ascending.
	CreatedDate DNSTemplateOrderValue
	// CreatedDateDesc: By createdDate, descending.
	CreatedDateDesc DNSTemplateOrderValue
	// UpdatedDate: By updatedDate, ascending.
	UpdatedDate DNSTemplateOrderValue
	// UpdatedDateDesc: By updatedDate, descending.
	UpdatedDateDesc DNSTemplateOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) DNSTemplateOrderValue
}{
	Name:            DNSTemplateOrderValue{value: "name"},
	NameDesc:        DNSTemplateOrderValue{value: "-name"},
	CreatedDate:     DNSTemplateOrderValue{value: "createdDate"},
	CreatedDateDesc: DNSTemplateOrderValue{value: "-createdDate"},
	UpdatedDate:     DNSTemplateOrderValue{value: "updatedDate"},
	UpdatedDateDesc: DNSTemplateOrderValue{value: "-updatedDate"},
	FromText:        rtrOrderText[rtrDnsTemplateCondition],
}
