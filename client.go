// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	jsonCheck = regexp.MustCompile(`(?i:(?:application|text)/(?:[^;]+\+)?json)`)
)

// Client is a client of the Realtime Register api, made by New: one field per group of
// operations, as the api reference groups them. It is safe for concurrent use; build one and
// share it.
type Client struct {
	cfg    *configuration
	common service // Reuse a single struct instead of allocating one for each service on the heap.

	// customer is the handle the customer-scoped operations act for: they fill it in and
	// take no argument for it. A client speaks for one customer.
	customer string

	// cache answers ExecuteCached; nil when caching is off
	cache CacheProvider

	// ACMEAPI holds the operations the api reference lists under Acme.
	ACMEAPI *ACMEAPIService

	// BrandsAPI holds the operations the api reference lists under Brands.
	BrandsAPI *BrandsAPIService

	// ContactsAPI holds the operations the api reference lists under Contacts.
	ContactsAPI *ContactsAPIService

	// DNSAPI holds the operations the api reference lists under Dns.
	DNSAPI *DNSAPIService

	// DomainsAPI holds the operations the api reference lists under Domains.
	DomainsAPI *DomainsAPIService

	// FinancialAPI holds the operations the api reference lists under Financial.
	FinancialAPI *FinancialAPIService

	// HostsAPI holds the operations the api reference lists under Hosts.
	HostsAPI *HostsAPIService

	// NotificationsAPI holds the operations the api reference lists under Notifications.
	NotificationsAPI *NotificationsAPIService

	// ProcessesAPI holds the operations the api reference lists under Processes.
	ProcessesAPI *ProcessesAPIService

	// ProvidersAPI holds the operations the api reference lists under Providers.
	ProvidersAPI *ProvidersAPIService

	// SitelockAPI holds the operations the api reference lists under Sitelock.
	SitelockAPI *SitelockAPIService

	// SSLAPI holds the operations the api reference lists under Ssl.
	SSLAPI *SSLAPIService
}

type service struct {
	client *Client
}

func newClient(cfg *configuration) *Client {
	c := &Client{}
	c.cfg = cfg
	c.common.client = c

	c.ACMEAPI = (*ACMEAPIService)(&c.common)
	c.BrandsAPI = (*BrandsAPIService)(&c.common)
	c.ContactsAPI = (*ContactsAPIService)(&c.common)
	c.DNSAPI = (*DNSAPIService)(&c.common)
	c.DomainsAPI = (*DomainsAPIService)(&c.common)
	c.FinancialAPI = (*FinancialAPIService)(&c.common)
	c.HostsAPI = (*HostsAPIService)(&c.common)
	c.NotificationsAPI = (*NotificationsAPIService)(&c.common)
	c.ProcessesAPI = (*ProcessesAPIService)(&c.common)
	c.ProvidersAPI = (*ProvidersAPIService)(&c.common)
	c.SitelockAPI = (*SitelockAPIService)(&c.common)
	c.SSLAPI = (*SSLAPIService)(&c.common)

	return c
}

// selectHeaderContentType select a content type from the available list.
func selectHeaderContentType(contentTypes []string) string {
	if len(contentTypes) == 0 {
		return ""
	}
	if contains(contentTypes, "application/json") {
		return "application/json"
	}
	return contentTypes[0] // use the first content type specified in 'consumes'
}

// selectHeaderAccept join all accept types and return
func selectHeaderAccept(accepts []string) string {
	if len(accepts) == 0 {
		return ""
	}

	if contains(accepts, "application/json") {
		return "application/json"
	}

	return strings.Join(accepts, ",")
}

// contains is a case insensitive match, finding needle in a haystack
func contains(haystack []string, needle string) bool {
	for _, a := range haystack {
		if strings.EqualFold(a, needle) {
			return true
		}
	}
	return false
}

// parameterValueToString spells a path parameter, a string or an integer.
func parameterValueToString(obj interface{}, key string) string {
	return fmt.Sprint(obj)
}

// rtrAddQuery adds a query parameter the caller set: value is a pointer to a string, an
// integer, a boolean or a string enum, and nil when it was not set.
func rtrAddQuery(query url.Values, key string, value interface{}) {
	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.IsValid() {
		query.Add(key, fmt.Sprint(v.Interface()))
	}
}

