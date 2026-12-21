// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"bytes"
	"context"
	"io"
	"iter"
	"net/http"
	"net/url"
	"strings"
)

// DomainsAPIService holds the operations of DomainsAPI: each method returns a request,
// which Execute sends.
type DomainsAPIService service

// AuthorizeDomainTransferRequest is a AuthorizeDomainTransfer call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type AuthorizeDomainTransferRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	processID  int64
	action     TransferAction
}

// Execute sends AuthorizeDomainTransfer, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r AuthorizeDomainTransferRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrAuthorizeDomainTransferExecute(r)
}

// AuthorizeDomainTransfer returns the request "Transfer authorization"; send it with Execute.
//
// Used to approve or reject a domain transfer.
//
// API reference: https://realtimeregister.com/docs/api/domains/authorizeDomainTransfer/
func (a *DomainsAPIService) AuthorizeDomainTransfer(ctx context.Context, domainName string, processID int64, action TransferAction) AuthorizeDomainTransferRequest {
	return AuthorizeDomainTransferRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		processID:  processID,
		action:     action,
	}
}

// rtrAuthorizeDomainTransferTarget is where AuthorizeDomainTransfer goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrAuthorizeDomainTransferTarget(r AuthorizeDomainTransferRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/transfer/{processId}/{action}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"action"+"}", rtrPathSegment(parameterValueToString(r.action, "action")), -1)
	if err := rtrCheckPath("/domains/{domainName}/transfer/{processId}/{action}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrAuthorizeDomainTransferRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DomainsAPIService) rtrAuthorizeDomainTransferRequest(r AuthorizeDomainTransferRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrAuthorizeDomainTransferTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrAuthorizeDomainTransferExecute(r AuthorizeDomainTransferRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrAuthorizeDomainTransferRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// CheckDomainRequest is a CheckDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CheckDomainRequest struct {
	ctx          context.Context
	api          *DomainsAPIService
	domainName   string
	languageCode *string
	renewPrice   *bool
}

// LanguageCode sets languageCode: For IDN domains, the TLD specific language code for the domain name
func (r CheckDomainRequest) LanguageCode(value string) CheckDomainRequest {
	r.languageCode = &value
	return r
}

// RenewPrice sets renewPrice: If true, for available premium domains include a renewal price alongside the acquisition price
func (r CheckDomainRequest) RenewPrice(value bool) CheckDomainRequest {
	r.renewPrice = &value
	return r
}

// Execute sends CheckDomain and answers the decoded CheckDomainResponse. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r CheckDomainRequest) Execute() (*CheckDomainResponse, *http.Response, error) {
	return r.api.rtrCheckDomainExecute(r)
}

