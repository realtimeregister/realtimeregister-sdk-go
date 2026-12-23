# realtimeregister (go)

The go client for the [Realtime Register API](https://realtimeregister.com/docs/api/): domains,
contacts, DNS, SSL certificates, processes and notifications, as typed go.

- API version: 2.18.1

## Installation

> **Beta.** This is a 0.x version: its surface can still change from one minor version to the
> next. Pin the minor: go keeps the version `go.mod` records, and
> `go get go.realtimeregister.com/realtimeregister@patch` updates within its minor, where
> `@latest` or `go get -u` can move to the next one.

It needs go 1.25 or newer:

```
go get go.realtimeregister.com/realtimeregister
```

```
import "go.realtimeregister.com/realtimeregister"
```

## Getting started

`New` builds a client: your api key, and the handle of the customer it acts for. It talks to
production, or to OT&E, the test environment with keys of its own, with
`realtimeregister.WithEnvironment(realtimeregister.EnvironmentOTE)`. Keep the api key out of
your code. A key holding a control character (a newline it was read from a file with, say) is
refused: in a header a line break would start another one. `New` returns that refusal as its
error, and its message leaves the key out.

```go
client, err := realtimeregister.New(os.Getenv("RTR_API_KEY"), "widgets")
if err != nil {
    log.Fatal(err)
}
ctx := context.Background()

// list domains
listing, _, err := client.DomainsAPI.ListDomains(ctx).Limit(10).Execute()
if err != nil {
    log.Fatal(err)
}
for _, domain := range listing.GetEntities() {
    fmt.Println(domain.DomainName, domain.CreatedDate)
}

// how many a listing matches, without reading any: its Filter and Q select them
matching, err := client.DomainsAPI.ListDomains(ctx).Filter(realtimeregister.DomainFilter.TLD.Eq("com")).Count()

// every page, and every domain: only the first page asks for the count
for page, err := range client.DomainsAPI.ListDomains(ctx).Limit(100).Pages() {
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(len(page.GetEntities()))
}
for domain, err := range client.DomainsAPI.ListDomains(ctx).Entities() {
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(domain.DomainName)
}

// a selection of fields answers with a Sparse type: the same model with every property
// optional, because a selection is exactly the request that leaves the rest out
sparse, _, err := client.DomainsAPI.GetDomain(ctx, "example.com").SparseExecute(realtimeregister.DomainFields.ExpiryDate)
if err == nil && sparse.ExpiryDate != nil { // *time.Time: nil means the api did not send it
    fmt.Println(*sparse.ExpiryDate)
}

// the bulk read: one request, the rows read one at a time as they arrive
for row, err := range client.DomainsAPI.ListDomains(ctx).Export(realtimeregister.DomainFields.ExpiryDate) {
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(row.GetDomainName(), row.GetExpiryDate()) // a SparseDomain
}

// every billable command can be priced without being executed. The command is the
// method's last argument; its constructor takes what the api requires (the registrant),
// and it sends only what you set: a property left unset stays off the wire
command := realtimeregister.NewCreateDomainCommand("mycontact")
command.SetPeriod(12)
quote, _, err := client.DomainsAPI.CreateDomain(ctx, "example.com", command).ExecuteAsQuote()

// a command that starts a process answers a ProcessResponse: the body as Result, the
// X-Process-Id as ProcessID, and Async when the api answered 202: it accepted the command,
// and a notification follows
created, _, err := client.DomainsAPI.CreateDomain(ctx, "example.com", command).Execute()
if err == nil && created.Async {
    fmt.Println("pending as process", created.GetProcessID())
}

// a command that answers without a body still has its process: ProcessResponse[struct{}]
updated, _, err := client.ContactsAPI.UpdateContact(ctx, "mycontact", realtimeregister.NewUpdateContactCommand()).Execute()
if err == nil {
    fmt.Println(updated.GetProcessID()) // Result is always nil here
}

// CancelProcess and RetrieveDNSZone answer with neither a body nor a process id: Async
// alone says whether the api only accepted the command (202), a cancellation a registry
// still has to confirm, or completed it
cancelled, _, err := client.ProcessesAPI.CancelProcess(ctx, 5002134197).Execute()
if err == nil && cancelled.Async {
    fmt.Println("cancellation requested")
}
```

A property the api sends that this client does not know is ignored, and an enum value it does
not know is kept as the api sent it, so a response never fails on either.

**One client, one customer.** The customer handle a third of this api is scoped to is given to
`New`, not to each call: the operations under `/customers/{customer}/...` take no customer
argument, and the commands that carry it in their body have it filled in. A client speaks for
one customer: build a second one to act for another.

**Paging is not a snapshot.** `Pages` and `Entities` walk the listing as a series of
independent requests, so records created, deleted or re-ordered while you walk can come back
twice or never come back at all: offsets shift underneath. Use them for browsing. When the
result has to be complete and coherent, take the export: one request, streamed, nothing
shifting between pages while you read. `Export` hands you typed rows, and `ExportTo` copies the
answer into an `io.Writer` as it arrives, unparsed, for putting an export on disk or through a
pipe. Both take the fields to select: an export row carries the domain name and what you name.

**Deadlines.** A read gives up after a minute without data, a command after five minutes, an
export after an hour, and connecting after ten seconds. Each counts from the last data that
arrived, so a long answer that keeps arriving is never cut off, and the call's context ends a
wait as well. `WithTimeouts` replaces all four, and a zero duration turns one off, so start
from `DefaultTimeouts()` to change one:

```go
timeouts := realtimeregister.DefaultTimeouts()
timeouts.Read = 30 * time.Second
impatient, err := realtimeregister.New(os.Getenv("RTR_API_KEY"), "widgets", realtimeregister.WithTimeouts(timeouts))
```

## Names

Operations, models and fields carry the API reference's names, written the Go way: an
initialism is in capitals, so `getDnsZone` is `client.DNSAPI.GetDNSZone`, `infoTld` is
`InfoTLD` and `processId` is `ProcessID`. A model's fields are exported. An optional field is
a pointer: its `Get` method reads it, with the zero value for one that is missing, and its
`Set` method sets it (`command.SetPeriod(12)`).

## Filtering

A listing's `Filter` takes conditions, each sent as its own query parameter
(`field=value` for `eq`, `field:operator=value` otherwise). Every listing with documented
fields has a typed filter named after it, `DomainFilter` for `ListDomains` and
`ProcessFilter` for `ListProcesses`, with one field handle per field, typed by what the
field holds. Conditions on the same field may repeat; the api ANDs them:

```go
// the domains whose name starts with neither a nor b
notAOrB, _, err := client.DomainsAPI.ListDomains(ctx).Filter(
    realtimeregister.DomainFilter.DomainName.NotLike("a%"),
    realtimeregister.DomainFilter.DomainName.NotLike("b%"),
).Execute()

// typed values: a time.Time goes out in UTC, an enum as its wire value
expiring, _, err := client.DomainsAPI.ListDomains(ctx).Filter(
    realtimeregister.DomainFilter.ExpiryDate.Lt(time.Now().AddDate(0, 1, 0)),
    realtimeregister.DomainFilter.Status.IsIn(realtimeregister.DomainStatusOk, realtimeregister.DomainStatusClientHold),
    realtimeregister.DomainFilter.AutoRenew.Eq(false),
).Execute()

// a field the typed filter does not list, or a name only known as text: a text handle
custom, _, err := client.DomainsAPI.ListDomains(ctx).Filter(realtimeregister.DomainFilter.Field("customField").Eq("x")).Execute()
```

A selection names what the entity has, typed by `DomainFields`, not what it filters on:
`realtimeregister.DomainFields.FromText("customField")` is a name only known as text, and
`NotificationFields` holds what every notification has, not the fields of its subtypes.

`Order` takes the values of the listing's typed order,
`.Order(realtimeregister.DomainOrder.ExpiryDateDesc, realtimeregister.DomainOrder.DomainName)`,
and `DomainOrder.FromText("-customField")` for one only known as text. A listing's conditions,
order values and fields fit that listing and no other: the compiler refuses the rest.

`Filter` appends, so a request can collect conditions over several calls. The handle's type
decides its operators and values:

| handle | over | operators |
| --- | --- | --- |
| `TextField` (and `DomainFilter.Field`) | `string` | `Eq Ne Like NotLike Gt Lt Gte Lte IsIn NotIn IsNull NotNull` |
| `NumberField[T, L]` | the field's integer type | `Eq Ne Gt Lt Gte Lte IsIn NotIn IsNull NotNull` |
| `TimeField` | `time.Time` | `Eq Gt Lt Gte Lte IsNull NotNull` |
| `BooleanField` | `bool` | `Eq Ne IsNull NotNull` |
| `EnumField[T, L]` | the field's enum type (`string` for an inline enum) | `Eq Ne Like NotLike IsIn NotIn IsNull NotNull` |

A time goes out in UTC with a `Z`, to the second, with milliseconds only when there are
any. `IsIn` and `NotIn` send their values joined with commas, as the api splits them;
`IsNull` and `NotNull` take no value. `Like` and `NotLike` take a pattern (`%` matches
anything), also on an enum field.

A condition the api could not carry is refused when it is built: an empty `IsIn`/`NotIn`,
a value with a comma in it, and a `Field` name that is not ASCII letters only.
`Err()` says why, and the listing returns that error from `Execute` (and from `Count`,
`Pages`, `Entities` and the exports) without sending anything:

```go
refused := realtimeregister.DomainFilter.TLD.IsIn("com", "co,uk")
if refused.Err() != nil {
    // "... contains a comma, and the api splits the list on commas"
}
_, _, err = client.DomainsAPI.ListDomains(ctx).Filter(refused).Execute() // the same error, nothing sent
```

## Binary content

The api carries binary content base64 encoded; the client deals in `[]byte` and does the
encoding. A certificate download returns the certificate's bytes, decoded. What they are
depends on `Format`: a zip archive for `CertificateFormatZip`, PEM text for
`CertificateFormatCrt`, `CertificateFormatCSR`, `CertificateFormatPkcs7` (a PKCS#7
container), `CertificateFormatCABundle` and `CertificateFormatFullchain` (the certificate
followed by its chain), and a json array for `CertificateFormatCA`. The `*http.Response`
keeps the base64 text the api sent.

```go
archive, _, err := client.SSLAPI.DownloadCertificate(ctx, 5002000549).Format(realtimeregister.CertificateFormatZip).Execute()
if err == nil {
    err = os.WriteFile("certificate.zip", archive, 0o600)
}
```

## Untyped values

A few values the api leaves untyped, the `Command` of a base `Process` and the `InfoProcess`
answer, decode into `map[string]interface{}`, and a number in them is a `json.Number`: its
text as the api sent it, never a `float64` that prints a certificate id as `5.002134211e+09`.
Read it exactly with `Int64()` or `Float64()`; formatted, it is the number as sent:

```go
process, _, err := client.ProcessesAPI.GetProcess(ctx, 5002134197).Execute()
if err == nil {
    if id, ok := process.GetCommand()["certificateId"].(json.Number); ok {
        certificateID, _ := id.Int64()
        fmt.Println(certificateID)
    }
}
```

## A notification, a process, or an error, as its type

The api types a notification by its `eventType`, and a process by its `commandType`. A go
method has the one return type, so `Execute` returns the base, a `*Notification` or a
`*Process`, and `Concrete()` returns it as its own type, for a type switch. A value this client
does not know yet comes back as the base, so a notification the api adds later still reads,
and can be acknowledged:

```go
poll, _, err := client.NotificationsAPI.PollNotification(ctx).Execute()
if err == nil && poll.Notification != nil {
    concrete, err := poll.Notification.Concrete()
    if err != nil {
        log.Fatal(err)
    }
    switch notification := concrete.(type) {
    case *realtimeregister.TransferDomainNotification:
        fmt.Println(notification.GetTransferType())
    case *realtimeregister.SyncDomainNotification:
        fmt.Println(notification.GetPayload().ChangedPropertiesMap) // the payload, typed
    case *realtimeregister.Notification:
        fmt.Println(notification.GetEventType()) // a generic notification, or a type added later
    }
}
```

A process's command is typed the same way: a `*CreateDomainProcess` carries the
`CreateDomainCommand` that started it, and the base `*Process` keeps the command as a map:

```go
read, _, err := client.ProcessesAPI.GetProcess(ctx, 5002134197).Execute()
if err == nil {
    concrete, _ := read.Concrete()
    switch typed := concrete.(type) {
    case *realtimeregister.CreateDomainProcess:
        fmt.Println(typed.GetCommand().Registrant) // the command, typed
    case *realtimeregister.Process:
        fmt.Println(typed.GetCommand()["period"]) // a command type added later, as a map
    }
}
```

A process that failed after the api accepted its command keeps the error in `Error`, an
`*SrsDetails` typed the same way: `Concrete()` is the details its `type` names, the same
models a call's error carries, and the base `*SrsDetails` for a type added later. It is the
body of an api error, not a go `error`:

```go
if read.Error != nil {
    concrete, _ := read.Error.Concrete()
    switch failure := concrete.(type) {
    case *realtimeregister.ObjectExists:
        fmt.Println(failure.GetIdentifier())
    case *realtimeregister.SrsDetails:
        fmt.Println(failure.GetMessage())
    }
}
```

## Errors

Every error the api answers is an `*APIError`, with the status, the raw body and the process
id. It is typed by its body's `type`, on whatever status the api answers it with: every type the
api documents has an error of its own, found with `errors.As`, whose `Model()` is the body as
its details. The error is the type's name without a trailing `Exception` or `Error`, plus
`Error`: `ObjectExistsError`, `ConstraintViolationError`, `ValidationError`. Each unwraps to the
`*APIError`. A type the api adds later is the `*APIError` alone, its `Model()` an
`*SrsDetails` with the type and the message:

```go
_, _, err = client.DomainsAPI.CreateDomain(ctx, "example.com", command).Execute()
var exists *realtimeregister.ObjectExistsError
var unavailable *realtimeregister.ProviderUnavailableError
var apiError *realtimeregister.APIError
switch {
case errors.As(err, &exists):
    fmt.Println(exists.Model().GetIdentifier(), "exists already")
case errors.As(err, &unavailable):
    fmt.Println("try again after", unavailable.Model().GetEndDate())
case errors.As(err, &apiError):
    fmt.Println(apiError.StatusCode(), apiError.Error())
    if id, ok := apiError.ProcessID(); ok { // false when the api named no process
        fmt.Println("process", id)
    }
case err != nil:
    log.Fatal(err)
}
```

A failure carries the X-Process-Id too, whenever the api got as far as creating a process:
the id support asks for. `ProcessID()` answers false when it failed before (a rejected api
key, say).

When no answer arrived at all (the connection failed, or a deadline passed), the error is a
`*TransportError`. It is an `*APIError` too, without a status or a body, and it unwraps to the
cause, so `errors.Is(err, context.DeadlineExceeded)` still holds.

## Consenting to a charge

Some charges need your explicit consent, a premium domain or a registrant change among them:
without it the api refuses the command with a `BillableAcknowledgmentNeededError` with a quote
on it. You consent by sending a quote's lines back as the command's `Billables`, from a quote
you asked for before the command or from the error. `CommandBillables` makes them: it keeps
each line's product, action and quantity, all a command takes.

```go
// from a quote, before the command
quoted, _, err := client.DomainsAPI.CreateDomain(ctx, "example.com", command).ExecuteAsQuote()
if err == nil {
    fmt.Println(quoted.Quote.GetCurrency(), quoted.Quote.GetTotal()) // the total is in cents
    command.SetBillables(realtimeregister.CommandBillables(quoted.Quote))
    _, _, err = client.DomainsAPI.CreateDomain(ctx, "example.com", command).Execute()
}

// from the error
update := realtimeregister.NewUpdateDomainCommand()
update.SetRegistrant("newcontact")
_, _, err = client.DomainsAPI.UpdateDomain(ctx, "example.com", update).Execute()
var needed *realtimeregister.BillableAcknowledgmentNeededError
if errors.As(err, &needed) {
    update.SetBillables(realtimeregister.CommandBillables(needed.Model().Quote))
    _, _, err = client.DomainsAPI.UpdateDomain(ctx, "example.com", update).Execute()
}
```

## When a command's answer is lost

A command (every POST, PUT, PATCH and DELETE) is sent once. If its answer is lost (a
connection error, or a deadline after the request went out), `Execute` returns a
`*TransportError`, and the client does not send the command again: the api may already have
acted on it, and it has no idempotency key to recognise a repeat. A read (GET) may be retried
by `net/http` on a pooled connection that turns out to be dead; a command never is, once any
of it went out.

To find out, list the processes for that object created since just before the call, and
continue from the process found, or send the command again if there is none:

```go
sentAt := time.Now().Add(-time.Minute) // allow for clock skew
_, _, err = client.DomainsAPI.CreateDomain(ctx, "example.com", command).Execute()
var lost *realtimeregister.TransportError
if errors.As(err, &lost) {
    found, _, err := client.ProcessesAPI.ListProcesses(ctx).Filter(
        realtimeregister.ProcessFilter.Type.Eq("domain"),
        realtimeregister.ProcessFilter.Identifier.Eq("example.com"),
        realtimeregister.ProcessFilter.Action.Eq("create"),
        realtimeregister.ProcessFilter.CreatedDate.Gte(sentAt),
    ).Execute()
    if err == nil && len(found.GetEntities()) > 0 {
        fmt.Println("it ran: follow process", found.GetEntities()[0].GetID())
    } else if err == nil {
        // it never ran: send the command again
    }
}
```

## When the api is busy

The api runs only so many of a customer's commands at the same time. When that many are
running and the short queue that waits for one of them to finish is full too, it turns the
next command away with `429 Too Many Requests`, before running it, with no body and no
`Retry-After`. The call returns a `*TooManyRequestsError`, which unwraps to the `*APIError`
every api error is: nothing was done and no process was started (`ProcessID()` answers false), so the
same call is safe to send again once one of the customer's running commands has finished. The
client neither waits nor resends on its own, for a read either.

```go
_, _, err = client.DomainsAPI.CreateDomain(ctx, "example.com", command).Execute()
var busy *realtimeregister.TooManyRequestsError
if errors.As(err, &busy) {
    // nothing ran: send it again once one of the customer's commands has finished
}
```

## What a call returns

Every `Execute` returns the model together with the `*http.Response`, the raw answer with its
status and headers. Two kinds of command answer something else:

- The commands that start a process, and `CancelProcess` and `RetrieveDNSZone`, return a `ProcessResponse` in the model's place, so the
  process id and whether the api answered 202 need no header lookup. `Async` is true on a 202:
  the api accepted the command and a notification follows. A 200 or 201 does not on its own
  prove the process has completed: some commands answer 200 while it still runs. `ProcessID`
  is a `*int64`: nil means the answer carried none, which `GetProcessID()` reads as 0,
  so check it for nil before you key anything by it: `CancelProcess`
  and `RetrieveDNSZone` never carry one. `Result` is nil when there was no body.
- `ExecuteAsQuote` returns the `QuoteResponse`: the price, and nothing executed.

## Caching reference data

The reference data the api serves (TLD metadata, brand locales, countries, providers,
registry accounts, price lists, SSL products, validation categories) can be read through
`ExecuteCached`, which answers from the client's cache within the time the api says the data
stays valid: a day for most, half an hour for provider downtime windows. Caching is a choice
per call: `Execute` always goes to the api.

```go
// TLD metadata, from the api the first time and from the cache after that
info, err := client.ProvidersAPI.InfoTLD(ctx, "com").ExecuteCached()
info, err = client.ProvidersAPI.InfoTLD(ctx, "com").ExecuteCached() // no request
```

Each client has its own in-memory cache, unbounded on purpose: these operations have few
distinct keys. `WithCache` gives it another store, anything that implements `CacheProvider`,
for instance a redis that several processes share, and `WithCache(nil)` turns caching off:

```go
type CacheProvider interface {
    Get(ctx context.Context, key string) (value string, found bool, err error)
    Put(ctx context.Context, key string, value string, ttl time.Duration) error
}
```

```go
// two clients, for two customers, with one store
shared := realtimeregister.NewInMemoryCache() // or a store of your own
widgets, err := realtimeregister.New(os.Getenv("RTR_API_KEY"), "widgets", realtimeregister.WithCache(shared))
orbit, err := realtimeregister.New(os.Getenv("RTR_API_KEY"), "orbit", realtimeregister.WithCache(shared))
```

An error from the store is the call's error. The key starts with the api's base url and the
client's customer handle, so a shared store keeps one environment's and one customer's answers
apart from another's. The handle is an identifier, not a secret: anyone who knows it can derive
the key, and every api key of one customer shares its entries. That separates customers in a
store you control; it is not a boundary against someone who can already read the store. The
stored value is the answer as json, so a caller changing a returned model cannot change what
the cache holds.

## Logging, a proxy or a test double

`WithMiddleware` wraps the client's transport, the first layer seeing a request first, and
`WithProxy` replaces `http.ProxyFromEnvironment`. The deadlines sit inside the layers, out of
their reach. A layer that does not call `next` answers for it, as a test double does. One that
retries does send a command again, so leave retries to reads, and the request it sees holds
the api key.

```go
logged := func(next http.RoundTripper) http.RoundTripper {
    return realtimeregister.RoundTripperFunc(func(request *http.Request) (*http.Response, error) {
        response, err := next.RoundTrip(request)
        if err == nil {
            log.Printf("%s %s %d", request.Method, request.URL, response.StatusCode)
        }
        return response, err
    })
}
logging, err := realtimeregister.New(os.Getenv("RTR_API_KEY"), "widgets", realtimeregister.WithMiddleware(logged))
```

## IsProxy

The [IsProxy interface](https://realtimeregister.com/docs/api/isproxy/) is the fastest way to
check many domain names. It is a protocol of its own on a host of its own, so it has a client of
its own. A session stays open between calls, because opening one is what costs the time. End it
with `Close()`. An `IsProxy` can be shared between goroutines, and every call takes a context
that ends its wait. `WithIsProxyPort`, `WithIsProxyReadTimeout` and `WithIsProxyConnectTimeout`
go to `NewIsProxy`.

```go
isProxy, err := realtimeregister.NewIsProxy("is.yoursrs.com", os.Getenv("RTR_API_KEY"))
if err != nil {
    log.Fatal(err)
}
defer isProxy.Close()

checked, err := isProxy.Check(ctx, "example", "com")
if err != nil {
    log.Fatal(err)
}
fmt.Println(checked.Domain, checked.IsAvailable())

// these go out together, and the api answers them side by side
if _, err := isProxy.Enable(ctx, "premium"); err != nil {
    log.Fatal(err)
}
checks, err := isProxy.CheckMany(ctx, "example", []string{"nl", "com", "net", "org"})
if err != nil {
    log.Fatal(err)
}
for _, each := range checks {
    fmt.Println(each.Domain, each.Status, each.Extras["price"])
}
```

Every session is encrypted: `STARTTLS`, a certificate verified against the host, and only then
the key. A server that refuses, no session, an answer that cannot be read and a wait past the
read deadline: each returns an `*IsProxyConnectionError`. A status this client does not know
yet is kept in `Status` as the api gives it. The `reason` function adds why a name is invalid
to `Extras`, where the api gives one. The test environment is `is.yoursrs-ote.com`.

## Source

This client is generated from the API description, and published from
<https://github.com/realtimeregister/realtimeregister-sdk-go>: report issues there.
