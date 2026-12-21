// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// DNSRecordType Type of a DNS resource record.
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type DNSRecordType string

// The values of DNSRecordType.
const (
	DNSRecordTypeA          DNSRecordType = "A"
	DNSRecordTypeMX         DNSRecordType = "MX"
	DNSRecordTypeCNAME      DNSRecordType = "CNAME"
	DNSRecordTypeAAAA       DNSRecordType = "AAAA"
	DNSRecordTypeURL        DNSRecordType = "URL"
	DNSRecordTypeMBOXFW     DNSRecordType = "MBOXFW"
	DNSRecordTypeHINFO      DNSRecordType = "HINFO"
	DNSRecordTypeNAPTR      DNSRecordType = "NAPTR"
	DNSRecordTypeNS         DNSRecordType = "NS"
	DNSRecordTypeSPF        DNSRecordType = "SPF"
	DNSRecordTypeSRV        DNSRecordType = "SRV"
	DNSRecordTypeTXT        DNSRecordType = "TXT"
	DNSRecordTypeSOA        DNSRecordType = "SOA"
	DNSRecordTypeCAA        DNSRecordType = "CAA"
	DNSRecordTypeTLSA       DNSRecordType = "TLSA"
	DNSRecordTypeALIAS      DNSRecordType = "ALIAS"
	DNSRecordTypeDNSKEY     DNSRecordType = "DNSKEY"
	DNSRecordTypeCERT       DNSRecordType = "CERT"
	DNSRecordTypeDS         DNSRecordType = "DS"
	DNSRecordTypeLOC        DNSRecordType = "LOC"
	DNSRecordTypeSSHFP      DNSRecordType = "SSHFP"
	DNSRecordTypeURI        DNSRecordType = "URI"
	DNSRecordTypeHTTPS      DNSRecordType = "HTTPS"
	DNSRecordTypeOPENPGPKEY DNSRecordType = "OPENPGPKEY"
	DNSRecordTypeSVCB       DNSRecordType = "SVCB"
	DNSRecordTypeSMIMEA     DNSRecordType = "SMIMEA"
)

// rtrDnsRecordTypeValues are the values of DNSRecordType, in the order the api lists them.
var rtrDnsRecordTypeValues = []DNSRecordType{
	"A",
	"MX",
	"CNAME",
	"AAAA",
	"URL",
	"MBOXFW",
	"HINFO",
	"NAPTR",
	"NS",
	"SPF",
	"SRV",
	"TXT",
	"SOA",
	"CAA",
	"TLSA",
	"ALIAS",
	"DNSKEY",
	"CERT",
	"DS",
	"LOC",
	"SSHFP",
	"URI",
	"HTTPS",
	"OPENPGPKEY",
	"SVCB",
	"SMIMEA",
}

// DNSRecordTypeValues returns the values of DNSRecordType this client knows.
func DNSRecordTypeValues() []DNSRecordType {
	return append([]DNSRecordType(nil), rtrDnsRecordTypeValues...)
}

func (v *DNSRecordType) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("DNSRecordType: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = DNSRecordType(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v DNSRecordType) IsValid() bool {
	for _, existing := range rtrDnsRecordTypeValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v DNSRecordType) Ptr() *DNSRecordType {
	return &v
}
