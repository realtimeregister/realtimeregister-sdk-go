// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
	"time"
)

// ProcessLog A log message recorded while the process ran
type ProcessLog struct {
	// The date the message was logged
	Date time.Time `json:"date"`
	// The status of the process at the time of the message
	Status string `json:"status"`
	// The log message
	Message string `json:"message"`
}

type _ProcessLog ProcessLog

// NewProcessLog returns a ProcessLog with the properties the api requires, and no
// other: a property left unset is not sent.
func NewProcessLog(date time.Time, status string, message string) *ProcessLog {
	this := ProcessLog{}
	this.Date = date
	this.Status = status
	this.Message = message
	return &this
}

// GetDate returns the Date field value
func (o *ProcessLog) GetDate() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}

	return o.Date
}

// GetStatus returns the Status field value
func (o *ProcessLog) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Status
}

// GetMessage returns the Message field value
func (o *ProcessLog) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Message
}

func (o ProcessLog) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o ProcessLog) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["date"] = o.Date
	toSerialize["status"] = o.Status
	toSerialize["message"] = o.Message
	return toSerialize, nil
}

func (o *ProcessLog) UnmarshalJSON(data []byte) (err error) {
	varProcessLog := _ProcessLog{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varProcessLog)

	if err != nil {
		return err
	}

	*o = ProcessLog(varProcessLog)

	return err
}
