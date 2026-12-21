// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// CreateNotificationScheduleCommand The command of a notificationSchedule create process.
type CreateNotificationScheduleCommand struct {
	EventType string               `json:"eventType"`
	Schedule  NotificationSchedule `json:"schedule"`
	// The offset of the period start date, in days
	PeriodStartOffset int32 `json:"periodStartOffset"`
	// The offset of the period end date, in days
	PeriodEndOffset int32 `json:"periodEndOffset"`
}

type _CreateNotificationScheduleCommand CreateNotificationScheduleCommand

// NewCreateNotificationScheduleCommand returns a CreateNotificationScheduleCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewCreateNotificationScheduleCommand(eventType string, schedule NotificationSchedule, periodStartOffset int32, periodEndOffset int32) *CreateNotificationScheduleCommand {
	this := CreateNotificationScheduleCommand{}
	this.EventType = eventType
	this.Schedule = schedule
	this.PeriodStartOffset = periodStartOffset
	this.PeriodEndOffset = periodEndOffset
	return &this
}

// GetEventType returns the EventType field value
func (o *CreateNotificationScheduleCommand) GetEventType() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.EventType
}

// GetSchedule returns the Schedule field value
func (o *CreateNotificationScheduleCommand) GetSchedule() NotificationSchedule {
	if o == nil {
		var ret NotificationSchedule
		return ret
	}

	return o.Schedule
}

// GetPeriodStartOffset returns the PeriodStartOffset field value
func (o *CreateNotificationScheduleCommand) GetPeriodStartOffset() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.PeriodStartOffset
}

// GetPeriodEndOffset returns the PeriodEndOffset field value
func (o *CreateNotificationScheduleCommand) GetPeriodEndOffset() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.PeriodEndOffset
}

func (o CreateNotificationScheduleCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o CreateNotificationScheduleCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["eventType"] = o.EventType
	toSerialize["schedule"] = o.Schedule
	toSerialize["periodStartOffset"] = o.PeriodStartOffset
	toSerialize["periodEndOffset"] = o.PeriodEndOffset
	return toSerialize, nil
}

func (o *CreateNotificationScheduleCommand) UnmarshalJSON(data []byte) (err error) {
	varCreateNotificationScheduleCommand := _CreateNotificationScheduleCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varCreateNotificationScheduleCommand)

	if err != nil {
		return err
	}

	*o = CreateNotificationScheduleCommand(varCreateNotificationScheduleCommand)

	return err
}
