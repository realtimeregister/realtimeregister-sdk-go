// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"net/http"
	"strconv"
	"strings"
)

// ProcessResponse is what Execute returns for a command that starts a process: the
// decoded body together with the two things only the status and the headers carry. The
// *http.Response, Execute's second return, still holds the raw answer. CancelProcess and
// RetrieveDNSZone answer one too, with no process id: Async alone tells accepted from done.
//
// ProcessID is a pointer, nil when absent, with a GetProcessID like every model's
// optional field, so that "no process id" stays distinguishable from process 0. Result is a pointer for the same reason: nil when the answer carried no body.
//
// ProcessID is the first X-Process-Id value (the name in any case), up to a comma, trimmed
// of ASCII whitespace: one or more ASCII digits within a signed 64-bit integer. Anything
// else is nil, never an error for a call that otherwise succeeded.
type ProcessResponse[T any] struct {
	// ProcessID is the X-Process-Id header, parsed: the id that ties the notifications
	// and GET /processes/{processId} to this call. nil when the answer carried none.
	ProcessID *int64
	// Async is true when the API answered 202: it accepted the command and a notification
	// follows. false on 200 and 201 - which does not on its own prove that the process
	// has completed: some commands answer 200 while their process still runs.
	Async bool
	// Result is the decoded body. Always nil for a command that answers without one
	// (ProcessResponse[struct{}]), and nil for a status that carries no body although the
	// command declares one, rather than an error.
	Result *T
}

// GetProcessID returns the process id, or 0 when the answer carried none. Check
// ProcessID for nil where 0 and absent have to be told apart.
func (p *ProcessResponse[T]) GetProcessID() int64 {
	if p == nil || p.ProcessID == nil {
		return 0
	}
	return *p.ProcessID
}

// rtrProcessID reads X-Process-Id off a response, a success or a failure alike, by the
// rule on ProcessResponse. Header.Get canonicalizes the name and hands over the first
// value.
func rtrProcessID(header http.Header) *int64 {
	value, _, _ := strings.Cut(header.Get("X-Process-Id"), ",")
	value = strings.Trim(value, " \t\n\v\f\r")
	if value == "" {
		return nil
	}
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return nil
		}
	}
	// digits only by now, so ParseInt fails on nothing but overflow
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil
	}
	return &id
}
