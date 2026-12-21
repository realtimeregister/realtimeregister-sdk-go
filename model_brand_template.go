// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// BrandTemplate A brand template
type BrandTemplate struct {
	// List of contexts in which this template can be used, "base" is the default, other contexts specify specific registries with a different base template
	Contexts []string `json:"contexts"`
	// The handle of the brand the template belongs to
	Brand *string `json:"brand,omitempty"`
	// The name of the template
	Name BrandTemplateName `json:"name"`
	// The subject, in case of a mail template
	Subject *string `json:"subject,omitempty"`
	// The plain text template, in case of a mail template
	Text *string `json:"text,omitempty"`
	// The HTML template
	HTML *string `json:"html,omitempty"`
	// Media embedded in the template, keyed by name
	Media map[string]BrandTemplateMedia `json:"media,omitempty"`
}

type _BrandTemplate BrandTemplate

// NewBrandTemplate returns a BrandTemplate with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBrandTemplate(contexts []string, name BrandTemplateName) *BrandTemplate {
	this := BrandTemplate{}
	this.Contexts = contexts
	this.Name = name
	return &this
}

// GetContexts returns the Contexts field value
func (o *BrandTemplate) GetContexts() []string {
	if o == nil {
		var ret []string
		return ret
	}

	return o.Contexts
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *BrandTemplate) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetName returns the Name field value
func (o *BrandTemplate) GetName() BrandTemplateName {
	if o == nil {
		var ret BrandTemplateName
		return ret
	}

	return o.Name
}

// GetSubject returns the Subject field value if set, zero value otherwise.
func (o *BrandTemplate) GetSubject() string {
	if o == nil || isNil(o.Subject) {
		var ret string
		return ret
	}
	return *o.Subject
}

// GetText returns the Text field value if set, zero value otherwise.
func (o *BrandTemplate) GetText() string {
	if o == nil || isNil(o.Text) {
		var ret string
		return ret
	}
	return *o.Text
}

// GetHTML returns the HTML field value if set, zero value otherwise.
func (o *BrandTemplate) GetHTML() string {
	if o == nil || isNil(o.HTML) {
		var ret string
		return ret
	}
	return *o.HTML
}

// GetMedia returns the Media field value if set, zero value otherwise.
func (o *BrandTemplate) GetMedia() map[string]BrandTemplateMedia {
	if o == nil || isNil(o.Media) {
		var ret map[string]BrandTemplateMedia
		return ret
	}
	return o.Media
}

func (o BrandTemplate) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BrandTemplate) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["contexts"] = o.Contexts
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	toSerialize["name"] = o.Name
	if !isNil(o.Subject) {
		toSerialize["subject"] = o.Subject
	}
	if !isNil(o.Text) {
		toSerialize["text"] = o.Text
	}
	if !isNil(o.HTML) {
		toSerialize["html"] = o.HTML
	}
	if !isNil(o.Media) {
		toSerialize["media"] = o.Media
	}
	return toSerialize, nil
}

func (o *BrandTemplate) UnmarshalJSON(data []byte) (err error) {
	varBrandTemplate := _BrandTemplate{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varBrandTemplate)

	if err != nil {
		return err
	}

	*o = BrandTemplate(varBrandTemplate)

	return err
}
