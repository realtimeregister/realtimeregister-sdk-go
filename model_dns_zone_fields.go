// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrDnsZoneFields marks the values of DNSZoneFields, so that they fit no other selection.
type rtrDnsZoneFields struct{}

// DNSZoneFieldValue is one name a selection of DNSZone can make, what DNSZoneFields holds.
type DNSZoneFieldValue = Field[rtrDnsZoneFields]

// DNSZoneFields is what a Fields selection of DNSZone can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a DNSZoneFields.
var DNSZoneFields = struct {
	ID             DNSZoneFieldValue
	CreatedDate    DNSZoneFieldValue
	UpdatedDate    DNSZoneFieldValue
	DeletionDate   DNSZoneFieldValue
	Customer       DNSZoneFieldValue
	Name           DNSZoneFieldValue
	Service        DNSZoneFieldValue
	Template       DNSZoneFieldValue
	Master         DNSZoneFieldValue
	NS             DNSZoneFieldValue
	KeyData        DNSZoneFieldValue
	DNSSEC         DNSZoneFieldValue
	Managed        DNSZoneFieldValue
	HostMaster     DNSZoneFieldValue
	Refresh        DNSZoneFieldValue
	Retry          DNSZoneFieldValue
	Expire         DNSZoneFieldValue
	TTL            DNSZoneFieldValue
	DefaultRecords DNSZoneFieldValue
	Records        DNSZoneFieldValue
	// FromText is a name only known as text.
	FromText func(text string) DNSZoneFieldValue
}{
	ID:             DNSZoneFieldValue{value: "id"},
	CreatedDate:    DNSZoneFieldValue{value: "createdDate"},
	UpdatedDate:    DNSZoneFieldValue{value: "updatedDate"},
	DeletionDate:   DNSZoneFieldValue{value: "deletionDate"},
	Customer:       DNSZoneFieldValue{value: "customer"},
	Name:           DNSZoneFieldValue{value: "name"},
	Service:        DNSZoneFieldValue{value: "service"},
	Template:       DNSZoneFieldValue{value: "template"},
	Master:         DNSZoneFieldValue{value: "master"},
	NS:             DNSZoneFieldValue{value: "ns"},
	KeyData:        DNSZoneFieldValue{value: "keyData"},
	DNSSEC:         DNSZoneFieldValue{value: "dnssec"},
	Managed:        DNSZoneFieldValue{value: "managed"},
	HostMaster:     DNSZoneFieldValue{value: "hostMaster"},
	Refresh:        DNSZoneFieldValue{value: "refresh"},
	Retry:          DNSZoneFieldValue{value: "retry"},
	Expire:         DNSZoneFieldValue{value: "expire"},
	TTL:            DNSZoneFieldValue{value: "ttl"},
	DefaultRecords: DNSZoneFieldValue{value: "defaultRecords"},
	Records:        DNSZoneFieldValue{value: "records"},
	FromText:       rtrFieldText[rtrDnsZoneFields],
}
