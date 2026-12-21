// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// UpdateNotificationScheduleCommand The command of a notificationSchedule update process.
type UpdateNotificationScheduleCommand struct {
	ID       int64                 `json:"id"`
	Schedule *NotificationSchedule `json:"schedule,omitempty"`
	// The offset of the period start date, in days
	PeriodStartOffset *int32 `json:"periodStartOffset,omitempty"`
	// The offset of the period end date, in days
	PeriodEndOffset *int32 `json:"periodEndOffset,omitempty"`
}

type _UpdateNotificationScheduleCommand UpdateNotificationScheduleCommand

// NewUpdateNotificationScheduleCommand returns a UpdateNotificationScheduleCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateNotificationScheduleCommand(iD int64) *UpdateNotificationScheduleCommand {
	this := UpdateNotificationScheduleCommand{}
	this.ID = iD
	return &this
}

// GetID returns the ID field value
func (o *UpdateNotificationScheduleCommand) GetID() int64 {
	if o == nil {
		var ret int64
		return ret
	}

	return o.ID
}

// GetSchedule returns the Schedule field value if set, zero value otherwise.
func (o *UpdateNotificationScheduleCommand) GetSchedule() NotificationSchedule {
	if o == nil || isNil(o.Schedule) {
		var ret NotificationSchedule
		return ret
	}
	return *o.Schedule
}

// GetPeriodStartOffset returns the PeriodStartOffset field value if set, zero value otherwise.
func (o *UpdateNotificationScheduleCommand) GetPeriodStartOffset() int32 {
	if o == nil || isNil(o.PeriodStartOffset) {
		var ret int32
		return ret
	}
	return *o.PeriodStartOffset
}

// GetPeriodEndOffset returns the PeriodEndOffset field value if set, zero value otherwise.
func (o *UpdateNotificationScheduleCommand) GetPeriodEndOffset() int32 {
	if o == nil || isNil(o.PeriodEndOffset) {
		var ret int32
		return ret
	}
	return *o.PeriodEndOffset
}

func (o UpdateNotificationScheduleCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateNotificationScheduleCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["id"] = o.ID
	if !isNil(o.Schedule) {
		toSerialize["schedule"] = o.Schedule
	}
	if !isNil(o.PeriodStartOffset) {
		toSerialize["periodStartOffset"] = o.PeriodStartOffset
	}
	if !isNil(o.PeriodEndOffset) {
		toSerialize["periodEndOffset"] = o.PeriodEndOffset
	}
	return toSerialize, nil
}

func (o *UpdateNotificationScheduleCommand) UnmarshalJSON(data []byte) (err error) {
	varUpdateNotificationScheduleCommand := _UpdateNotificationScheduleCommand{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varUpdateNotificationScheduleCommand)

	if err != nil {
		return err
	}

	*o = UpdateNotificationScheduleCommand(varUpdateNotificationScheduleCommand)

	return err
}
