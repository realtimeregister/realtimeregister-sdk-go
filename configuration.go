// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"net/http"
)

// configuration is what New builds a Client from: where it sends, how and as whom.
type configuration struct {
	// serverURL is the api's base url, without a slash at the end: every path starts with one
	serverURL     string
	userAgent     string
	defaultHeader map[string]string
	httpClient    *http.Client
}

func newConfiguration() *configuration {
	return &configuration{
		defaultHeader: map[string]string{},
		userAgent:     "rtr-go/0.1.0",
		httpClient:    http.DefaultClient,
	}
}
