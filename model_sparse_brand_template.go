// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
)

// SparseBrandTemplate A brand template
//
// The shape a `fields` selection answers with: BrandTemplate with every property optional. Only the guarantee differs - the properties, their types and their documentation are the same. Ask without `fields` to get a full BrandTemplate and its guarantees back.
type SparseBrandTemplate struct {
	// List of contexts in which this template can be used, "base" is the default, other contexts specify specific registries with a different base template
	Contexts []string `json:"contexts,omitempty"`
	// The handle of the brand the template belongs to
	Brand *string `json:"brand,omitempty"`
	// The name of the template
	Name *BrandTemplateName `json:"name,omitempty"`
	// The subject, in case of a mail template
	Subject *string `json:"subject,omitempty"`
	// The plain text template, in case of a mail template
	Text *string `json:"text,omitempty"`
	// The HTML template
	HTML *string `json:"html,omitempty"`
	// Media embedded in the template, keyed by name
	Media map[string]BrandTemplateMedia `json:"media,omitempty"`
}

// NewSparseBrandTemplate returns a SparseBrandTemplate with the properties the api requires, and no
// other: a property left unset is not sent.
func NewSparseBrandTemplate() *SparseBrandTemplate {
	this := SparseBrandTemplate{}
	return &this
}

// GetContexts returns the Contexts field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetContexts() []string {
	if o == nil || isNil(o.Contexts) {
		var ret []string
		return ret
	}
	return o.Contexts
}

// GetBrand returns the Brand field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetBrand() string {
	if o == nil || isNil(o.Brand) {
		var ret string
		return ret
	}
	return *o.Brand
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetName() BrandTemplateName {
	if o == nil || isNil(o.Name) {
		var ret BrandTemplateName
		return ret
	}
	return *o.Name
}

// GetSubject returns the Subject field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetSubject() string {
	if o == nil || isNil(o.Subject) {
		var ret string
		return ret
	}
	return *o.Subject
}

// GetText returns the Text field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetText() string {
	if o == nil || isNil(o.Text) {
		var ret string
		return ret
	}
	return *o.Text
}

// GetHTML returns the HTML field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetHTML() string {
	if o == nil || isNil(o.HTML) {
		var ret string
		return ret
	}
	return *o.HTML
}

// GetMedia returns the Media field value if set, zero value otherwise.
func (o *SparseBrandTemplate) GetMedia() map[string]BrandTemplateMedia {
	if o == nil || isNil(o.Media) {
		var ret map[string]BrandTemplateMedia
		return ret
	}
	return o.Media
}

func (o SparseBrandTemplate) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o SparseBrandTemplate) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Contexts) {
		toSerialize["contexts"] = o.Contexts
	}
	if !isNil(o.Brand) {
		toSerialize["brand"] = o.Brand
	}
	if !isNil(o.Name) {
		toSerialize["name"] = o.Name
	}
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
