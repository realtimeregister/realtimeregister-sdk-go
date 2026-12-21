// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// DNSZoneCondition is a condition of listDnsZones, what DNSZoneFilter builds.
type DNSZoneCondition = Filter[rtrDnsZoneCondition]

// rtrDnsZoneCondition marks what belongs to listDnsZones.
type rtrDnsZoneCondition struct{}

// DNSZoneFilter is the typed filter of listDnsZones: one field
// handle per field the listing filters on, each with a method per operator the field's type
// allows. The conditions they build go to that listing's Filter and no other's, and conditions
// on the same field may repeat: the api ANDs them.
//
// It is not a model: nothing is sent or decoded as a DNSZoneFilter. Field is the text handle
// for a name only known as text.
var DNSZoneFilter = struct {
	// ID is `id`, an integer. The listing can also order by it.
	ID NumberField[int64, rtrDnsZoneCondition]
	// Name is `name`, a string. The listing can also order by it.
	Name TextField[rtrDnsZoneCondition]
	// CreatedDate is `createdDate`, a timestamp. The listing can also order by it.
	CreatedDate TimeField[rtrDnsZoneCondition]
	// UpdatedDate is `updatedDate`, a timestamp. The listing can also order by it.
	UpdatedDate TimeField[rtrDnsZoneCondition]
	// DeletionDate is `deletionDate`, a timestamp. The listing can also order by it.
	DeletionDate TimeField[rtrDnsZoneCondition]
	// Service is `service`, an enum value. The listing can also order by it.
	Service EnumField[DNSService, rtrDnsZoneCondition]
	// Template is `template`, a string. The listing can also order by it.
	Template TextField[rtrDnsZoneCondition]
	// Master is `master`, a string. The listing can also order by it.
	Master TextField[rtrDnsZoneCondition]
	// DNSSEC is `dnssec`, a boolean. The listing can also order by it.
	DNSSEC BooleanField[rtrDnsZoneCondition]
	// NS is `ns`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	NS TextField[rtrDnsZoneCondition]
	// Managed is `managed`, a boolean. The listing can also order by it.
	Managed BooleanField[rtrDnsZoneCondition]
	// Content is `content`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	Content TextField[rtrDnsZoneCondition]
	// PublicKey is `publicKey`, a list of values, each a string. A condition on a list matches an entity when any of its values matches; `ne` and `not_in` match when none does.
	PublicKey TextField[rtrDnsZoneCondition]
	// Field is the text handle for a name only known as text: over strings, so a number, a
	// boolean or a timestamp goes in as the text the api expects. A name that is not ASCII
	// letters is refused, as is every condition built from it (see Filter.Err).
	Field func(name string) TextField[rtrDnsZoneCondition]
}{
	ID:           NumberField[int64, rtrDnsZoneCondition]{field: "id"},
	Name:         TextField[rtrDnsZoneCondition]{field: "name"},
	CreatedDate:  TimeField[rtrDnsZoneCondition]{field: "createdDate"},
	UpdatedDate:  TimeField[rtrDnsZoneCondition]{field: "updatedDate"},
	DeletionDate: TimeField[rtrDnsZoneCondition]{field: "deletionDate"},
	Service:      EnumField[DNSService, rtrDnsZoneCondition]{field: "service"},
	Template:     TextField[rtrDnsZoneCondition]{field: "template"},
	Master:       TextField[rtrDnsZoneCondition]{field: "master"},
	DNSSEC:       BooleanField[rtrDnsZoneCondition]{field: "dnssec"},
	NS:           TextField[rtrDnsZoneCondition]{field: "ns"},
	Managed:      BooleanField[rtrDnsZoneCondition]{field: "managed"},
	Content:      TextField[rtrDnsZoneCondition]{field: "content"},
	PublicKey:    TextField[rtrDnsZoneCondition]{field: "publicKey"},
	Field:        rtrFilterField[rtrDnsZoneCondition],
}
