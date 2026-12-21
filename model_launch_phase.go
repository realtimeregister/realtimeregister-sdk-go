// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// LaunchPhase A launch phase available for the TLD
type LaunchPhase struct {
	// Name of the launch phase
	Phase string `json:"phase"`
	// The date the launch phase starts
	StartDate time.Time `json:"startDate"`
	// The date the launch phase ends
	EndDate *time.Time `json:"endDate,omitempty"`
}

type _LaunchPhase LaunchPhase

// NewLaunchPhase returns a LaunchPhase with the properties the api requires, and no
// other: a property left unset is not sent.
func NewLaunchPhase(phase string, startDate time.Time) *LaunchPhase {
	this := LaunchPhase{}
	this.Phase = phase
	this.StartDate = startDate
	return &this
}

// GetPhase returns the Phase field value
func (o *LaunchPhase) GetPhase() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Phase
}

// GetStartDate returns the StartDate field value
func (o *LaunchPhase) GetStartDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.StartDate
}

// GetEndDate returns the EndDate field value if set, zero value otherwise.
func (o *LaunchPhase) GetEndDate() time.Time {
	if o == nil || isNil(o.EndDate) {
		var ret time.Time
		return ret
	}
	return *o.EndDate
}

func (o LaunchPhase) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o LaunchPhase) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["phase"] = o.Phase
	toSerialize["startDate"] = o.StartDate
	if !isNil(o.EndDate) {
		toSerialize["endDate"] = o.EndDate
	}
	return toSerialize, nil
}

func (o *LaunchPhase) UnmarshalJSON(data []byte) (err error) {
	varLaunchPhase := _LaunchPhase{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varLaunchPhase)

	if err != nil {
		return err
	}

	*o = LaunchPhase(varLaunchPhase)

	return err
}