// callAPI sends the request. No answer at all - the connection failed, or the api stopped
// answering - is a *TransportError, and so is a body that breaks off while it is read, which
// keeps the X-Process-Id its headers carried.
func (c *Client) callAPI(request *http.Request) (*http.Response, error) {
	resp, err := c.cfg.httpClient.Do(request)
	if err != nil {
		return nil, &TransportError{APIError: &APIError{error: err.Error()}, err: err}
	}
	resp.Body = &transportBody{body: resp.Body, header: resp.Header}
	return resp, nil
}

// transportBody makes a failure to read an answer's body a *TransportError: the api answered,
// and then stopped.
type transportBody struct {
	body   io.ReadCloser
	header http.Header
}

func (b *transportBody) Read(p []byte) (int, error) {
	n, err := b.body.Read(p)
	if err != nil && err != io.EOF {
		var transport *TransportError
		if !errors.As(err, &transport) {
			err = &TransportError{APIError: &APIError{error: err.Error(), processId: rtrProcessID(b.header)}, err: err}
		}
	}
	return n, err
}

func (b *transportBody) Close() error {
	return b.body.Close()
}

// Customer is the handle this client speaks for, as New was given it: the empty string for
// a client built without one.
func (c *Client) Customer() string {
	return c.customer
}

// rtrCheckPath refuses a path parameter that is "", "." or "..": in the url it is no segment
// at all, dot segments are resolved on the way, and the call would reach another endpoint.
// template is the operation's path ("/domains/{domainName}"), path the same part as built:
// rtrPathSegment keeps a "/" inside a value from adding segments, so they line up.
func rtrCheckPath(template, path string) error {
	names := strings.Split(template, "/")
	values := strings.Split(path, "/")
	if len(names) != len(values) {
		return nil
	}
	for index, name := range names {
		if !strings.HasPrefix(name, "{") {
			continue
		}
		if value := values[index]; value == "" || value == "." || value == ".." {
			return reportError("path parameter %s is %q: a path parameter cannot be empty, \".\" or \"..\"", strings.Trim(name, "{}"), value)
		}
	}
	return nil
}

// rtrPathSegment percent-encodes a path parameter: every byte outside RFC 3986's unreserved
// set (letters, digits, "-", ".", "_", "~"). The server then decodes exactly the argument, as
// one segment: `;`, `=`, `+`, `@` and the like left raw are read as something else by some.
func rtrPathSegment(value string) string {
	const hex = "0123456789ABCDEF"
	var encoded strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~' {
			encoded.WriteByte(c)
		} else {
			encoded.WriteByte('%')
			encoded.WriteByte(hex[c>>4])
			encoded.WriteByte(hex[c&15])
		}
	}
	return encoded.String()
}

// requireCustomer is the configured customer handle, for an operation scoped to one.
func (c *Client) requireCustomer() (string, error) {
	if c.customer == "" {
		return "", reportError("this operation acts for a customer, and the client was built without one: pass the customer handle to New(apiKey, customer)")
	}
	return c.customer, nil
}

