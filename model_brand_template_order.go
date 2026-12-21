// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// BrandTemplateOrderValue is one value listBrandTemplates sorts on, what BrandTemplateOrder holds.
type BrandTemplateOrderValue = Order[rtrBrandTemplateCondition]

// BrandTemplateOrder is how listBrandTemplates can be ordered: one value per field and direction it
// documents. They go to that listing's Order and no other's.
//
// It is not a model: nothing is sent or decoded as a BrandTemplateOrder.
var BrandTemplateOrder = struct {
	// Name: By name, ascending.
	Name BrandTemplateOrderValue
	// NameDesc: By name, descending.
	NameDesc BrandTemplateOrderValue
	// Subject: By subject, ascending.
	Subject BrandTemplateOrderValue
	// SubjectDesc: By subject, descending.
	SubjectDesc BrandTemplateOrderValue
	// Text: By text, ascending.
	Text BrandTemplateOrderValue
	// TextDesc: By text, descending.
	TextDesc BrandTemplateOrderValue
	// HTML: By html, ascending.
	HTML BrandTemplateOrderValue
	// HTMLDesc: By html, descending.
	HTMLDesc BrandTemplateOrderValue
	// FromText is a value only known as text: the field name, `-` before it for descending.
	FromText func(text string) BrandTemplateOrderValue
}{
	Name:        BrandTemplateOrderValue{value: "name"},
	NameDesc:    BrandTemplateOrderValue{value: "-name"},
	Subject:     BrandTemplateOrderValue{value: "subject"},
	SubjectDesc: BrandTemplateOrderValue{value: "-subject"},
	Text:        BrandTemplateOrderValue{value: "text"},
	TextDesc:    BrandTemplateOrderValue{value: "-text"},
	HTML:        BrandTemplateOrderValue{value: "html"},
	HTMLDesc:    BrandTemplateOrderValue{value: "-html"},
	FromText:    rtrOrderText[rtrBrandTemplateCondition],
}
