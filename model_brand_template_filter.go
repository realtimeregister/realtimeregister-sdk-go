// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// BrandTemplateCondition is a condition of listBrandTemplates, what BrandTemplateFilter builds.
type BrandTemplateCondition = Filter[rtrBrandTemplateCondition]

// rtrBrandTemplateCondition marks what belongs to listBrandTemplates.
type rtrBrandTemplateCondition struct{}

// BrandTemplateFilter is the typed filter of listBrandTemplates: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a BrandTemplateFilter. Field is the text handle
// for a name only known as text.
var BrandTemplateFilter = struct {
	// Name is `name`, an enum value. The listing can also order by it.
	Name EnumField[BrandTemplateName, rtrBrandTemplateCondition]
	// Subject is `subject`, a string. The listing can also order by it.
	Subject TextField[rtrBrandTemplateCondition]
	// Text is `text`, a string. The listing can also order by it.
	Text TextField[rtrBrandTemplateCondition]
	// HTML is `html`, a string. The listing can also order by it.
	HTML TextField[rtrBrandTemplateCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrBrandTemplateCondition]
}{
	Name:    EnumField[BrandTemplateName, rtrBrandTemplateCondition]{field: "name"},
	Subject: TextField[rtrBrandTemplateCondition]{field: "subject"},
	Text:    TextField[rtrBrandTemplateCondition]{field: "text"},
	HTML:    TextField[rtrBrandTemplateCondition]{field: "html"},
	Field:   rtrFilterField[rtrBrandTemplateCondition],
}