// prepareRequest builds the request: postBody, when there is one, goes out as json.
func (c *Client) prepareRequest(
	ctx context.Context,
	path string, method string,
	postBody interface{},
	headerParams map[string]string,
	queryParams url.Values) (localVarRequest *http.Request, err error) {

	var body *bytes.Buffer
	if postBody != nil {
		body = &bytes.Buffer{}
		if err = json.NewEncoder(body).Encode(postBody); err != nil {
			return nil, err
		}
		if headerParams["Content-Type"] == "" {
			headerParams["Content-Type"] = "application/json; charset=utf-8"
		}
	}

	// Setup path and query parameters
	url, err := url.Parse(path)
	if err != nil {
		return nil, err
	}

	// Adding Query Param
	query := url.Query()
	for k, v := range queryParams {
		for _, iv := range v {
			query.Add(k, iv)
		}
	}

	// Encode the parameters.
	url.RawQuery = query.Encode()

	// Generate a new request
	if body != nil {
		localVarRequest, err = http.NewRequest(method, url.String(), body)
	} else {
		localVarRequest, err = http.NewRequest(method, url.String(), nil)
	}
	if err != nil {
		return nil, err
	}

	// add header parameters, if any
	if len(headerParams) > 0 {
		headers := http.Header{}
		for h, v := range headerParams {
			headers[h] = []string{v}
		}
		localVarRequest.Header = headers
	}

	// Add the user agent to the request.
	localVarRequest.Header.Add("User-Agent", c.cfg.userAgent)

	if ctx != nil {
		localVarRequest = localVarRequest.WithContext(ctx)
	}

	for header, value := range c.cfg.defaultHeader {
		localVarRequest.Header.Add(header, value)
	}
	// every header, the api key's included, once they are all in: a control character
	// would end a header and start another (CheckAPIKey)
	if err := rtrCheckHeaders(localVarRequest.Header); err != nil {
		return nil, err
	}
	return localVarRequest, nil
}

// decode reads a json answer into v; an empty body leaves v as it is.
func (c *Client) decode(v interface{}, b []byte, contentType string) error {
	if len(b) == 0 {
		return nil
	}
	if !jsonCheck.MatchString(contentType) {
		return errors.New("undefined response type")
	}
	return rtrUnmarshal(b, v)
}

// rtrUnmarshal is json.Unmarshal with one difference: a number in an untyped value
// (the command of a base Process, Notification.payload, the infoProcess answer) is a
// json.Number - its text as the api sent it - rather than a float64. A float64 turns a
// certificate id into 5.002134211e+09 when formatted and fails a type switch on an
// integer; a json.Number formats as sent and reads exactly with
// Int64() or Float64(). Typed fields are not affected.
func rtrUnmarshal(data []byte, v any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(v); err != nil {
		return err
	}
	// json.Unmarshal refuses anything after the value; so does this
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("json: invalid data after the top-level value")
	}
	return nil
}

// rtrDecodeBase64 reads a `format: byte` answer - the certificate download - into the
// bytes it stands for. The api sends the value base64 encoded, as the body itself
// (`application/octet-stream`) or, should it ever answer json, as a json string; the
// caller wants the certificate, not its encoding. Standard base64 with padding, strictly:
// the line breaks and surrounding whitespace an encoder may add are dropped, anything
// else that is not base64 is an error rather than garbage. The decoded bytes never pass
// through a string conversion, so a zip arrives intact.
func rtrDecodeBase64(body []byte, contentType string) ([]byte, error) {
	if jsonCheck.MatchString(contentType) {
		var text string
		if err := json.Unmarshal(body, &text); err != nil {
			return nil, err
		}
		body = []byte(text)
	}
	compact := bytes.Join(bytes.Fields(body), nil)
	decoded := make([]byte, base64.StdEncoding.DecodedLen(len(compact)))
	n, err := base64.StdEncoding.Strict().Decode(decoded, compact)
	if err != nil {
		return nil, fmt.Errorf("the answer is not base64: %w", err)
	}
	return decoded[:n], nil
}

func strlen(s string) int {
	return utf8.RuneCountInString(s)
}

// APIError is the error every call returns when the api answered with a failure, and the
// base of every other error a call returns: the error of an api error type
// (ObjectExistsError, ValidationError, ...), the *TooManyRequestsError and the
// *TransportError all unwrap to one, so errors.As with an *APIError finds each of them.
// It has the status, the raw body, the body as its type and the process id.
type APIError struct {
	body       []byte
	error      string
	model      interface{}
	processId  *int64
	statusCode int
}

// Error is the status line, and the api's own message where its answer has one.
func (e *APIError) Error() string {
	return e.error
}

// Body returns the answer's body as it was sent: nil when there was no answer.
func (e *APIError) Body() []byte {
	return e.body
}

// Model returns the api's error body as the type its `type` names (a *ObjectExists, say), a
// *SrsDetails for a type this client does not know yet, nil for a body that is empty or no
// api error at all.
func (e *APIError) Model() interface{} {
	return e.model
}

