// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// The deadlines a client applies unless WithTimeouts says otherwise. net/http's own client has
// none, and a stalled api would hang the caller forever.
const (
	// DefaultReadTimeout is the deadline for a read - any GET that is not an export.
	DefaultReadTimeout = time.Minute
	// DefaultWriteTimeout is the deadline for a write - POST, PUT, PATCH, DELETE.
	// Five minutes, because a command can be doing real work at a registry rather than
	// just answering.
	DefaultWriteTimeout = 5 * time.Minute
	// DefaultExportTimeout is the deadline for an export, Export or ExportTo on a listing.
	// One hour: an export is every matching record in one response, and how long that
	// takes is the size of the estate, not a sign of trouble.
	DefaultExportTimeout = time.Hour
	// DefaultConnectTimeout is how long to wait for the connection itself: the dial, and
	// the TLS handshake after it.
	DefaultConnectTimeout = 10 * time.Second
)

// Timeouts are the deadlines a client applies, by the kind of call; WithTimeouts sets them. A
// zero duration disables that deadline.
//
// Each is an idle deadline: it fires when the api stops delivering, for the headers or
// in the middle of the body, not when a healthy transfer runs long, which is what a
// streamed export depends on. Connect bounds the dial, and the TLS handshake after it on
// its own. The call's context ends a wait as well, whichever comes first.
type Timeouts struct {
	Read    time.Duration
	Write   time.Duration
	Export  time.Duration
	Connect time.Duration
}

// DefaultTimeouts returns the deadlines a client uses when none are given.
func DefaultTimeouts() Timeouts {
	return Timeouts{
		Read:    DefaultReadTimeout,
		Write:   DefaultWriteTimeout,
		Export:  DefaultExportTimeout,
		Connect: DefaultConnectTimeout,
	}
}

// rtrExportKey marks the context of an export's request: an export takes the export
// deadline, and its call site says so (rtrExportContext).
type rtrExportKey struct{}

func rtrExportContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, rtrExportKey{}, true)
}

// perKindTransport applies the deadline of the request's kind: a write for every method but
// GET, an export where the request's context says it is one, a read otherwise. It is an idle
// deadline, for the headers and then for each read of the body.
type perKindTransport struct {
	next     http.RoundTripper
	timeouts Timeouts
}

func (t *perKindTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	idle := t.timeouts.Read
	if request.Method != http.MethodGet {
		idle = t.timeouts.Write
	} else if export, _ := request.Context().Value(rtrExportKey{}).(bool); export {
		idle = t.timeouts.Export
	}
	if idle <= 0 {
		return t.next.RoundTrip(request)
	}
	ctx, cancel := context.WithCancel(request.Context())
	timer := time.AfterFunc(idle, cancel)
	response, err := t.next.RoundTrip(request.WithContext(ctx))
	if !timer.Stop() {
		// the headers did not come in time; a response that came at the same moment is dropped
		if err == nil {
			response.Body.Close()
		}
		cancel()
		return nil, fmt.Errorf("the api stopped answering: no answer for %s: %w", idle, context.DeadlineExceeded)
	}
	if err != nil {
		cancel()
		return nil, err
	}
	response.Body = &idleBody{body: response.Body, idle: idle, cancel: cancel}
	return response, nil
}

// idleBody applies the deadline to each read of a body: the one on the headers stops when
// they arrive, and a body that stalls after them would otherwise hang the caller. The time
// a caller takes between reads does not count.
type idleBody struct {
	body    io.ReadCloser
	idle    time.Duration
	cancel  context.CancelFunc
	expired atomic.Bool
}

func (b *idleBody) Read(p []byte) (int, error) {
	timer := time.AfterFunc(b.idle, func() {
		b.expired.Store(true)
		b.cancel()
	})
	n, err := b.body.Read(p)
	timer.Stop()
	if err != nil && b.expired.Load() {
		return n, fmt.Errorf("the api stopped answering: no data for %s: %w", b.idle, context.DeadlineExceeded)
	}
	if err != nil {
		// at the end of the body the connection is back in the pool by now
		b.cancel()
	}
	return n, err
}

func (b *idleBody) Close() error {
	defer b.cancel()
	return b.body.Close()
}

