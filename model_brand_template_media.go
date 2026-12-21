// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// BrandTemplateMedia Media embedded in a brand template
type BrandTemplateMedia struct {
	// The name of the media, used to reference it from the template
	Name string `json:"name"`
	// The media type of the media
	Mimetype string `json:"mimetype"`
	// The size of the media in bytes
	Size int32 `json:"size"`
	// The URL the media is served from
	URL string `json:"url"`
}

type _BrandTemplateMedia BrandTemplateMedia

// NewBrandTemplateMedia returns a BrandTemplateMedia with the properties the api requires, and no
// other: a property left unset is not sent.
func NewBrandTemplateMedia(name string, mimetype string, size int32, uRL string) *BrandTemplateMedia {
	this := BrandTemplateMedia{}
	this.Name = name
	this.Mimetype = mimetype
	this.Size = size
	this.URL = uRL
	return &this
}

// GetName returns the Name field value
func (o *BrandTemplateMedia) GetName() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Name
}

// GetMimetype returns the Mimetype field value
func (o *BrandTemplateMedia) GetMimetype() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Mimetype
}

// GetSize returns the Size field value
func (o *BrandTemplateMedia) GetSize() int32 {
	if o == nil {
		var ret int32
		return ret
	}

	return o.Size
}

// GetURL returns the URL field value
func (o *BrandTemplateMedia) GetURL() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.URL
}

func (o BrandTemplateMedia) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o BrandTemplateMedia) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["name"] = o.Name
	toSerialize["mimetype"] = o.Mimetype
	toSerialize["size"] = o.Size
	toSerialize["url"] = o.URL
	return toSerialize, nil
}

func (o *BrandTemplateMedia) UnmarshalJSON(data []byte) (err error) {
	varBrandTemplateMedia := _BrandTemplateMedia{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varBrandTemplateMedia)

	if err != nil {
		return err
	}

	*o = BrandTemplateMedia(varBrandTemplateMedia)

	return err
}
