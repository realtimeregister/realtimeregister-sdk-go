// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// BrandTemplatePreview A brand template rendered with example data
type BrandTemplatePreview struct {
	// The rendered subject, in case of a mail template
	Subject *string `json:"subject,omitempty"`
	// The rendered HTML
	HTML *string `json:"html,omitempty"`
	// The rendered plain text, in case of a mail template
	Text *string `json:"text,omitempty"`
}

// NewBrandTemplatePreview returns a BrandTemplatePreview with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBrandTemplatePreview() *BrandTemplatePreview {
	this := BrandTemplatePreview{}
	return &this
}

// GetSubject returns the Subject field value if set, zero value otherwise.
func (o *BrandTemplatePreview) GetSubject() string {
	if o == nil || isNil(o.Subject) {
		var ret string
		return ret
	}
	return *o.Subject
}

// GetHTML returns the HTML field value if set, zero value otherwise.
func (o *BrandTemplatePreview) GetHTML() string {
	if o == nil || isNil(o.HTML) {
		var ret string
		return ret
	}
	return *o.HTML
}

// GetText returns the Text field value if set, zero value otherwise.
func (o *BrandTemplatePreview) GetText() string {
	if o == nil || isNil(o.Text) {
		var ret string
		return ret
	}
	return *o.Text
}

func (o BrandTemplatePreview) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BrandTemplatePreview) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Subject) {
		toSerialize["subject"] = o.Subject
	}
	if !isNil(o.HTML) {
		toSerialize["html"] = o.HTML
	}
	if !isNil(o.Text) {
		toSerialize["text"] = o.Text
	}
	return toSerialize, nil
}
