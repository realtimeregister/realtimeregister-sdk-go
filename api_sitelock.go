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

// SitelockAPIService holds the operations of SitelockAPI: each method returns a request,
// which Execute sends.
type SitelockAPIService service

// CreateSiteLockAccountRequest is a CreateSiteLockAccount call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateSiteLockAccountRequest struct {
	ctx      context.Context
	api      *SitelockAPIService
	username string
	command  *CreateSiteLockAccountCommand
}

// Execute sends CreateSiteLockAccount, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CreateSiteLockAccountRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCreateSiteLockAccountExecute(r)
}

// CreateSiteLockAccount returns the request "Create Account"; send it with Execute.
//
// Used to create a new SiteLock account with a site.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/createSiteLockAccount/
func (a *SitelockAPIService) CreateSiteLockAccount(ctx context.Context, username string, command *CreateSiteLockAccountCommand) CreateSiteLockAccountRequest {
	return CreateSiteLockAccountRequest{
		api:      a,
		ctx:      ctx,
		username: username,
		command:  command,
	}
}

// rtrCreateSiteLockAccountTarget is where CreateSiteLockAccount goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrCreateSiteLockAccountTarget(r CreateSiteLockAccountRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/accounts/{username}"
	localVarPath = strings.Replace(localVarPath, "{"+"username"+"}", rtrPathSegment(parameterValueToString(r.username, "username")), -1)
	if err := rtrCheckPath("/sitelock/accounts/{username}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.username) < 8 {
		return "", nil, reportError("username must be at least 8 characters")
	}
	if strlen(r.username) > 64 {
		return "", nil, reportError("username must be at most 64 characters")
	}
	if r.command == nil {
		return "", nil, reportError("CreateSiteLockAccount: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateSiteLockAccountRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SitelockAPIService) rtrCreateSiteLockAccountRequest(r CreateSiteLockAccountRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateSiteLockAccountTarget(r)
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

func (a *SitelockAPIService) rtrCreateSiteLockAccountExecute(r CreateSiteLockAccountRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCreateSiteLockAccountRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what CreateSiteLockAccount would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r CreateSiteLockAccountRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrCreateSiteLockAccountTarget(r)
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

// CreateSiteLockSiteRequest is a CreateSiteLockSite call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateSiteLockSiteRequest struct {
	ctx        context.Context
	api        *SitelockAPIService
	domainName string
	command    *CreateSiteLockSiteCommand
}

// Execute sends CreateSiteLockSite, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CreateSiteLockSiteRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCreateSiteLockSiteExecute(r)
}

// CreateSiteLockSite returns the request "Create Site"; send it with Execute.
//
// Used to create a new SiteLock site.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/createSiteLockSite/
func (a *SitelockAPIService) CreateSiteLockSite(ctx context.Context, domainName string, command *CreateSiteLockSiteCommand) CreateSiteLockSiteRequest {
	return CreateSiteLockSiteRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrCreateSiteLockSiteTarget is where CreateSiteLockSite goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrCreateSiteLockSiteTarget(r CreateSiteLockSiteRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/sites/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/sitelock/sites/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("CreateSiteLockSite: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateSiteLockSiteRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SitelockAPIService) rtrCreateSiteLockSiteRequest(r CreateSiteLockSiteRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateSiteLockSiteTarget(r)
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

func (a *SitelockAPIService) rtrCreateSiteLockSiteExecute(r CreateSiteLockSiteRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCreateSiteLockSiteRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what CreateSiteLockSite would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r CreateSiteLockSiteRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrCreateSiteLockSiteTarget(r)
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

// CreateSiteLockSSORequest is a CreateSiteLockSSO call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateSiteLockSSORequest struct {
	ctx      context.Context
	api      *SitelockAPIService
	username string
	site     *string
}

// Site sets site: The site to open after signing on
func (r CreateSiteLockSSORequest) Site(value string) CreateSiteLockSSORequest {
	r.site = &value
	return r
}

// Execute sends CreateSiteLockSSO and answers the decoded SiteLockSSOResponse. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r CreateSiteLockSSORequest) Execute() (*SiteLockSSOResponse, *http.Response, error) {
	return r.api.rtrCreateSiteLockSsoExecute(r)
}

// CreateSiteLockSSO returns the request "Create SiteLock SSO": set what it takes, then send it with Execute.
//
// Used to create a single sign-on SiteLock url to login with.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/createSiteLockSso/
func (a *SitelockAPIService) CreateSiteLockSSO(ctx context.Context, username string) CreateSiteLockSSORequest {
	return CreateSiteLockSSORequest{
		api:      a,
		ctx:      ctx,
		username: username,
	}
}

// rtrCreateSiteLockSsoTarget is where CreateSiteLockSSO goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrCreateSiteLockSsoTarget(r CreateSiteLockSSORequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/accounts/{username}/sso"
	localVarPath = strings.Replace(localVarPath, "{"+"username"+"}", rtrPathSegment(parameterValueToString(r.username, "username")), -1)
	if err := rtrCheckPath("/sitelock/accounts/{username}/sso", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	rtrAddQuery(localVarQueryParams, "site", r.site)
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateSiteLockSsoRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SiteLockSSOResponse.
func (a *SitelockAPIService) rtrCreateSiteLockSsoRequest(r CreateSiteLockSSORequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateSiteLockSsoTarget(r)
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

func (a *SitelockAPIService) rtrCreateSiteLockSsoExecute(r CreateSiteLockSSORequest) (*SiteLockSSOResponse, *http.Response, error) {
	var localVarReturnValue *SiteLockSSOResponse
	localVarBody, localVarHTTPResponse, err := a.rtrCreateSiteLockSsoRequest(r)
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

// DeleteSiteLockAccountRequest is a DeleteSiteLockAccount call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteSiteLockAccountRequest struct {
	ctx      context.Context
	api      *SitelockAPIService
	username string
}

// Execute sends DeleteSiteLockAccount, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteSiteLockAccountRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteSiteLockAccountExecute(r)
}

// DeleteSiteLockAccount returns the request "Delete SiteLock account"; send it with Execute.
//
// Used to delete a SiteLock account, all sites must be removed before a account can be deleted.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/deleteSiteLockAccount/
func (a *SitelockAPIService) DeleteSiteLockAccount(ctx context.Context, username string) DeleteSiteLockAccountRequest {
	return DeleteSiteLockAccountRequest{
		api:      a,
		ctx:      ctx,
		username: username,
	}
}

// rtrDeleteSiteLockAccountTarget is where DeleteSiteLockAccount goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrDeleteSiteLockAccountTarget(r DeleteSiteLockAccountRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/accounts/{username}"
	localVarPath = strings.Replace(localVarPath, "{"+"username"+"}", rtrPathSegment(parameterValueToString(r.username, "username")), -1)
	if err := rtrCheckPath("/sitelock/accounts/{username}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteSiteLockAccountRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SitelockAPIService) rtrDeleteSiteLockAccountRequest(r DeleteSiteLockAccountRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteSiteLockAccountTarget(r)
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

func (a *SitelockAPIService) rtrDeleteSiteLockAccountExecute(r DeleteSiteLockAccountRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteSiteLockAccountRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteSiteLockSiteRequest is a DeleteSiteLockSite call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteSiteLockSiteRequest struct {
	ctx        context.Context
	api        *SitelockAPIService
	domainName string
}

// Execute sends DeleteSiteLockSite, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteSiteLockSiteRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteSiteLockSiteExecute(r)
}

// DeleteSiteLockSite returns the request "Delete SiteLock site"; send it with Execute.
//
// Used to delete a SiteLock site and all its addOns.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/deleteSiteLockSite/
func (a *SitelockAPIService) DeleteSiteLockSite(ctx context.Context, domainName string) DeleteSiteLockSiteRequest {
	return DeleteSiteLockSiteRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrDeleteSiteLockSiteTarget is where DeleteSiteLockSite goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrDeleteSiteLockSiteTarget(r DeleteSiteLockSiteRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/sites/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/sitelock/sites/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrDeleteSiteLockSiteRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SitelockAPIService) rtrDeleteSiteLockSiteRequest(r DeleteSiteLockSiteRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteSiteLockSiteTarget(r)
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

func (a *SitelockAPIService) rtrDeleteSiteLockSiteExecute(r DeleteSiteLockSiteRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteSiteLockSiteRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetSiteLockAccountRequest is a GetSiteLockAccount call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetSiteLockAccountRequest struct {
	ctx       context.Context
	api       *SitelockAPIService
	username  string
	rtrFields []SiteLockAccountFieldValue
}

// Execute sends GetSiteLockAccount and answers the decoded SiteLockAccount. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetSiteLockAccountRequest) Execute() (*SiteLockAccount, *http.Response, error) {
	return r.api.rtrGetSiteLockAccountExecute(r)
}

// GetSiteLockAccount returns the request "Get SiteLock account"; send it with Execute.
//
// Used to get a SiteLock account.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/getSiteLockAccount/
func (a *SitelockAPIService) GetSiteLockAccount(ctx context.Context, username string) GetSiteLockAccountRequest {
	return GetSiteLockAccountRequest{
		api:      a,
		ctx:      ctx,
		username: username,
	}
}

// rtrGetSiteLockAccountTarget is where GetSiteLockAccount goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrGetSiteLockAccountTarget(r GetSiteLockAccountRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/accounts/{username}"
	localVarPath = strings.Replace(localVarPath, "{"+"username"+"}", rtrPathSegment(parameterValueToString(r.username, "username")), -1)
	if err := rtrCheckPath("/sitelock/accounts/{username}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetSiteLockAccountRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SiteLockAccount, SparseExecute
// SparseSiteLockAccount.
func (a *SitelockAPIService) rtrGetSiteLockAccountRequest(r GetSiteLockAccountRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetSiteLockAccountTarget(r)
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

func (a *SitelockAPIService) rtrGetSiteLockAccountExecute(r GetSiteLockAccountRequest) (*SiteLockAccount, *http.Response, error) {
	var localVarReturnValue *SiteLockAccount
	localVarBody, localVarHTTPResponse, err := a.rtrGetSiteLockAccountRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseSiteLockAccount: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetSiteLockAccountRequest) SparseExecute(field SiteLockAccountFieldValue, fields ...SiteLockAccountFieldValue) (*SparseSiteLockAccount, *http.Response, error) {
	r.rtrFields = append([]SiteLockAccountFieldValue{field}, fields...)
	return r.api.rtrGetSiteLockAccountSparseExecute(r)
}

func (a *SitelockAPIService) rtrGetSiteLockAccountSparseExecute(r GetSiteLockAccountRequest) (*SparseSiteLockAccount, *http.Response, error) {
	var localVarReturnValue *SparseSiteLockAccount
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetSiteLockAccount: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetSiteLockAccountRequest(r)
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

// GetSiteLockSiteRequest is a GetSiteLockSite call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetSiteLockSiteRequest struct {
	ctx        context.Context
	api        *SitelockAPIService
	domainName string
	rtrFields  []SiteLockSiteFieldValue
}

// Execute sends GetSiteLockSite and answers the decoded SiteLockSite. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetSiteLockSiteRequest) Execute() (*SiteLockSite, *http.Response, error) {
	return r.api.rtrGetSiteLockSiteExecute(r)
}

// GetSiteLockSite returns the request "Get SiteLock site"; send it with Execute.
//
// Used to get a SiteLock site.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/getSiteLockSite/
func (a *SitelockAPIService) GetSiteLockSite(ctx context.Context, domainName string) GetSiteLockSiteRequest {
	return GetSiteLockSiteRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrGetSiteLockSiteTarget is where GetSiteLockSite goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrGetSiteLockSiteTarget(r GetSiteLockSiteRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/sites/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/sitelock/sites/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrGetSiteLockSiteRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SiteLockSite, SparseExecute
// SparseSiteLockSite.
func (a *SitelockAPIService) rtrGetSiteLockSiteRequest(r GetSiteLockSiteRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetSiteLockSiteTarget(r)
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

func (a *SitelockAPIService) rtrGetSiteLockSiteExecute(r GetSiteLockSiteRequest) (*SiteLockSite, *http.Response, error) {
	var localVarReturnValue *SiteLockSite
	localVarBody, localVarHTTPResponse, err := a.rtrGetSiteLockSiteRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseSiteLockSite: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetSiteLockSiteRequest) SparseExecute(field SiteLockSiteFieldValue, fields ...SiteLockSiteFieldValue) (*SparseSiteLockSite, *http.Response, error) {
	r.rtrFields = append([]SiteLockSiteFieldValue{field}, fields...)
	return r.api.rtrGetSiteLockSiteSparseExecute(r)
}

func (a *SitelockAPIService) rtrGetSiteLockSiteSparseExecute(r GetSiteLockSiteRequest) (*SparseSiteLockSite, *http.Response, error) {
	var localVarReturnValue *SparseSiteLockSite
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetSiteLockSite: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetSiteLockSiteRequest(r)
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

// ListSiteLockAccountsRequest is a ListSiteLockAccounts call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListSiteLockAccountsRequest struct {
	ctx       context.Context
	api       *SitelockAPIService
	filter    []SiteLockAccountCondition
	order     []Order[rtrSiteLockAccountCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []SiteLockAccountFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListSiteLockAccounts's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListSiteLockAccountsRequest) Filter(conditions ...SiteLockAccountCondition) ListSiteLockAccountsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListSiteLockAccounts's documentation names.
func (r ListSiteLockAccountsRequest) Order(order ...SiteLockAccountOrderValue) ListSiteLockAccountsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListSiteLockAccountsRequest) Offset(value int32) ListSiteLockAccountsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListSiteLockAccountsRequest) Limit(value int32) ListSiteLockAccountsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListSiteLockAccountsRequest) Q(value string) ListSiteLockAccountsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListSiteLockAccountsRequest) Total(value bool) ListSiteLockAccountsRequest {
	r.total = &value
	return r
}

// Execute sends ListSiteLockAccounts and answers the decoded SiteLockAccountsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListSiteLockAccountsRequest) Execute() (*SiteLockAccountsList, *http.Response, error) {
	return r.api.rtrListSiteLockAccountsExecute(r)
}

// ListSiteLockAccounts returns the request "List SiteLock accounts": set what it takes, then send it with Execute.
//
// Used to list SiteLock accounts.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name        | Type                | Sortable |
//	| ----------- | ------------------- | -------- |
//	| brand       | String              | ✓        |
//	| username    | String              | ✓        |
//	| createdDate | Timestamp           | ✓        |
//	| updatedDate | Timestamp           | ✓        |
//	| site        | List <String> |          |
//	| plan        | String              |          |
//
// Filter takes the conditions built by the field handles of SiteLockAccountFilter, this listing's typed
// filter, and Order the values of SiteLockAccountOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/listSiteLockAccounts/
func (a *SitelockAPIService) ListSiteLockAccounts(ctx context.Context) ListSiteLockAccountsRequest {
	return ListSiteLockAccountsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListSiteLockAccountsTarget is where ListSiteLockAccounts goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrListSiteLockAccountsTarget(r ListSiteLockAccountsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/accounts"
	if err := rtrCheckPath("/sitelock/accounts", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListSiteLockAccountsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SiteLockAccountsList, SparseExecute
// SparseSiteLockAccountsList.
func (a *SitelockAPIService) rtrListSiteLockAccountsRequest(r ListSiteLockAccountsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListSiteLockAccountsTarget(r)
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

func (a *SitelockAPIService) rtrListSiteLockAccountsExecute(r ListSiteLockAccountsRequest) (*SiteLockAccountsList, *http.Response, error) {
	var localVarReturnValue *SiteLockAccountsList
	localVarBody, localVarHTTPResponse, err := a.rtrListSiteLockAccountsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseSiteLockAccountsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListSiteLockAccountsRequest) SparseExecute(field SiteLockAccountFieldValue, fields ...SiteLockAccountFieldValue) (*SparseSiteLockAccountsList, *http.Response, error) {
	r.rtrFields = append([]SiteLockAccountFieldValue{field}, fields...)
	return r.api.rtrListSiteLockAccountsSparseExecute(r)
}

func (a *SitelockAPIService) rtrListSiteLockAccountsSparseExecute(r ListSiteLockAccountsRequest) (*SparseSiteLockAccountsList, *http.Response, error) {
	var localVarReturnValue *SparseSiteLockAccountsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListSiteLockAccounts: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListSiteLockAccountsRequest(r)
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

// Count answers how many records ListSiteLockAccounts matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListSiteLockAccountsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListSiteLockAccounts: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListSiteLockAccounts: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListSiteLockAccountsRequest) Pages() iter.Seq2[*SiteLockAccountsList, error] {
	return func(yield func(*SiteLockAccountsList, error) bool) {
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

// Entities iterates every SiteLockAccount of ListSiteLockAccounts, page by page as Pages reads
// them, and stops at the first error.
func (r ListSiteLockAccountsRequest) Entities() iter.Seq2[SiteLockAccount, error] {
	return func(yield func(SiteLockAccount, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none SiteLockAccount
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

// Export reads every record ListSiteLockAccounts matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListSiteLockAccountsRequest) Export(field SiteLockAccountFieldValue, fields ...SiteLockAccountFieldValue) iter.Seq2[SparseSiteLockAccount, error] {
	r.rtrFields = append([]SiteLockAccountFieldValue{field}, fields...)
	return func(yield func(SparseSiteLockAccount, error) bool) {
		var none SparseSiteLockAccount
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListSiteLockAccounts: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListSiteLockAccountsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseSiteLockAccount
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListSiteLockAccounts matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListSiteLockAccountsRequest) ExportTo(sink io.Writer, fields ...SiteLockAccountFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListSiteLockAccountsExport(r)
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

// rtrListSiteLockAccountsExport sends the export and hands back the answer, its body unread.
func (a *SitelockAPIService) rtrListSiteLockAccountsExport(r ListSiteLockAccountsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListSiteLockAccountsTarget(r)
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

// ListSiteLockSitesRequest is a ListSiteLockSites call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListSiteLockSitesRequest struct {
	ctx       context.Context
	api       *SitelockAPIService
	filter    []SiteLockSiteCondition
	order     []Order[rtrSiteLockSiteCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []SiteLockSiteFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListSiteLockSites's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListSiteLockSitesRequest) Filter(conditions ...SiteLockSiteCondition) ListSiteLockSitesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListSiteLockSites's documentation names.
func (r ListSiteLockSitesRequest) Order(order ...SiteLockSiteOrderValue) ListSiteLockSitesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListSiteLockSitesRequest) Offset(value int32) ListSiteLockSitesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListSiteLockSitesRequest) Limit(value int32) ListSiteLockSitesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListSiteLockSitesRequest) Q(value string) ListSiteLockSitesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListSiteLockSitesRequest) Total(value bool) ListSiteLockSitesRequest {
	r.total = &value
	return r
}

// Execute sends ListSiteLockSites and answers the decoded SiteLockSitesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListSiteLockSitesRequest) Execute() (*SiteLockSitesList, *http.Response, error) {
	return r.api.rtrListSiteLockSitesExecute(r)
}

// ListSiteLockSites returns the request "List SiteLock sites": set what it takes, then send it with Execute.
//
// Used to list SiteLock sites.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name             | Type                   | Sortable |
//	| ---------------- | ---------------------- | -------- |
//	| domainName       | String                 | ✓        |
//	| createdDate      | Timestamp              | ✓        |
//	| updatedDate      | Timestamp              | ✓        |
//	| renewalDate      | Timestamp              | ✓        |
//	| account          | String                 | ✓        |
//	| plan             | String                 | ✓        |
//	| addOnId          | List <Integer>   |          |
//	| addOnRenewalDate | List <Timestamp> |          |
//	| addOnProduct     | String                 |          |
//
// Filter takes the conditions built by the field handles of SiteLockSiteFilter, this listing's typed
// filter, and Order the values of SiteLockSiteOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/listSiteLockSites/
func (a *SitelockAPIService) ListSiteLockSites(ctx context.Context) ListSiteLockSitesRequest {
	return ListSiteLockSitesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListSiteLockSitesTarget is where ListSiteLockSites goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrListSiteLockSitesTarget(r ListSiteLockSitesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/sites"
	if err := rtrCheckPath("/sitelock/sites", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListSiteLockSitesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SiteLockSitesList, SparseExecute
// SparseSiteLockSitesList.
func (a *SitelockAPIService) rtrListSiteLockSitesRequest(r ListSiteLockSitesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListSiteLockSitesTarget(r)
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

func (a *SitelockAPIService) rtrListSiteLockSitesExecute(r ListSiteLockSitesRequest) (*SiteLockSitesList, *http.Response, error) {
	var localVarReturnValue *SiteLockSitesList
	localVarBody, localVarHTTPResponse, err := a.rtrListSiteLockSitesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseSiteLockSitesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListSiteLockSitesRequest) SparseExecute(field SiteLockSiteFieldValue, fields ...SiteLockSiteFieldValue) (*SparseSiteLockSitesList, *http.Response, error) {
	r.rtrFields = append([]SiteLockSiteFieldValue{field}, fields...)
	return r.api.rtrListSiteLockSitesSparseExecute(r)
}

func (a *SitelockAPIService) rtrListSiteLockSitesSparseExecute(r ListSiteLockSitesRequest) (*SparseSiteLockSitesList, *http.Response, error) {
	var localVarReturnValue *SparseSiteLockSitesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListSiteLockSites: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListSiteLockSitesRequest(r)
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

// Count answers how many records ListSiteLockSites matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListSiteLockSitesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListSiteLockSites: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListSiteLockSites: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListSiteLockSitesRequest) Pages() iter.Seq2[*SiteLockSitesList, error] {
	return func(yield func(*SiteLockSitesList, error) bool) {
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

// Entities iterates every SiteLockSite of ListSiteLockSites, page by page as Pages reads
// them, and stops at the first error.
func (r ListSiteLockSitesRequest) Entities() iter.Seq2[SiteLockSite, error] {
	return func(yield func(SiteLockSite, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none SiteLockSite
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

// Export reads every record ListSiteLockSites matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListSiteLockSitesRequest) Export(field SiteLockSiteFieldValue, fields ...SiteLockSiteFieldValue) iter.Seq2[SparseSiteLockSite, error] {
	r.rtrFields = append([]SiteLockSiteFieldValue{field}, fields...)
	return func(yield func(SparseSiteLockSite, error) bool) {
		var none SparseSiteLockSite
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListSiteLockSites: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListSiteLockSitesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseSiteLockSite
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListSiteLockSites matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListSiteLockSitesRequest) ExportTo(sink io.Writer, fields ...SiteLockSiteFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListSiteLockSitesExport(r)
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

// rtrListSiteLockSitesExport sends the export and hands back the answer, its body unread.
func (a *SitelockAPIService) rtrListSiteLockSitesExport(r ListSiteLockSitesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListSiteLockSitesTarget(r)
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

// ResetSiteLockAccountPasswordRequest is a ResetSiteLockAccountPassword call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ResetSiteLockAccountPasswordRequest struct {
	ctx      context.Context
	api      *SitelockAPIService
	username string
	command  *ResetSiteLockAccountPasswordCommand
}

// Execute sends ResetSiteLockAccountPassword, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r ResetSiteLockAccountPasswordRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrResetSiteLockAccountPasswordExecute(r)
}

// ResetSiteLockAccountPassword returns the request "Account password reset"; send it with Execute.
//
// Used to reset the password of a sitelock account.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/resetSiteLockAccountPassword/
func (a *SitelockAPIService) ResetSiteLockAccountPassword(ctx context.Context, username string, command *ResetSiteLockAccountPasswordCommand) ResetSiteLockAccountPasswordRequest {
	return ResetSiteLockAccountPasswordRequest{
		api:      a,
		ctx:      ctx,
		username: username,
		command:  command,
	}
}

// rtrResetSiteLockAccountPasswordTarget is where ResetSiteLockAccountPassword goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrResetSiteLockAccountPasswordTarget(r ResetSiteLockAccountPasswordRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/accounts/{username}/resetpassword"
	localVarPath = strings.Replace(localVarPath, "{"+"username"+"}", rtrPathSegment(parameterValueToString(r.username, "username")), -1)
	if err := rtrCheckPath("/sitelock/accounts/{username}/resetpassword", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("ResetSiteLockAccountPassword: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrResetSiteLockAccountPasswordRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SitelockAPIService) rtrResetSiteLockAccountPasswordRequest(r ResetSiteLockAccountPasswordRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrResetSiteLockAccountPasswordTarget(r)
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

func (a *SitelockAPIService) rtrResetSiteLockAccountPasswordExecute(r ResetSiteLockAccountPasswordRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrResetSiteLockAccountPasswordRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateSiteLockSiteRequest is a UpdateSiteLockSite call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateSiteLockSiteRequest struct {
	ctx        context.Context
	api        *SitelockAPIService
	domainName string
	command    *UpdateSiteLockSiteCommand
}

// Execute sends UpdateSiteLockSite, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateSiteLockSiteRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateSiteLockSiteExecute(r)
}

// UpdateSiteLockSite returns the request "Update Site"; send it with Execute.
//
// Used to update a SiteLock site.
//
// API reference: https://realtimeregister.com/docs/api/sitelock/updateSiteLockSite/
func (a *SitelockAPIService) UpdateSiteLockSite(ctx context.Context, domainName string, command *UpdateSiteLockSiteCommand) UpdateSiteLockSiteRequest {
	return UpdateSiteLockSiteRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
		command:    command,
	}
}

// rtrUpdateSiteLockSiteTarget is where UpdateSiteLockSite goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SitelockAPIService) rtrUpdateSiteLockSiteTarget(r UpdateSiteLockSiteRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/sitelock/sites/{domainName}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/sitelock/sites/{domainName}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("UpdateSiteLockSite: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateSiteLockSiteRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SitelockAPIService) rtrUpdateSiteLockSiteRequest(r UpdateSiteLockSiteRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateSiteLockSiteTarget(r)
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

func (a *SitelockAPIService) rtrUpdateSiteLockSiteExecute(r UpdateSiteLockSiteRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateSiteLockSiteRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what UpdateSiteLockSite would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r UpdateSiteLockSiteRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrUpdateSiteLockSiteTarget(r)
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
