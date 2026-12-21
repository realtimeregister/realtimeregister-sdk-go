// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// SiteLockSSOResponse A single sign-on SiteLock url.
type SiteLockSSOResponse struct {
	// The url to sign on to SiteLock with
	URL string `json:"url"`
}

type _SiteLockSsoResponse SiteLockSSOResponse

// NewSiteLockSSOResponse returns a SiteLockSSOResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSiteLockSSOResponse(uRL string) *SiteLockSSOResponse {
	this := SiteLockSSOResponse{}
	this.URL = uRL
	return &this
}

// GetURL returns the URL field value
func (o *SiteLockSSOResponse) GetURL() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.URL
}

func (o SiteLockSSOResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SiteLockSSOResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["url"] = o.URL
	return toSerialize, nil
}

func (o *SiteLockSSOResponse) UnmarshalJSON(data []byte) (err error) {
	varSiteLockSsoResponse := _SiteLockSsoResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varSiteLockSsoResponse)

	if err != nil {
		return err
	}

	*o = SiteLockSSOResponse(varSiteLockSsoResponse)

	return err
}
