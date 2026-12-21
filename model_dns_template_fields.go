// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrDnsTemplateFields marks the values of DNSTemplateFields, so that they fit no other selection.
type rtrDnsTemplateFields struct{}

// DNSTemplateFieldValue is one name a selection of DNSTemplate can make, what DNSTemplateFields holds.
type DNSTemplateFieldValue = Field[rtrDnsTemplateFields]

// DNSTemplateFields is what a Fields selection of DNSTemplate can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a DNSTemplateFields.
var DNSTemplateFields = struct {
	CreatedDate    DNSTemplateFieldValue
	UpdatedDate    DNSTemplateFieldValue
	Name           DNSTemplateFieldValue
	Customer       DNSTemplateFieldValue
	HostMaster     DNSTemplateFieldValue
	Refresh        DNSTemplateFieldValue
	Retry          DNSTemplateFieldValue
	Expire         DNSTemplateFieldValue
	TTL            DNSTemplateFieldValue
	DefaultRecords DNSTemplateFieldValue
	Records        DNSTemplateFieldValue
	// FromText is a name only known as text.
	FromText func(text string) DNSTemplateFieldValue
}{
	CreatedDate:    DNSTemplateFieldValue{value: "createdDate"},
	UpdatedDate:    DNSTemplateFieldValue{value: "updatedDate"},
	Name:           DNSTemplateFieldValue{value: "name"},
	Customer:       DNSTemplateFieldValue{value: "customer"},
	HostMaster:     DNSTemplateFieldValue{value: "hostMaster"},
	Refresh:        DNSTemplateFieldValue{value: "refresh"},
	Retry:          DNSTemplateFieldValue{value: "retry"},
	Expire:         DNSTemplateFieldValue{value: "expire"},
	TTL:            DNSTemplateFieldValue{value: "ttl"},
	DefaultRecords: DNSTemplateFieldValue{value: "defaultRecords"},
	Records:        DNSTemplateFieldValue{value: "records"},
	FromText:       rtrFieldText[rtrDnsTemplateFields],
}
