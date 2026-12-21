// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// DNSTemplateCondition is a condition of listDnsTemplates, what DNSTemplateFilter builds.
type DNSTemplateCondition = Filter[rtrDnsTemplateCondition]

// rtrDnsTemplateCondition marks what belongs to listDnsTemplates.
type rtrDnsTemplateCondition struct{}

// DNSTemplateFilter is the typed filter of listDnsTemplates: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a DNSTemplateFilter. Field is the text handle
// for a name only known as text.
var DNSTemplateFilter = struct {
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrDnsTemplateCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrDnsTemplateCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrDnsTemplateCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrDnsTemplateCondition]
}{
	Name:        TextField[rtrDnsTemplateCondition]{field: "name"},
	CreatedDate: TimeField[rtrDnsTemplateCondition]{field: "createdDate"},
	UpdatedDate: TimeField[rtrDnsTemplateCondition]{field: "updatedDate"},
	Field:       rtrFilterField[rtrDnsTemplateCondition],
}
