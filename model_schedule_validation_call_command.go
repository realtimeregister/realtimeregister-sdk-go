// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ScheduleValidationCallCommand Command to schedule a validation call.
type ScheduleValidationCallCommand struct {
	// The date and time to schedule the validation call at
	Date time.Time `json:"date"`
}

type _ScheduleValidationCallCommand ScheduleValidationCallCommand

// NewScheduleValidationCallCommand returns a ScheduleValidationCallCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewScheduleValidationCallCommand(date time.Time) *ScheduleValidationCallCommand {
	this := ScheduleValidationCallCommand{}
	this.Date = date
	return &this
}

// GetDate returns the Date field value
func (o *ScheduleValidationCallCommand) GetDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Date
}

// SetDate sets field value
func (o *ScheduleValidationCallCommand) SetDate(v time.Time) {
	o.Date = v
}

func (o ScheduleValidationCallCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ScheduleValidationCallCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["date"] = o.Date
	return toSerialize, nil
}

func (o *ScheduleValidationCallCommand) UnmarshalJSON(data []byte) (err error) {
	varScheduleValidationCallCommand := _ScheduleValidationCallCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varScheduleValidationCallCommand)

	if err != nil {
		return err
	}

	*o = ScheduleValidationCallCommand(varScheduleValidationCallCommand)

	return err
}
