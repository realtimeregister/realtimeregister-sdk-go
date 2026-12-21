//
// The IsProxy interface: domain availability over a line protocol of its own on a host of its own,
// so it has a client of its own, apart from Client. The host and the key are the caller's to
// supply: never bake them in.

package realtimeregister

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// IsProxyDefaultPort is the port of the interface.
	IsProxyDefaultPort = 2001
	// IsProxyDefaultConnectTimeout is how long to wait for the connection itself.
	IsProxyDefaultConnectTimeout = 10 * time.Second
	// IsProxyDefaultReadTimeout is how long to wait for the next line of an answer.
	IsProxyDefaultReadTimeout = 60 * time.Second

	IsProxyStatusError         = "error"
	IsProxyStatusAvailable     = "available"
	IsProxyStatusNotAvailable  = "not available"
	IsProxyStatusInvalidDomain = "invalid domain"

	// how many checks go out at once: both sides stop to write once their buffers fill up
	isProxyBurst = 100
)

var (
	isProxyOK      = regexp.MustCompile(`(?i)^100\s+ok\b`)
	isProxyLoginOK = regexp.MustCompile(`(?i)^100\s+login ok\b`)
	isProxyCode    = regexp.MustCompile(`^\d{3}\s`)
	isProxyAnswer  = regexp.MustCompile(`^(\S+)\s+([^()\s][^()]*?)(?:\s*\((.*)\))?$`)
	isProxyRefused = regexp.MustCompile(`[\s\x00-\x1f\x7f]`)
)

// IsProxyConnectionError is no session with IsProxy, or no answer on it that can be read. No api
// error: IsProxy is no part of the rest api.
type IsProxyConnectionError struct {
	Message string
	Err     error
}

func (e *IsProxyConnectionError) Error() string { return e.Message }

// Unwrap gives what the network said, and the context's error when it ended the wait.
func (e *IsProxyConnectionError) Unwrap() error { return e.Err }

// IsProxyArgumentError is a key, name or function that holds whitespace or a control character, or
// none at all: it would end the command it goes in. The message never carries the value.
type IsProxyArgumentError struct {
	Message string
}

func (e *IsProxyArgumentError) Error() string { return e.Message }

// IsProxyDomain is what IsProxy answers for one domain name. Extras is what a function added: type,
// price and currency with premium, reason with reason.
type IsProxyDomain struct {
	Domain string
	Status string
	Extras map[string]string
}

func (d IsProxyDomain) IsAvailable() bool    { return d.Status == IsProxyStatusAvailable }
func (d IsProxyDomain) IsNotAvailable() bool { return d.Status == IsProxyStatusNotAvailable }
func (d IsProxyDomain) IsInvalid() bool      { return d.Status == IsProxyStatusInvalidDomain }
func (d IsProxyDomain) IsError() bool        { return d.Status == IsProxyStatusError }

// IsProxyOption sets something on NewIsProxy other than the host and the key.
type IsProxyOption func(*IsProxy)

// WithIsProxyPort replaces IsProxyDefaultPort.
func WithIsProxyPort(port int) IsProxyOption {
	return func(p *IsProxy) { p.port = port }
}

// WithIsProxyReadTimeout replaces IsProxyDefaultReadTimeout.
func WithIsProxyReadTimeout(timeout time.Duration) IsProxyOption {
	return func(p *IsProxy) { p.readTimeout = timeout }
}

// WithIsProxyConnectTimeout replaces IsProxyDefaultConnectTimeout.
func WithIsProxyConnectTimeout(timeout time.Duration) IsProxyOption {
	return func(p *IsProxy) { p.connectTimeout = timeout }
}