// CheckAPIKey says whether an api key can be sent: it goes out in the Authorization
// header, and a control character in it (U+0000-U+001F, U+007F) - CR or LF above all -
// would end that header where it stands. Written raw, a key of "k\r\nX-Evil: 1" arrives
// as a header of its own, and the newline a key read from a file keeps ends the headers
// there. The error names the character and where it is, never the key: an error ends up
// in a log. New refuses such a key with this error.
func CheckAPIKey(apiKey string) error {
	if at, length, control := rtrFirstControl(apiKey); at >= 0 {
		return errors.New("the api key contains a control character (" + rtrDescribeControl(control, at, length) +
			"): it goes out in the Authorization header, where a line break ends the header and starts another, " +
			"so it is refused and nothing was sent. A key read from a file or an environment variable often " +
			"ends in a newline - trim it")
	}
	return nil
}

// rtrCheckHeaders refuses a request whose headers hold a control character, checked where
// the request is built: net/http's own refusal comes only at send time, quoting the
// header's name in a transport error. The Authorization value is "ApiKey <key>": its
// position is counted in the key, as CheckAPIKey counts it.
func rtrCheckHeaders(header http.Header) error {
	for name, values := range header {
		for _, value := range values {
			at, length, control := rtrFirstControl(value)
			if at < 0 {
				continue
			}
			if http.CanonicalHeaderKey(name) == "Authorization" {
				if prefix, key, found := strings.Cut(value, " "); found && !strings.ContainsFunc(prefix, rtrIsControl) {
					return CheckAPIKey(key)
				}
				return CheckAPIKey(value)
			}
			return fmt.Errorf("the %s header contains a control character (%s): a line break in a header "+
				"ends it and starts another, so nothing was sent", name, rtrDescribeControl(control, at, length))
		}
	}
	return nil
}

func rtrIsControl(char rune) bool { return char < 0x20 || char == 0x7f }

// rtrFirstControl is the position of the first control character in value, counted in
// characters, with the value's length and the character; -1 when there is none.
func rtrFirstControl(value string) (at, length int, control rune) {
	at = -1
	for _, char := range value {
		if at < 0 && rtrIsControl(char) {
			at, control = length, char
		}
		length++
	}
	return at, length, control
}

func rtrDescribeControl(control rune, at, length int) string {
	name := map[rune]string{'\r': "a carriage return, ", '\n': "a line feed, ", '\t': "a tab, ", 0: "a NUL, "}[control]
	return fmt.Sprintf("%sU+%04X at position %d of %d", name, control, at, length)
}

// Environment is where a client sends its requests: WithEnvironment chooses it.
type Environment string

const (
	// EnvironmentProduction is the api itself, and where a client goes unless told otherwise.
	EnvironmentProduction Environment = "https://api.yoursrs.com/v2"
	// EnvironmentOTE is OT&E, the test environment, with api keys of its own.
	EnvironmentOTE Environment = "https://api.yoursrs-ote.com/v2"
)

// Option chooses where a client goes and how: the environment, the deadlines, the cache,
// and layers around its http transport for a logger, a proxy or a test double.
type Option func(*options)

type options struct {
	baseURL    string
	timeouts   Timeouts
	middleware []func(http.RoundTripper) http.RoundTripper
	proxy      func(*http.Request) (*url.URL, error)
	cache      CacheProvider
}

// WithEnvironment sends the client's requests to environment instead of production.
func WithEnvironment(environment Environment) Option {
	return func(options *options) { options.baseURL = string(environment) }
}

// WithBaseURL sends the client's requests to baseURL, a server of your own such as a test
// double.
func WithBaseURL(baseURL string) Option {
	return func(options *options) { options.baseURL = baseURL }
}

// WithTimeouts replaces the deadlines, all four: start from DefaultTimeouts() to change one.
func WithTimeouts(timeouts Timeouts) Option {
	return func(options *options) { options.timeouts = timeouts }
}

// WithMiddleware wraps the client's transport; the first layer given sees a request first. The
// deadlines sit inside it, out of a layer's reach. A layer that retries does send a command
// again, so leave retries to reads.
func WithMiddleware(layers ...func(http.RoundTripper) http.RoundTripper) Option {
	return func(options *options) { options.middleware = append(options.middleware, layers...) }
}

