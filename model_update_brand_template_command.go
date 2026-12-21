// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// UpdateBrandTemplateCommand Command to update a brand template.
type UpdateBrandTemplateCommand struct {
	// The subject, in case of a mail template
	Subject *string `json:"subject,omitempty"`
	// The plain text template, in case of a mail template
	Text *string `json:"text,omitempty"`
	// The HTML template
	HTML *string `json:"html,omitempty"`
}

// NewUpdateBrandTemplateCommand returns a UpdateBrandTemplateCommand with the properties the api requires, and no
// other: a property left unset is not sent.
func NewUpdateBrandTemplateCommand() *UpdateBrandTemplateCommand {
	this := UpdateBrandTemplateCommand{}
	return &this
}

// GetSubject returns the Subject field value if set, zero value otherwise.
func (o *UpdateBrandTemplateCommand) GetSubject() string {
	if o == nil || isNil(o.Subject) {
		var ret string
		return ret
	}
	return *o.Subject
}

// SetSubject sets the Subject field.
func (o *UpdateBrandTemplateCommand) SetSubject(v string) {
	o.Subject = &v
}

// GetText returns the Text field value if set, zero value otherwise.
func (o *UpdateBrandTemplateCommand) GetText() string {
	if o == nil || isNil(o.Text) {
		var ret string
		return ret
	}
	return *o.Text
}

// SetText sets the Text field.
func (o *UpdateBrandTemplateCommand) SetText(v string) {
	o.Text = &v
}

// GetHTML returns the HTML field value if set, zero value otherwise.
func (o *UpdateBrandTemplateCommand) GetHTML() string {
	if o == nil || isNil(o.HTML) {
		var ret string
		return ret
	}
	return *o.HTML
}

// SetHTML sets the HTML field.
func (o *UpdateBrandTemplateCommand) SetHTML(v string) {
	o.HTML = &v
}

func (o UpdateBrandTemplateCommand) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o UpdateBrandTemplateCommand) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Subject) {
		toSerialize["subject"] = o.Subject
	}
	if !isNil(o.Text) {
		toSerialize["text"] = o.Text
	}
	if !isNil(o.HTML) {
		toSerialize["html"] = o.HTML
	}
	return toSerialize, nil
}