// IsProxy is a session with IsProxy. It opens at the first call and stays open, which is what makes
// the interface fast: Close ends it. An IsProxy can be shared between goroutines: calls take turns
// on the session.
//
// Every session is encrypted: STARTTLS first, a certificate verified against the host, and only
// then the key. A server that refuses is an error, and the key is never sent in the clear.
type IsProxy struct {
	host           string
	apiKey         string
	port           int
	readTimeout    time.Duration
	connectTimeout time.Duration

	mu      sync.Mutex
	conn    net.Conn
	reader  *bufio.Reader
	enabled []string
}

// NewIsProxy returns an *IsProxyArgumentError when the key holds whitespace or a control character.
func NewIsProxy(host string, apiKey string, options ...IsProxyOption) (*IsProxy, error) {
	if err := isProxyRefuse(apiKey, "the api key"); err != nil {
		return nil, err
	}
	p := &IsProxy{
		host:           host,
		apiKey:         apiKey,
		port:           IsProxyDefaultPort,
		readTimeout:    IsProxyDefaultReadTimeout,
		connectTimeout: IsProxyDefaultConnectTimeout,
	}
	for _, option := range options {
		option(p)
	}
	return p, nil
}

// String leaves the key out of what %v prints.
func (p *IsProxy) String() string { return "IsProxy(" + p.host + ")" }

// GoString leaves the key out of what %#v prints.
func (p *IsProxy) GoString() string { return p.String() }

// Check returns an *IsProxyConnectionError when there is no session or no readable answer, and an
// *IsProxyArgumentError when the name holds whitespace or a control character.
func (p *IsProxy) Check(ctx context.Context, domain string, tld string) (IsProxyDomain, error) {
	results, err := p.CheckMany(ctx, domain, []string{tld})
	if err != nil {
		return IsProxyDomain{}, err
	}
	return results[0], nil
}

