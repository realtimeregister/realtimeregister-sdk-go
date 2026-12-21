// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"fmt"
)

// CertificateFormat The format to download the certificate in:
//   - `ZIP` - A zip archive holding the certificate and its chain, one directory per server type
//   - `CRT` - The certificate as PEM text
//   - `CSR` - The certificate signing request as PEM text
//   - `PKCS7` - The certificate and its chain as a PKCS#7 container in PEM text
//   - `CA` - A json array of {Filename, Certificate} entries holding the chain
//   - `CA_BUNDLE` - The chain as PEM text
//   - `FULLCHAIN` - The certificate followed by its chain as PEM text
//
// A value the api sends that is not listed here is kept as it was sent: IsValid reports
// it as unknown.
type CertificateFormat string

// The values of CertificateFormat.
const (
	CertificateFormatZip       CertificateFormat = "ZIP"
	CertificateFormatCrt       CertificateFormat = "CRT"
	CertificateFormatCSR       CertificateFormat = "CSR"
	CertificateFormatPkcs7     CertificateFormat = "PKCS7"
	CertificateFormatCA        CertificateFormat = "CA"
	CertificateFormatCABundle  CertificateFormat = "CA_BUNDLE"
	CertificateFormatFullchain CertificateFormat = "FULLCHAIN"
)

// rtrCertificateFormatValues are the values of CertificateFormat, in the order the api lists them.
var rtrCertificateFormatValues = []CertificateFormat{
	"ZIP",
	"CRT",
	"CSR",
	"PKCS7",
	"CA",
	"CA_BUNDLE",
	"FULLCHAIN",
}

// CertificateFormatValues returns the values of CertificateFormat this client knows.
func CertificateFormatValues() []CertificateFormat {
	return append([]CertificateFormat(nil), rtrCertificateFormatValues...)
}

func (v *CertificateFormat) UnmarshalJSON(src []byte) error {
	var value string
	if err := json.Unmarshal(src, &value); err != nil {
		return fmt.Errorf("CertificateFormat: %w", err)
	}
	// a value this client does not know yet is kept as sent rather than failing the whole
	// answer; IsValid tells it apart
	*v = CertificateFormat(value)
	return nil
}

// IsValid reports whether v is one of the values this client knows.
func (v CertificateFormat) IsValid() bool {
	for _, existing := range rtrCertificateFormatValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns a pointer to v, for an optional field.
func (v CertificateFormat) Ptr() *CertificateFormat {
	return &v
}
