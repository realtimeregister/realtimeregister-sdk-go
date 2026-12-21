// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"encoding/json"
	"errors"
	"io"
	"iter"
)

// rtrEntities iterates the elements of a listing answer's `entities` array as they come off
// body, each one raw: the answer is never held whole. Every other key is skipped, wherever it
// sits. The answer is complete when the `]` closing the array has arrived: a body that ends
// before it, between two elements included, ends the iteration with an error.
func rtrEntities(body io.Reader) iter.Seq2[json.RawMessage, error] {
	return func(yield func(json.RawMessage, error) bool) {
		decoder := json.NewDecoder(body)
		if err := rtrExpectDelim(decoder, '{'); err != nil {
			yield(nil, err)
			return
		}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				yield(nil, err)
				return
			}
			if key, ok := keyToken.(string); ok && key == "entities" {
				if err := rtrExpectDelim(decoder, '['); err != nil {
					yield(nil, err)
					return
				}
				for decoder.More() {
					var element json.RawMessage
					if err := decoder.Decode(&element); err != nil {
						yield(nil, err)
						return
					}
					if !yield(element, nil) {
						return
					}
				}
				if err := rtrExpectDelim(decoder, ']'); err != nil {
					yield(nil, err)
				}
				return
			}
			var skip json.RawMessage
			if err := decoder.Decode(&skip); err != nil {
				yield(nil, err)
				return
			}
		}
		if err := rtrExpectDelim(decoder, '}'); err != nil {
			yield(nil, err)
		}
	}
}

// rtrExpectDelim reads the next token and requires it to be delim. More() answers false
// when the read under it fails, so a loop over More() ends the same way at the end of an
// array and at a body that broke off; the token after it tells the two apart.
func rtrExpectDelim(decoder *json.Decoder, delim json.Delim) error {
	token, err := decoder.Token()
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	if err != nil {
		return err
	}
	if token != delim {
		return errors.New("the answer is not a listing: expected " + delim.String() + " in its json")
	}
	return nil
}

// rtrJSONEnd follows the json written through it far enough to tell whether it ended: the
// value it opened is closed. It holds a depth and three flags, whatever the size of the
// export.
type rtrJSONEnd struct {
	io.Writer
	depth                     int
	opened, quoted, backslash bool
}

func (j *rtrJSONEnd) Write(p []byte) (int, error) {
	n, err := j.Writer.Write(p)
	for _, b := range p[:n] {
		switch {
		case j.backslash:
			j.backslash = false
		case j.quoted:
			j.backslash = b == '\\'
			j.quoted = b != '"'
		case b == '"':
			j.quoted = true
		case b == '{' || b == '[':
			j.depth, j.opened = j.depth+1, true
		case b == '}' || b == ']':
			j.depth--
		}
	}
	return n, err
}

func (j *rtrJSONEnd) ended() bool { return j.opened && j.depth == 0 && !j.quoted }
