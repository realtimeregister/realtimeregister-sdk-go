// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"encoding/json"
)

// QuoteResponse Response containing a price quote.
type QuoteResponse struct {
	// The command that was quoted
	Command string `json:"command"`
	// The quote for the command
	Quote Quote `json:"quote"`
}

type _QuoteResponse QuoteResponse

// NewQuoteResponse returns a QuoteResponse with the properties the api requires, and no
// other: a property left unset is not sent.
func NewQuoteResponse(command string, quote Quote) *QuoteResponse {
	this := QuoteResponse{}
	this.Command = command
	this.Quote = quote
	return &this
}

// GetCommand returns the Command field value
func (o *QuoteResponse) GetCommand() string {
	if o == nil {
		var ret string
		return ret
	}

	return o.Command
}

// SetCommand sets field value
func (o *QuoteResponse) SetCommand(v string) {
	o.Command = v
}

// GetQuote returns the Quote field value
func (o *QuoteResponse) GetQuote() Quote {
	if o == nil {
		var ret Quote
		return ret
	}

	return o.Quote
}

// SetQuote sets field value
func (o *QuoteResponse) SetQuote(v Quote) {
	o.Quote = v
}

func (o QuoteResponse) MarshalJSON() ([]byte, error) {
	toSerialize, err := o.toMap()
	if err != nil {
		return []byte{}, err
	}
	return json.Marshal(toSerialize)
}

func (o QuoteResponse) toMap() (map[string]interface{}, error) {
	toSerialize := map[string]interface{}{}
	toSerialize["command"] = o.Command
	toSerialize["quote"] = o.Quote
	return toSerialize, nil
}

func (o *QuoteResponse) UnmarshalJSON(data []byte) (err error) {
	varQuoteResponse := _QuoteResponse{}

	// a field this client does not know is ignored, not an error: the api may add one
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber() // as rtrUnmarshal: an untyped number is a json.Number
	err = decoder.Decode(&varQuoteResponse)

	if err != nil {
		return err
	}

	*o = QuoteResponse(varQuoteResponse)

	return err
}