// CheckDomain returns the request "Check Domain Availability": set what it takes, then send it with Execute.
//
// Used to check availability of a domain name.
//
// API reference: https://realtimeregister.com/docs/api/domains/checkDomain/
func (a *DomainsAPIService) CheckDomain(ctx context.Context, domainName string) CheckDomainRequest {
	return CheckDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrCheckDomainTarget is where CheckDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrCheckDomainTarget(r CheckDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/check"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/check", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	rtrAddQuery(localVarQueryParams, "languageCode", r.languageCode)
	rtrAddQuery(localVarQueryParams, "renewPrice", r.renewPrice)
	return localVarPath, localVarQueryParams, nil
}

// rtrCheckDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CheckDomainResponse.
func (a *DomainsAPIService) rtrCheckDomainRequest(r CheckDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCheckDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrCheckDomainExecute(r CheckDomainRequest) (*CheckDomainResponse, *http.Response, error) {
	var localVarReturnValue *CheckDomainResponse
	localVarBody, localVarHTTPResponse, err := a.rtrCheckDomainRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// CreateDomainRequest is a CreateDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *CreateDomainCommand
}

// Execute sends CreateDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded CreateDomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r CreateDomainRequest) Execute() (*ProcessResponse[CreateDomainResponse], *http.Response, error) {
	return r.api.rtrCreateDomainExecute(r)
}

// CreateDomain returns the request "Create Domain"; send it with Execute.
//
// Used to register a new domain name.
//
// For more information about DNS zone operations and the interactions with domains see our
// [Knowledge Base](https://kb.realtimeregister.com/article/355-dns-zones).
//
// API reference: https://realtimeregister.com/docs/api/domains/createDomain/
func (a *DomainsAPIService) CreateDomain(ctx context.Context, domainName string, command *CreateDomainCommand) CreateDomainRequest {
	return CreateDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrCreateDomainTarget is where CreateDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrCreateDomainTarget(r CreateDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("CreateDomain: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CreateDomainResponse.
func (a *DomainsAPIService) rtrCreateDomainRequest(r CreateDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	// this command carries the customer in its body; fill in the client's when the
	// caller left it unset, and never overwrite - or demand a client-level customer
	// for - one they set themselves
	if r.command != nil && r.command.Customer == nil {
		rtrCustomer, rtrErr := a.client.requireCustomer()
		if rtrErr != nil {
			return nil, nil, rtrErr
		}
		rtrFilled := *r.command
		rtrFilled.Customer = &rtrCustomer
		r.command = &rtrFilled
	}
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrCreateDomainExecute(r CreateDomainRequest) (*ProcessResponse[CreateDomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrCreateDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[CreateDomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult CreateDomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what CreateDomain would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r CreateDomainRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrCreateDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}
	localVarQueryParams.Set("quote", "true")
	localVarHeaderParams := map[string]string{"Accept": "application/json", "Content-Type": "application/json"}
	// the same fill as Execute: a quote prices the command that would be sent,
	// so it carries the client's customer too
	if r.command != nil && r.command.Customer == nil {
		rtrCustomer, rtrErr := a.client.requireCustomer()
		if rtrErr != nil {
			return nil, nil, rtrErr
		}
		rtrFilled := *r.command
		rtrFilled.Customer = &rtrCustomer
		r.command = &rtrFilled
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, r.command, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}
	resp, err := a.client.callAPI(req)
	if err != nil || resp == nil {
		return nil, resp, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp, rtrAPIError(body, resp)
	}
	var quote QuoteResponse
	if err := a.client.decode(&quote, body, resp.Header.Get("Content-Type")); err != nil {
		// as Execute fails on an answer it cannot read: status 0, the body as sent
		return nil, resp, &APIError{
			body:  body,
			error: err.Error(),
		}
	}
	return &quote, resp, nil
}

// DeleteDomainRequest is a DeleteDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
}

// Execute sends DeleteDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded DomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r DeleteDomainRequest) Execute() (*ProcessResponse[DomainResponse], *http.Response, error) {
	return r.api.rtrDeleteDomainExecute(r)
}

// DeleteDomain returns the request "Delete Domain"; send it with Execute.
//
// Used to delete a domain.
//
// API reference: https://realtimeregister.com/docs/api/domains/deleteDomain/
func (a *DomainsAPIService) DeleteDomain(ctx context.Context, domainName string) DeleteDomainRequest {
	return DeleteDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrDeleteDomainTarget is where DeleteDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrDeleteDomainTarget(r DeleteDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DomainResponse.
func (a *DomainsAPIService) rtrDeleteDomainRequest(r DeleteDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodDelete, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrDeleteDomainExecute(r DeleteDomainRequest) (*ProcessResponse[DomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrDeleteDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[DomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult DomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetDomainRequest is a GetDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	rtrFields  []DomainFieldValue
}

// Execute sends GetDomain and answers the decoded Domain. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetDomainRequest) Execute() (*Domain, *http.Response, error) {
	return r.api.rtrGetDomainExecute(r)
}

// GetDomain returns the request "Get domain"; send it with Execute.
//
// The response fields marked with _Gateway_ are only available on gateway accounts and only for users with the `VIEW_REGISTRY_ACCOUNT` permission.
//
// API reference: https://realtimeregister.com/docs/api/domains/getDomain/
func (a *DomainsAPIService) GetDomain(ctx context.Context, domainName string) GetDomainRequest {
	return GetDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrGetDomainTarget is where GetDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrGetDomainTarget(r GetDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Domain, SparseExecute
// SparseDomain.
func (a *DomainsAPIService) rtrGetDomainRequest(r GetDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrGetDomainExecute(r GetDomainRequest) (*Domain, *http.Response, error) {
	var localVarReturnValue *Domain
	localVarBody, localVarHTTPResponse, err := a.rtrGetDomainRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// SparseExecute reads only the fields named, and answers SparseDomain: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetDomainRequest) SparseExecute(field DomainFieldValue, fields ...DomainFieldValue) (*SparseDomain, *http.Response, error) {
	r.rtrFields = append([]DomainFieldValue{field}, fields...)
	return r.api.rtrGetDomainSparseExecute(r)
}

func (a *DomainsAPIService) rtrGetDomainSparseExecute(r GetDomainRequest) (*SparseDomain, *http.Response, error) {
	var localVarReturnValue *SparseDomain
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetDomain: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetDomainRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetDomainTransferInfoRequest is a GetDomainTransferInfo call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetDomainTransferInfoRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	processID  int64
}

// Execute sends GetDomainTransferInfo and answers the decoded TransferDomainResponse. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetDomainTransferInfoRequest) Execute() (*TransferDomainResponse, *http.Response, error) {
	return r.api.rtrGetDomainTransferInfoExecute(r)
}

// GetDomainTransferInfo returns the request "Get domain transfer information"; send it with Execute.
//
// Used to get the status of a domain transfer. Omit the process ID (use the variant of this call without it) to retrieve the most recent transfer for the domain.
//
// API reference: https://realtimeregister.com/docs/api/domains/getDomainTransferInfo/
func (a *DomainsAPIService) GetDomainTransferInfo(ctx context.Context, domainName string, processID int64) GetDomainTransferInfoRequest {
	return GetDomainTransferInfoRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		processID:  processID,
	}
}

// rtrGetDomainTransferInfoTarget is where GetDomainTransferInfo goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrGetDomainTransferInfoTarget(r GetDomainTransferInfoRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/transfer/{processId}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/domains/{domainName}/transfer/{processId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetDomainTransferInfoRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes TransferDomainResponse.
func (a *DomainsAPIService) rtrGetDomainTransferInfoRequest(r GetDomainTransferInfoRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetDomainTransferInfoTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrGetDomainTransferInfoExecute(r GetDomainTransferInfoRequest) (*TransferDomainResponse, *http.Response, error) {
	var localVarReturnValue *TransferDomainResponse
	localVarBody, localVarHTTPResponse, err := a.rtrGetDomainTransferInfoRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetDomainZoneRequest is a GetDomainZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetDomainZoneRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
}

// Execute sends GetDomainZone and answers the decoded DNSZone. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetDomainZoneRequest) Execute() (*DNSZone, *http.Response, error) {
	return r.api.rtrGetDomainZoneExecute(r)
}

// GetDomainZone returns the request "Get domain DNS zone"; send it with Execute.
//
// Used to get the managed DNS zone of a domain, without having to look up the ID of the zone.
//
// API reference: https://realtimeregister.com/docs/api/domains/getDomainZone/
func (a *DomainsAPIService) GetDomainZone(ctx context.Context, domainName string) GetDomainZoneRequest {
	return GetDomainZoneRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrGetDomainZoneTarget is where GetDomainZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrGetDomainZoneTarget(r GetDomainZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/zone"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/zone", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetDomainZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DNSZone.
func (a *DomainsAPIService) rtrGetDomainZoneRequest(r GetDomainZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetDomainZoneTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrGetDomainZoneExecute(r GetDomainZoneRequest) (*DNSZone, *http.Response, error) {
	var localVarReturnValue *DNSZone
	localVarBody, localVarHTTPResponse, err := a.rtrGetDomainZoneRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetLatestDomainTransferInfoRequest is a GetLatestDomainTransferInfo call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetLatestDomainTransferInfoRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
}

// Execute sends GetLatestDomainTransferInfo and answers the decoded TransferDomainResponse. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetLatestDomainTransferInfoRequest) Execute() (*TransferDomainResponse, *http.Response, error) {
	return r.api.rtrGetLatestDomainTransferInfoExecute(r)
}

// GetLatestDomainTransferInfo returns the request "Get domain transfer information"; send it with Execute.
//
// Used to get the status of a domain transfer. This variant returns the most recent transfer for the domain; to retrieve a specific one, use the variant that takes a process ID.
//
// API reference: https://realtimeregister.com/docs/api/domains/getLatestDomainTransferInfo/
func (a *DomainsAPIService) GetLatestDomainTransferInfo(ctx context.Context, domainName string) GetLatestDomainTransferInfoRequest {
	return GetLatestDomainTransferInfoRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrGetLatestDomainTransferInfoTarget is where GetLatestDomainTransferInfo goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrGetLatestDomainTransferInfoTarget(r GetLatestDomainTransferInfoRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/transfer"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/transfer", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetLatestDomainTransferInfoRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes TransferDomainResponse.
func (a *DomainsAPIService) rtrGetLatestDomainTransferInfoRequest(r GetLatestDomainTransferInfoRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetLatestDomainTransferInfoTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrGetLatestDomainTransferInfoExecute(r GetLatestDomainTransferInfoRequest) (*TransferDomainResponse, *http.Response, error) {
	var localVarReturnValue *TransferDomainResponse
	localVarBody, localVarHTTPResponse, err := a.rtrGetLatestDomainTransferInfoRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// InfoDomainRequest is a InfoDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type InfoDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	authcode   *string
	type_      *RecursiveType
}

// Authcode sets authcode: The auth code for a domain name when checking an external domain
func (r InfoDomainRequest) Authcode(value string) InfoDomainRequest {
	r.authcode = &value
	return r
}

// Type sets type: The recursion type for recursive registry calls.
func (r InfoDomainRequest) Type(value RecursiveType) InfoDomainRequest {
	r.type_ = &value
	return r
}

// Execute sends InfoDomain and answers the decoded DomainInfo. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r InfoDomainRequest) Execute() (*DomainInfo, *http.Response, error) {
	return r.api.rtrInfoDomainExecute(r)
}

// InfoDomain returns the request "Info Domain": set what it takes, then send it with Execute.
//
// Info domain call at registry of a domain name.
//
// API reference: https://realtimeregister.com/docs/api/domains/infoDomain/
func (a *DomainsAPIService) InfoDomain(ctx context.Context, domainName string) InfoDomainRequest {
	return InfoDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrInfoDomainTarget is where InfoDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrInfoDomainTarget(r InfoDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/info"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/info", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	rtrAddQuery(localVarQueryParams, "authcode", r.authcode)
	rtrAddQuery(localVarQueryParams, "type", r.type_)
	return localVarPath, localVarQueryParams, nil
}

// rtrInfoDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DomainInfo.
func (a *DomainsAPIService) rtrInfoDomainRequest(r InfoDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrInfoDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrInfoDomainExecute(r InfoDomainRequest) (*DomainInfo, *http.Response, error) {
	var localVarReturnValue *DomainInfo
	localVarBody, localVarHTTPResponse, err := a.rtrInfoDomainRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// ListDomainsRequest is a ListDomains call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListDomainsRequest struct {
	ctx       context.Context
	api       *DomainsAPIService
	filter    []DomainCondition
	order     []Order[rtrDomainCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []DomainFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListDomains's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListDomainsRequest) Filter(conditions ...DomainCondition) ListDomainsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListDomains's documentation names.
func (r ListDomainsRequest) Order(order ...DomainOrderValue) ListDomainsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListDomainsRequest) Offset(value int32) ListDomainsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListDomainsRequest) Limit(value int32) ListDomainsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListDomainsRequest) Q(value string) ListDomainsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListDomainsRequest) Total(value bool) ListDomainsRequest {
	r.total = &value
	return r
}

// Execute sends ListDomains and answers the decoded DomainsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListDomainsRequest) Execute() (*DomainsList, *http.Response, error) {
	return r.api.rtrListDomainsExecute(r)
}

// ListDomains returns the request "List domains": set what it takes, then send it with Execute.
//
// The response fields marked with _Gateway_ are only available on gateway accounts and only for users with the
// `VIEW_REGISTRY_ACCOUNT` permission.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are listed
// below.
//
//	| Name            | Type                | Sortable |
//	| --------------- | ------------------- | -------- |
//	| domainName      | String              | ✓        |
//	| createdDate     | Timestamp           | ✓        |
//	| updatedDate     | Timestamp           | ✓        |
//	| expiryDate      | Timestamp           | ✓        |
//	| registrant      | String              | ✓        |
//	| brand           | String              | ✓        |
//	| autoRenew       | Boolean             | ✓        |
//	| childHosts      | List <String> |          |
//	| languageCode    | String              | ✓        |
//	| ns              | List <String> |          |
//	| publicKey       | List <String> |          |
//	| status          | List <Enum>   |          |
//	| admin           | String              |          |
//	| billing         | String              |          |
//	| tech            | String              |          |
//	| dnsSec          | Boolean             |          |
//	| privacyProtect  | Boolean             |          |
//	| premium         | Boolean             |          |
//	| gateway         | Boolean             |          |
//	| tld             | String              | ✓        |
//	| sld             | String              | ✓        |
//	| autoRenewPeriod | Integer             |          |
//	| registryAccount | String              | ✓        |
//	| registry        | String              | ✓        |
//	| zone            | Enum                | ✓        |
//	| template        | String              | ✓        |
//
// Filter takes the conditions built by the field handles of DomainFilter, this listing's typed
// filter, and Order the values of DomainOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/domains/listDomains/
func (a *DomainsAPIService) ListDomains(ctx context.Context) ListDomainsRequest {
	return ListDomainsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListDomainsTarget is where ListDomains goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrListDomainsTarget(r ListDomainsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains"
	if err := rtrCheckPath("/domains", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if err := rtrAddFilter(localVarQueryParams, r.filter); err != nil {
		return "", nil, err
	}
	if err := rtrAddOrder(localVarQueryParams, r.order); err != nil {
		return "", nil, err
	}
	rtrAddQuery(localVarQueryParams, "offset", r.offset)
	rtrAddQuery(localVarQueryParams, "limit", r.limit)
	rtrAddQuery(localVarQueryParams, "q", r.q)
	rtrAddQuery(localVarQueryParams, "total", r.total)
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrListDomainsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DomainsList, SparseExecute
// SparseDomainsList.
func (a *DomainsAPIService) rtrListDomainsRequest(r ListDomainsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListDomainsTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodGet, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrListDomainsExecute(r ListDomainsRequest) (*DomainsList, *http.Response, error) {
	var localVarReturnValue *DomainsList
	localVarBody, localVarHTTPResponse, err := a.rtrListDomainsRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// SparseExecute reads only the fields named, and answers SparseDomainsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListDomainsRequest) SparseExecute(field DomainFieldValue, fields ...DomainFieldValue) (*SparseDomainsList, *http.Response, error) {
	r.rtrFields = append([]DomainFieldValue{field}, fields...)
	return r.api.rtrListDomainsSparseExecute(r)
}

func (a *DomainsAPIService) rtrListDomainsSparseExecute(r ListDomainsRequest) (*SparseDomainsList, *http.Response, error) {
	var localVarReturnValue *SparseDomainsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListDomains: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListDomainsRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	err = a.client.decode(&localVarReturnValue, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// Count answers how many records ListDomains matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListDomainsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListDomains: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListDomains: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListDomainsRequest) Pages() iter.Seq2[*DomainsList, error] {
	return func(yield func(*DomainsList, error) bool) {
		position := int32(0)
		if r.offset != nil {
			position = *r.offset
		}
		var total *int64
		first := true
		for {
			call := r
			call.offset = &position
			if !first {
				noCount := false
				call.total = &noCount
			}
			listing, _, err := call.Execute()
			if !yield(listing, err) || err != nil {
				return
			}
			count := int32(len(listing.GetEntities()))
			pagination := listing.GetPagination()
			if first {
				if pagination.Total != nil {
					total = pagination.Total
				}
				first = false
			}
			limit := pagination.Limit
			if count == 0 || limit == nil || count < *limit {
				return
			}
			position += count
			if total != nil && int64(position) >= *total {
				return
			}
		}
	}
}

// Entities iterates every Domain of ListDomains, page by page as Pages reads
// them, and stops at the first error.
func (r ListDomainsRequest) Entities() iter.Seq2[Domain, error] {
	return func(yield func(Domain, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Domain
				yield(none, err)
				return
			}
			for _, entity := range page.GetEntities() {
				if !yield(entity, nil) {
					return
				}
			}
		}
	}
}

// Export reads every record ListDomains matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListDomainsRequest) Export(field DomainFieldValue, fields ...DomainFieldValue) iter.Seq2[SparseDomain, error] {
	r.rtrFields = append([]DomainFieldValue{field}, fields...)
	return func(yield func(SparseDomain, error) bool) {
		var none SparseDomain
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListDomains: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListDomainsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseDomain
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListDomains matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListDomainsRequest) ExportTo(sink io.Writer, fields ...DomainFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListDomainsExport(r)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	// a body that ends before its json is closed fails as Export does, what came written
	end := &rtrJSONEnd{Writer: sink}
	written, err := io.Copy(end, resp.Body)
	if err == nil && !end.ended() {
		err = io.ErrUnexpectedEOF
	}
	return written, err
}

// rtrListDomainsExport sends the export and hands back the answer, its body unread.
func (a *DomainsAPIService) rtrListDomainsExport(r ListDomainsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListDomainsTarget(r)
	if err != nil {
		return nil, err
	}
	localVarQueryParams.Set("export", "true")
	localVarHeaderParams := map[string]string{"Accept": "application/json"}
	// the deadline of an export, which the request says it is
	req, err := a.client.prepareRequest(rtrExportContext(r.ctx), localVarPath, http.MethodGet, nil, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, err
	}
	resp, err := a.client.callAPI(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		return nil, rtrAPIError(body, resp)
	}
	return resp, nil
}

// PushTransferDomainRequest is a PushTransferDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type PushTransferDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *PushTransferDomainCommand
}

// Execute sends PushTransferDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded TransferDomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r PushTransferDomainRequest) Execute() (*ProcessResponse[TransferDomainResponse], *http.Response, error) {
	return r.api.rtrPushTransferDomainExecute(r)
}

// PushTransferDomain returns the request "Push transfer domain"; send it with Execute.
//
// Used to initiate a push transfer of a domain.
//
// API reference: https://realtimeregister.com/docs/api/domains/pushTransferDomain/
func (a *DomainsAPIService) PushTransferDomain(ctx context.Context, domainName string, command *PushTransferDomainCommand) PushTransferDomainRequest {
	return PushTransferDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrPushTransferDomainTarget is where PushTransferDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrPushTransferDomainTarget(r PushTransferDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/transfer/push"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/transfer/push", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("PushTransferDomain: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrPushTransferDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes TransferDomainResponse.
func (a *DomainsAPIService) rtrPushTransferDomainRequest(r PushTransferDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrPushTransferDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrPushTransferDomainExecute(r PushTransferDomainRequest) (*ProcessResponse[TransferDomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrPushTransferDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[TransferDomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult TransferDomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// RenewDomainRequest is a RenewDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RenewDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *RenewDomainCommand
}

// Execute sends RenewDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded DomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r RenewDomainRequest) Execute() (*ProcessResponse[DomainResponse], *http.Response, error) {
	return r.api.rtrRenewDomainExecute(r)
}

// RenewDomain returns the request "Renew Domain"; send it with Execute.
//
// Used to renew a domain.
//
// API reference: https://realtimeregister.com/docs/api/domains/renewDomain/
func (a *DomainsAPIService) RenewDomain(ctx context.Context, domainName string, command *RenewDomainCommand) RenewDomainRequest {
	return RenewDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrRenewDomainTarget is where RenewDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrRenewDomainTarget(r RenewDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/renew"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/renew", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("RenewDomain: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrRenewDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DomainResponse.
func (a *DomainsAPIService) rtrRenewDomainRequest(r RenewDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRenewDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrRenewDomainExecute(r RenewDomainRequest) (*ProcessResponse[DomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrRenewDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[DomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult DomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what RenewDomain would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r RenewDomainRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrRenewDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}
	localVarQueryParams.Set("quote", "true")
	localVarHeaderParams := map[string]string{"Accept": "application/json", "Content-Type": "application/json"}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, r.command, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}
	resp, err := a.client.callAPI(req)
	if err != nil || resp == nil {
		return nil, resp, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp, rtrAPIError(body, resp)
	}
	var quote QuoteResponse
	if err := a.client.decode(&quote, body, resp.Header.Get("Content-Type")); err != nil {
		// as Execute fails on an answer it cannot read: status 0, the body as sent
		return nil, resp, &APIError{
			body:  body,
			error: err.Error(),
		}
	}
	return &quote, resp, nil
}

// RestoreDomainRequest is a RestoreDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RestoreDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *RestoreDomainCommand
}

// Execute sends RestoreDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded DomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r RestoreDomainRequest) Execute() (*ProcessResponse[DomainResponse], *http.Response, error) {
	return r.api.rtrRestoreDomainExecute(r)
}

// RestoreDomain returns the request "Restore Domain"; send it with Execute.
//
// Used to restore a domain.
//
// API reference: https://realtimeregister.com/docs/api/domains/restoreDomain/
func (a *DomainsAPIService) RestoreDomain(ctx context.Context, domainName string, command *RestoreDomainCommand) RestoreDomainRequest {
	return RestoreDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrRestoreDomainTarget is where RestoreDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrRestoreDomainTarget(r RestoreDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/restore"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/restore", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("RestoreDomain: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrRestoreDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DomainResponse.
func (a *DomainsAPIService) rtrRestoreDomainRequest(r RestoreDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRestoreDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrRestoreDomainExecute(r RestoreDomainRequest) (*ProcessResponse[DomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrRestoreDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[DomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult DomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what RestoreDomain would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r RestoreDomainRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrRestoreDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}
	localVarQueryParams.Set("quote", "true")
	localVarHeaderParams := map[string]string{"Accept": "application/json", "Content-Type": "application/json"}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, r.command, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}
	resp, err := a.client.callAPI(req)
	if err != nil || resp == nil {
		return nil, resp, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp, rtrAPIError(body, resp)
	}
	var quote QuoteResponse
	if err := a.client.decode(&quote, body, resp.Header.Get("Content-Type")); err != nil {
		// as Execute fails on an answer it cannot read: status 0, the body as sent
		return nil, resp, &APIError{
			body:  body,
			error: err.Error(),
		}
	}
	return &quote, resp, nil
}

// TransferDomainRequest is a TransferDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type TransferDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *IncomingTransferDomainCommand
}

// Execute sends TransferDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded TransferDomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r TransferDomainRequest) Execute() (*ProcessResponse[TransferDomainResponse], *http.Response, error) {
	return r.api.rtrTransferDomainExecute(r)
}

// TransferDomain returns the request "Transfer Domain"; send it with Execute.
//
// Used to transfer a domain name to your account.
//
// API reference: https://realtimeregister.com/docs/api/domains/transferDomain/
func (a *DomainsAPIService) TransferDomain(ctx context.Context, domainName string, command *IncomingTransferDomainCommand) TransferDomainRequest {
	return TransferDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrTransferDomainTarget is where TransferDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrTransferDomainTarget(r TransferDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/transfer"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/transfer", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("TransferDomain: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrTransferDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes TransferDomainResponse.
func (a *DomainsAPIService) rtrTransferDomainRequest(r TransferDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrTransferDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	// this command carries the customer in its body; fill in the client's when the
	// caller left it unset, and never overwrite - or demand a client-level customer
	// for - one they set themselves
	if r.command != nil && r.command.Customer == nil {
		rtrCustomer, rtrErr := a.client.requireCustomer()
		if rtrErr != nil {
			return nil, nil, rtrErr
		}
		rtrFilled := *r.command
		rtrFilled.Customer = &rtrCustomer
		r.command = &rtrFilled
	}
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrTransferDomainExecute(r TransferDomainRequest) (*ProcessResponse[TransferDomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrTransferDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[TransferDomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult TransferDomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what TransferDomain would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r TransferDomainRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrTransferDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}
	localVarQueryParams.Set("quote", "true")
	localVarHeaderParams := map[string]string{"Accept": "application/json", "Content-Type": "application/json"}
	// the same fill as Execute: a quote prices the command that would be sent,
	// so it carries the client's customer too
	if r.command != nil && r.command.Customer == nil {
		rtrCustomer, rtrErr := a.client.requireCustomer()
		if rtrErr != nil {
			return nil, nil, rtrErr
		}
		rtrFilled := *r.command
		rtrFilled.Customer = &rtrCustomer
		r.command = &rtrFilled
	}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, r.command, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}
	resp, err := a.client.callAPI(req)
	if err != nil || resp == nil {
		return nil, resp, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp, rtrAPIError(body, resp)
	}
	var quote QuoteResponse
	if err := a.client.decode(&quote, body, resp.Header.Get("Content-Type")); err != nil {
		// as Execute fails on an answer it cannot read: status 0, the body as sent
		return nil, resp, &APIError{
			body:  body,
			error: err.Error(),
		}
	}
	return &quote, resp, nil
}

// UpdateDomainRequest is a UpdateDomain call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateDomainRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *UpdateDomainCommand
}

// Execute sends UpdateDomain, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded DomainResponse.
// The *http.Response is the raw answer, unchanged.
func (r UpdateDomainRequest) Execute() (*ProcessResponse[DomainResponse], *http.Response, error) {
	return r.api.rtrUpdateDomainExecute(r)
}

// UpdateDomain returns the request "Update Domain"; send it with Execute.
//
// Used to update a domain name. Only specified fields are updated, to remove an optional field specify it as empty.
//
// API reference: https://realtimeregister.com/docs/api/domains/updateDomain/
func (a *DomainsAPIService) UpdateDomain(ctx context.Context, domainName string, command *UpdateDomainCommand) UpdateDomainRequest {
	return UpdateDomainRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrUpdateDomainTarget is where UpdateDomain goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrUpdateDomainTarget(r UpdateDomainRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("UpdateDomain: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateDomainRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DomainResponse.
func (a *DomainsAPIService) rtrUpdateDomainRequest(r UpdateDomainRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrUpdateDomainExecute(r UpdateDomainRequest) (*ProcessResponse[DomainResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrUpdateDomainRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[DomainResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult DomainResponse
		err = a.client.decode(&localVarResult, localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
		if err != nil {
			// the command went through and the process exists; keep its id on the error
			return nil, localVarHTTPResponse, &APIError{
				body:      localVarBody,
				error:     err.Error(),
				processId: localVarReturnValue.ProcessID,
			}
		}
		localVarReturnValue.Result = &localVarResult
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what UpdateDomain would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r UpdateDomainRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrUpdateDomainTarget(r)
	if err != nil {
		return nil, nil, err
	}
	localVarQueryParams.Set("quote", "true")
	localVarHeaderParams := map[string]string{"Accept": "application/json", "Content-Type": "application/json"}
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, r.command, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}
	resp, err := a.client.callAPI(req)
	if err != nil || resp == nil {
		return nil, resp, err
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewBuffer(body))
	if err != nil {
		return nil, resp, err
	}
	if resp.StatusCode >= 300 {
		return nil, resp, rtrAPIError(body, resp)
	}
	var quote QuoteResponse
	if err := a.client.decode(&quote, body, resp.Header.Get("Content-Type")); err != nil {
		// as Execute fails on an answer it cannot read: status 0, the body as sent
		return nil, resp, &APIError{
			body:  body,
			error: err.Error(),
		}
	}
	return &quote, resp, nil
}

// UpdateDomainZoneRequest is a UpdateDomainZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateDomainZoneRequest struct {
	ctx        context.Context
	api        *DomainsAPIService
	domainName string
	command    *UpdateZoneCommand
}

// Execute sends UpdateDomainZone, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateDomainZoneRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateDomainZoneExecute(r)
}

// UpdateDomainZone returns the request "Update domain DNS zone"; send it with Execute.
//
// Used to update the managed DNS zone of a domain, without having to look up the ID of the zone. Behaves the same as updating the DNS zone by its ID.
//
// API reference: https://realtimeregister.com/docs/api/domains/updateDomainZone/
func (a *DomainsAPIService) UpdateDomainZone(ctx context.Context, domainName string, command *UpdateZoneCommand) UpdateDomainZoneRequest {
	return UpdateDomainZoneRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrUpdateDomainZoneTarget is where UpdateDomainZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DomainsAPIService) rtrUpdateDomainZoneTarget(r UpdateDomainZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/domains/{domainName}/zone/update"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/domains/{domainName}/zone/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("UpdateDomainZone: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateDomainZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DomainsAPIService) rtrUpdateDomainZoneRequest(r UpdateDomainZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateDomainZoneTarget(r)
	if err != nil {
		return nil, nil, err
	}

	localVarHeaderParams := make(map[string]string)
	// to determine the Content-Type header
	localVarHTTPContentTypes := []string{"application/json"}

	// set Content-Type header
	localVarHTTPContentType := selectHeaderContentType(localVarHTTPContentTypes)
	if localVarHTTPContentType != "" {
		localVarHeaderParams["Content-Type"] = localVarHTTPContentType
	}

	// to determine the Accept header
	localVarHTTPHeaderAccepts := []string{"application/json"}

	// set Accept header
	localVarHTTPHeaderAccept := selectHeaderAccept(localVarHTTPHeaderAccepts)
	if localVarHTTPHeaderAccept != "" {
		localVarHeaderParams["Accept"] = localVarHTTPHeaderAccept
	}
	// body params
	localVarPostBody = r.command
	req, err := a.client.prepareRequest(r.ctx, localVarPath, http.MethodPost, localVarPostBody, localVarHeaderParams, localVarQueryParams)
	if err != nil {
		return nil, nil, err
	}

	localVarHTTPResponse, err := a.client.callAPI(req)
	if err != nil || localVarHTTPResponse == nil {
		return nil, localVarHTTPResponse, err
	}

	localVarBody, err := io.ReadAll(localVarHTTPResponse.Body)
	localVarHTTPResponse.Body.Close()
	localVarHTTPResponse.Body = io.NopCloser(bytes.NewBuffer(localVarBody))
	if err != nil {
		return nil, localVarHTTPResponse, err
	}

	if localVarHTTPResponse.StatusCode >= 300 {
		return nil, localVarHTTPResponse, rtrAPIError(localVarBody, localVarHTTPResponse)
	}
	return localVarBody, localVarHTTPResponse, nil
}

func (a *DomainsAPIService) rtrUpdateDomainZoneExecute(r UpdateDomainZoneRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateDomainZoneRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}