// RoundTripperFunc is a function as an http.RoundTripper, the shape of a WithMiddleware layer.
type RoundTripperFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls the function.
func (f RoundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// WithProxy names the proxy per request, in place of http.ProxyFromEnvironment.
func WithProxy(proxy func(*http.Request) (*url.URL, error)) Option {
	return func(options *options) { options.proxy = proxy }
}

// WithCache answers ExecuteCached from provider, in place of the client's own in-memory
// cache: a store several clients or processes share, say. nil turns caching off, and
// ExecuteCached then always asks the api.
func WithCache(provider CacheProvider) Option {
	return func(options *options) { options.cache = provider }
}

// New builds a client that authenticates with apiKey and speaks for customer, the handle
// the customer-scoped operations act for; a client speaks for one customer, so build a
// second for another. customer may be empty for a client that only calls operations that
// act for no customer.
//
// An empty key is refused, and so is a key holding a control character, with CheckAPIKey's
// error: nothing is built and nothing is sent. The client talks to production unless an
// option says otherwise.
func New(apiKey string, customer string, opts ...Option) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("an api key is required")
	}
	if err := CheckAPIKey(apiKey); err != nil {
		return nil, err
	}
	chosen := options{
		baseURL:  string(EnvironmentProduction),
		timeouts: DefaultTimeouts(),
		proxy:    http.ProxyFromEnvironment,
		cache:    NewInMemoryCache(),
	}
	for _, option := range opts {
		option(&chosen)
	}
	timeouts := chosen.timeouts
	cfg := newConfiguration()
	// every path this client builds starts with a slash of its own, so one on the end of the
	// url would send the request to `//domains`, which an api answers 404
	cfg.serverURL = strings.TrimRight(chosen.baseURL, "/")
	cfg.defaultHeader["Authorization"] = "ApiKey " + apiKey
	// one pool of connections for every kind of call: the stock transport's settings, HTTP/2
	// included, with the connect deadline and the proxy chosen here, and as many idle
	// connections kept per host as a busy client reuses
	pool := http.DefaultTransport.(*http.Transport).Clone()
	pool.DialContext = (&net.Dialer{Timeout: timeouts.Connect, KeepAlive: 30 * time.Second}).DialContext
	pool.TLSHandshakeTimeout = timeouts.Connect
	pool.Proxy = chosen.proxy
	pool.MaxIdleConnsPerHost = 32
	var transport http.RoundTripper = &perKindTransport{next: pool, timeouts: timeouts}
	for i := len(chosen.middleware) - 1; i >= 0; i-- {
		transport = chosen.middleware[i](transport)
	}
	cfg.httpClient = &http.Client{Transport: transport, CheckRedirect: rtrCheckRedirect}
	client := newClient(cfg)
	client.customer = customer
	client.cache = chosen.cache
	return client, nil
}

// rtrCheckRedirect follows at most 10 redirects, as net/http does, and none from https to
// http: net/http keeps the Authorization header on a redirect to the same host, and the api
// key would go out in the clear. A command is not redirected at all: net/http would follow
// a 301 or a 302 as a GET, the command never run, and send it again on a 307. Its 3xx is
// the answer, and the error the call returns.
func rtrCheckRedirect(request *http.Request, via []*http.Request) error {
	if via[0].Method != http.MethodGet && via[0].Method != http.MethodHead {
		return http.ErrUseLastResponse
	}
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if via[0].URL.Scheme == "https" && request.URL.Scheme != "https" {
		return fmt.Errorf("refused a redirect from https to %s: the api key would go out unencrypted", request.URL.Scheme)
	}
	return nil
}

// CommandBillables is a quote's lines as a command's Billables, which is how a caller consents
// to the charge: product, action and quantity alone, as the api refuses the rest of a quote
// line.
func CommandBillables(quote Quote) []CommandBillable {
	billables := make([]CommandBillable, 0, len(quote.Billables))
	for _, line := range quote.Billables {
		billable := NewCommandBillable(line.Product, line.Action)
		billable.SetQuantity(line.Quantity)
		billables = append(billables, *billable)
	}
	return billables
}