// StatusCode returns the status of the failed answer, 0 when there was none: a
// *TransportError, or a success whose body did not decode.
func (e *APIError) StatusCode() int {
	return e.statusCode
}

// ProcessID returns the X-Process-Id the failed answer carried, and false when it carried
// none. Whether it does depends on how far into the api the request got before it failed - a
// refusal before a process existed (an authentication failure, say) has none, a failure
// after it was created has one, on whatever status. It is the id support needs to trace
// the failure, and the one GetProcess answers for.
func (e *APIError) ProcessID() (int64, bool) {
	if e.processId == nil {
		return 0, false
	}
	return *e.processId, true
}

// TransportError is the error a call returns when no answer came: the connection failed,
// or the api stopped answering within the deadline, before its answer or in the middle of
// it. The api may still have acted on a command it was sent: see the README's "When a
// command's answer is lost". It unwraps to the *APIError every error of a call is (status
// 0, no body) and to the cause, a *url.Error or context.DeadlineExceeded, say:
//
//	var transport *TransportError
//	if errors.As(err, &transport) {
//		// no answer: find out whether the command ran before sending it again
//	}
type TransportError struct {
	*APIError
	err error
}

// Error is the cause's message.
func (e *TransportError) Error() string {
	return e.err.Error()
}

// Unwrap returns the *APIError underneath and the cause, so that errors.As and errors.Is
// find either.
func (e *TransportError) Unwrap() []error {
	return []error{e.APIError, e.err}
}

// rtrAPIError is the error a failed answer becomes, on every path - the plain call, its
// quote twin, the exports - and on every status, declared or not: the api types an error by
// its body's `type`, not by the status, and answers statuses an operation does not declare
// (a registry that is down: 503 ProviderUnavailable). A body that reads as the api's error
// and names a type this client knows is returned as that type's own error, which errors.As
// finds; any other as the *APIError itself, with a *SrsDetails on Model() for a type added
// after this client, and no model for an empty body or one that is no api error.
//
// A 429 is a *TooManyRequestsError whatever its body: the status alone decides.
func rtrAPIError(body []byte, resp *http.Response) error {
	failure := &APIError{
		body:       body,
		error:      resp.Status,
		processId:  rtrProcessID(resp.Header),
		statusCode: resp.StatusCode,
	}
	typed := rtrTypedAPIError(failure)
	if resp.StatusCode == http.StatusTooManyRequests {
		// the concurrency limit, whatever a proxy put in the body (still on Model())
		return &TooManyRequestsError{APIError: failure}
	}
	return typed
}

// rtrTypedAPIError reads the failure's body as the api's error and returns the error of
// its type, or the failure itself; see rtrAPIError.
func rtrTypedAPIError(failure *APIError) error {
	var errorBody SrsDetails
	if len(failure.body) == 0 || rtrUnmarshal(failure.body, &errorBody) != nil || errorBody.GetType() == "" {
		return failure
	}
	failure.model = &errorBody
	if message := errorBody.GetMessage(); message != "" {
		failure.error += ": " + message
	}
	concrete, err := errorBody.Concrete()
	if err != nil {
		// a known type whose own fields do not read: the base, as for an unknown type
		return failure
	}
	failure.model = concrete
	if typed, ok := concrete.(interface{ rtrAPIError(*APIError) error }); ok {
		return typed.rtrAPIError(failure)
	}
	return failure
}

// TooManyRequestsError is the error a call returns on a 429: the command was not run,
// because the customer's concurrent command limit was reached - as many of its commands
// were already running as the limit allows, and the queue that waits for one of them to
// finish was full too. Nothing was done (ProcessID() answers false: no process was created), so
// it is safe to send the same call again once a running command finishes. The api sends no
// body and no Retry-After with it, and the client does not resend on its own. Find it with
// errors.As; it unwraps to the *APIError every error of a call is:
//
//	var busy *TooManyRequestsError
//	if errors.As(err, &busy) {
//		// send it again once one of the customer's running commands has finished
//	}
type TooManyRequestsError struct {
	*APIError
}

// Unwrap returns the *APIError underneath, so that errors.As finds it too.
func (e *TooManyRequestsError) Unwrap() error {
	return e.APIError
}
