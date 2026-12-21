// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrBrandTemplateFields marks the values of BrandTemplateFields, so that they fit no other selection.
type rtrBrandTemplateFields struct{}

// BrandTemplateFieldValue is one name a selection of BrandTemplate can make, what BrandTemplateFields holds.
type BrandTemplateFieldValue = Field[rtrBrandTemplateFields]

// BrandTemplateFields is what a Fields selection of BrandTemplate can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a BrandTemplateFields.
var BrandTemplateFields = struct {
	Contexts BrandTemplateFieldValue
	Brand    BrandTemplateFieldValue
	Name     BrandTemplateFieldValue
	Subject  BrandTemplateFieldValue
	Text     BrandTemplateFieldValue
	HTML     BrandTemplateFieldValue
	Media    BrandTemplateFieldValue
	// FromText is a name only known as text.
	FromText func(text string) BrandTemplateFieldValue
}{
	Contexts: BrandTemplateFieldValue{value: "contexts"},
	Brand:    BrandTemplateFieldValue{value: "brand"},
	Name:     BrandTemplateFieldValue{value: "name"},
	Subject:  BrandTemplateFieldValue{value: "subject"},
	Text:     BrandTemplateFieldValue{value: "text"},
	HTML:     BrandTemplateFieldValue{value: "html"},
	Media:    BrandTemplateFieldValue{value: "media"},
	FromText: rtrFieldText[rtrBrandTemplateFields],
}
