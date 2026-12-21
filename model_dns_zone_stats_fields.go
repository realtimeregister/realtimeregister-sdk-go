// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

// rtrDnsZoneStatsFields marks the values of DNSZoneStatsFields, so that they fit no other selection.
type rtrDnsZoneStatsFields struct{}

// DNSZoneStatsFieldValue is one name a selection of DNSZoneStats can make, what DNSZoneStatsFields holds.
type DNSZoneStatsFieldValue = Field[rtrDnsZoneStatsFields]

// DNSZoneStatsFields is what a Fields selection of DNSZoneStats can name. They go to the selection of an
// operation answering with one and no other's.
//
// It is not a model: nothing is sent or decoded as a DNSZoneStatsFields.
var DNSZoneStatsFields = struct {
	Queries DNSZoneStatsFieldValue
	// FromText is a name only known as text.
	FromText func(text string) DNSZoneStatsFieldValue
}{
	Queries:  DNSZoneStatsFieldValue{value: "queries"},
	FromText: rtrFieldText[rtrDnsZoneStatsFields],
}