// CheckMany checks the name under each tld at once, as the api answers them side by side. The result
// has the order of the tlds, without a repeated one. It fails as Check does.
func (p *IsProxy) CheckMany(ctx context.Context, domain string, tlds []string) ([]IsProxyDomain, error) {
	names := make([]string, 0, len(tlds))
	seen := make(map[string]bool, len(tlds))
	for _, tld := range tlds {
		name := domain + "." + tld
		if err := isProxyRefuse(name, "the domain name"); err != nil {
			return nil, err
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	results := make([]IsProxyDomain, 0, len(names))
	for start := 0; start < len(names); start += isProxyBurst {
		end := start + isProxyBurst
		if end > len(names) {
			end = len(names)
		}
		burst := names[start:end]
		err := p.onSession(ctx, func() error {
			answers, err := p.checkBurst(ctx, burst)
			if err == nil {
				results = append(results, answers...)
			}
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return results, nil
}

// Enable turns on a function of the interface - premium adds a price to a premium name and reason
// why a name is invalid, where the api gives one - for this session and the next. It returns whether
// the api took it, and fails as Check does.
func (p *IsProxy) Enable(ctx context.Context, function string) (bool, error) {
	if err := isProxyRefuse(function, "the function"); err != nil {
		return false, err
	}
	taken := false
	err := p.onSession(ctx, func() error {
		var err error
		taken, err = p.sendEnable(ctx, function)
		if err != nil || !taken {
			return err
		}
		for _, known := range p.enabled {
			if known == function {
				return nil
			}
		}
		p.enabled = append(p.enabled, function)
		return nil
	})
	return taken, err
}

// Close ends the session, if there is one. The next call opens another.
func (p *IsProxy) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conn != nil {
		_ = p.conn.SetWriteDeadline(time.Now().Add(p.connectTimeout))
		_, _ = p.conn.Write([]byte("QUIT\r\n"))
		p.drop()
	}
	return nil
}

// onSession runs the exchange on the session, and once more on a new one if a session left open from
// earlier fails: the api closes one it has had enough of, which shows only when it is used. Nothing
// here changes anything at the api, so a second try is safe. Not when the context is what ended it.
func (p *IsProxy) onSession(ctx context.Context, exchange func() error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	reused := p.conn != nil
	err := p.connect(ctx)
	if err == nil {
		err = exchange()
	}
	if err == nil || !reused || ctx.Err() != nil {
		return err
	}
	if err = p.connect(ctx); err != nil {
		return err
	}
	return exchange()
}

func (p *IsProxy) connect(ctx context.Context) error {
	if p.conn != nil {
		return nil
	}
	address := net.JoinHostPort(p.host, strconv.Itoa(p.port))
	dialer := net.Dialer{Timeout: p.connectTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return &IsProxyConnectionError{Message: fmt.Sprintf("cannot connect to IsProxy at %s: %v", address, err), Err: err}
	}
	p.conn = conn
	p.reader = bufio.NewReader(conn)

	if err := p.write(ctx, "STARTTLS"); err != nil {
		return err
	}
	answer, err := p.read(ctx)
	if err != nil {
		return err
	}
	if !isProxyOK.MatchString(answer) {
		return p.fail(fmt.Sprintf("IsProxy refused STARTTLS, so the key was not sent: %s", answer), nil)
	}
	// what is already here came in the clear: read after the handshake, it would pass for an answer
	// from inside it
	if p.reader.Buffered() > 0 {
		return p.fail(fmt.Sprintf("IsProxy at %s sent more before the encryption than it should, so the key was not sent", p.host), nil)
	}
	secure := tls.Client(conn, &tls.Config{ServerName: p.host, MinVersion: tls.VersionTLS12})
	_ = conn.SetDeadline(p.deadline(ctx))
	if err := secure.HandshakeContext(ctx); err != nil {
		return p.fail(fmt.Sprintf("no TLS session with IsProxy at %s, so the key was not sent: is its certificate valid for this host? %v", p.host, err), err)
	}
	p.conn = secure
	p.reader = bufio.NewReader(secure)

	if err := p.write(ctx, "LOGIN "+p.apiKey); err != nil {
		return err
	}
	answer, err = p.read(ctx)
	if err != nil {
		return err
	}
	if !isProxyLoginOK.MatchString(answer) {
		return p.fail(fmt.Sprintf("IsProxy refused the login: %s", answer), nil)
	}
	for _, function := range p.enabled {
		taken, err := p.sendEnable(ctx, function)
		if err != nil {
			return err
		}
		if !taken {
			return p.fail(fmt.Sprintf("IsProxy no longer takes the function %s", function), nil)
		}
	}
	return nil
}

func (p *IsProxy) sendEnable(ctx context.Context, function string) (bool, error) {
	if err := p.write(ctx, "ENABLE "+function); err != nil {
		return false, err
	}
	answer, err := p.read(ctx)
	if err != nil {
		return false, err
	}
	return isProxyOK.MatchString(answer), nil
}

// checkBurst sends the checks together; the answers come as they are ready, in any order.
func (p *IsProxy) checkBurst(ctx context.Context, names []string) ([]IsProxyDomain, error) {
	var commands strings.Builder
	positions := make(map[string]int, len(names))
	for position, name := range names {
		if position > 0 {
			commands.WriteString("\r\n")
		}
		commands.WriteString("IS " + name)
		positions[strings.ToLower(name)] = position
	}
	if err := p.write(ctx, commands.String()); err != nil {
		return nil, err
	}
	results := make([]IsProxyDomain, 0, len(names))
	for range names {
		line, err := p.read(ctx)
		if err != nil {
			return nil, err
		}
		result, err := p.parse(line)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	position := func(result IsProxyDomain) int {
		if at, known := positions[strings.ToLower(result.Domain)]; known {
			return at
		}
		return len(names)
	}
	sort.SliceStable(results, func(i, j int) bool { return position(results[i]) < position(results[j]) })
	return results, nil
}

// parse reads `<domain> <status>`, then `(key=value,...)` when a function adds to it, with `(`, `)`
// and `,` in a value escaped by a backslash. A status this client does not know yet is kept.
func (p *IsProxy) parse(line string) (IsProxyDomain, error) {
	var match []string
	// `400 not authenticated` has the shape of an answer, and is an error
	if !isProxyCode.MatchString(line) {
		match = isProxyAnswer.FindStringSubmatch(line)
	}
	if match == nil {
		return IsProxyDomain{}, p.fail(fmt.Sprintf("an answer from IsProxy that is no check result: %s", line), nil)
	}
	extras := map[string]string{}
	for _, extra := range isProxySplitExtras(match[3]) {
		key, value, _ := strings.Cut(extra, "=")
		extras[key] = isProxyUnescape(value)
	}
	return IsProxyDomain{Domain: match[1], Status: match[2], Extras: extras}, nil
}

// isProxySplitExtras splits on the commas no backslash escapes.
func isProxySplitExtras(extras string) []string {
	if extras == "" {
		return nil
	}
	var parts []string
	start := 0
	for i := 0; i < len(extras); i++ {
		if extras[i] == ',' && (i == 0 || extras[i-1] != '\\') {
			parts = append(parts, extras[start:i])
			start = i + 1
		}
	}
	return append(parts, extras[start:])
}

func isProxyUnescape(value string) string {
	return strings.NewReplacer(`\(`, `(`, `\)`, `)`, `\,`, `,`).Replace(value)
}

// deadline is the read timeout from now, or the context's deadline when that comes first.
func (p *IsProxy) deadline(ctx context.Context) time.Time {
	deadline := time.Now().Add(p.readTimeout)
	if own, set := ctx.Deadline(); set && own.Before(deadline) {
		return own
	}
	return deadline
}

func (p *IsProxy) write(ctx context.Context, command string) error {
	_ = p.conn.SetWriteDeadline(p.deadline(ctx))
	if _, err := p.conn.Write([]byte(command + "\r\n")); err != nil {
		return p.fail(fmt.Sprintf("the connection to IsProxy at %s was lost", p.host), err)
	}
	return nil
}

func (p *IsProxy) read(ctx context.Context) (string, error) {
	conn := p.conn
	_ = conn.SetReadDeadline(p.deadline(ctx))
	// a cancelled context ends the wait at once, by moving the deadline to the past
	stop := context.AfterFunc(ctx, func() { _ = conn.SetReadDeadline(time.Unix(1, 0)) })
	defer stop()
	line, err := p.reader.ReadString('\n')
	if err != nil {
		var timeout net.Error
		switch {
		case ctx.Err() != nil:
			return "", p.fail(fmt.Sprintf("the wait for IsProxy at %s ended: %v", p.host, ctx.Err()), ctx.Err())
		case errors.As(err, &timeout) && timeout.Timeout():
			return "", p.fail(fmt.Sprintf("IsProxy at %s did not answer within %s", p.host, p.readTimeout), err)
		default:
			return "", p.fail(fmt.Sprintf("the connection to IsProxy at %s was lost", p.host), err)
		}
	}
	return strings.TrimSpace(strings.ToValidUTF8(line, "�")), nil
}

// fail ends the session, as a late answer on it would be read as the answer to the next check.
func (p *IsProxy) fail(message string, cause error) error {
	p.drop()
	return &IsProxyConnectionError{Message: message, Err: cause}
}

func (p *IsProxy) drop() {
	if p.conn != nil {
		_ = p.conn.Close()
		p.conn = nil
		p.reader = nil
	}
}

// isProxyRefuse: the value goes into a command of words on one line, so anything else would end the
// word or the command. A line break in a name sends a command of its own, and a space in `IS` makes
// the first word an api key. The message never carries the value.
func isProxyRefuse(value string, what string) error {
	if value == "" || isProxyRefused.MatchString(value) {
		return &IsProxyArgumentError{Message: what + " is empty or holds whitespace or a control character, so it is refused"}
	}
	return nil
}
