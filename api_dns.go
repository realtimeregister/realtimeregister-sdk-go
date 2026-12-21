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

// DNSAPIService holds the operations of DNSAPI: each method returns a request,
// which Execute sends.
type DNSAPIService service

// AckDSUpdateRequest is a AckDSUpdate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type AckDSUpdateRequest struct {
	ctx       context.Context
	api       *DNSAPIService
	processID int64
}

// Execute sends AckDSUpdate. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r AckDSUpdateRequest) Execute() (*http.Response, error) {
	return r.api.rtrAckDsUpdateExecute(r)
}

// AckDSUpdate returns the request "Acknowledge DS update"; send it with Execute.
//
// Used to notify the DNS service the DS record / Key Data has been updated at the domain provider and the key rollover can continue. Only applicable to unmanaged zones.
//
// API reference: https://realtimeregister.com/docs/api/dns/ackDsUpdate/
func (a *DNSAPIService) AckDSUpdate(ctx context.Context, processID int64) AckDSUpdateRequest {
	return AckDSUpdateRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
	}
}

// rtrAckDsUpdateTarget is where AckDSUpdate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrAckDsUpdateTarget(r AckDSUpdateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}/ack-ds-update"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}/ack-ds-update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrAckDsUpdateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrAckDsUpdateRequest(r AckDSUpdateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrAckDsUpdateTarget(r)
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

func (a *DNSAPIService) rtrAckDsUpdateExecute(r AckDSUpdateRequest) (*http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrAckDsUpdateRequest(r)
	if err != nil {
		return localVarHTTPResponse, err
	}
	return localVarHTTPResponse, nil
}

// CreateDNSTemplateRequest is a CreateDNSTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateDNSTemplateRequest struct {
	ctx     context.Context
	api     *DNSAPIService
	name    string
	command *CreateTemplateCommand
}

// Execute sends CreateDNSTemplate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CreateDNSTemplateRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCreateDnsTemplateExecute(r)
}

// CreateDNSTemplate returns the request "Create DNS template"; send it with Execute.
//
// Used to create a DNS template.
//
// DNS templates are used as a template of DNS-records to create/update Premium or Basic DNS-zones when creating/updating
// domains with a Premium or Basic DNS-zone.
//
// API reference: https://realtimeregister.com/docs/api/dns/createDnsTemplate/
func (a *DNSAPIService) CreateDNSTemplate(ctx context.Context, name string, command *CreateTemplateCommand) CreateDNSTemplateRequest {
	return CreateDNSTemplateRequest{
		api:     a,
		ctx:     ctx,
		name:    name,
		command: command,
	}
}

// rtrCreateDnsTemplateTarget is where CreateDNSTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrCreateDnsTemplateTarget(r CreateDNSTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/dnstemplates/{name}"
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/dnstemplates/{name}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.name) < 3 {
		return "", nil, reportError("name must be at least 3 characters")
	}
	if strlen(r.name) > 40 {
		return "", nil, reportError("name must be at most 40 characters")
	}
	if r.command == nil {
		return "", nil, reportError("CreateDNSTemplate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateDnsTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrCreateDnsTemplateRequest(r CreateDNSTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateDnsTemplateTarget(r)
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

func (a *DNSAPIService) rtrCreateDnsTemplateExecute(r CreateDNSTemplateRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCreateDnsTemplateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// CreateDNSZoneRequest is a CreateDNSZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateDNSZoneRequest struct {
	ctx     context.Context
	api     *DNSAPIService
	command *CreateZoneCommand
}

// Execute sends CreateDNSZone, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded CreateDNSZoneResponse.
// The *http.Response is the raw answer, unchanged.
func (r CreateDNSZoneRequest) Execute() (*ProcessResponse[CreateDNSZoneResponse], *http.Response, error) {
	return r.api.rtrCreateDnsZoneExecute(r)
}

// CreateDNSZone returns the request "Create DNS zone"; send it with Execute.
//
// Used to create an unmanaged DNS zone, only one zone can exist per service. If a zone exists for the specified service that is pending deletion, the existing zone is removed immediately in order to allow the creation of the new zone.
//
// For a description of the different DNS services and their capabilities, see our
// [Knowledge Base](https://kb.realtimeregister.com/article/355-dns-zones).
//
// API reference: https://realtimeregister.com/docs/api/dns/createDnsZone/
func (a *DNSAPIService) CreateDNSZone(ctx context.Context, command *CreateZoneCommand) CreateDNSZoneRequest {
	return CreateDNSZoneRequest{
		api:     a,
		ctx:     ctx,
		command: command,
	}
}

// rtrCreateDnsZoneTarget is where CreateDNSZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrCreateDnsZoneTarget(r CreateDNSZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones"
	if err := rtrCheckPath("/dns/zones", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("CreateDNSZone: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateDnsZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CreateDNSZoneResponse.
func (a *DNSAPIService) rtrCreateDnsZoneRequest(r CreateDNSZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateDnsZoneTarget(r)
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

func (a *DNSAPIService) rtrCreateDnsZoneExecute(r CreateDNSZoneRequest) (*ProcessResponse[CreateDNSZoneResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrCreateDnsZoneRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[CreateDNSZoneResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult CreateDNSZoneResponse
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

// DeleteDNSTemplateRequest is a DeleteDNSTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteDNSTemplateRequest struct {
	ctx  context.Context
	api  *DNSAPIService
	name string
}

// Execute sends DeleteDNSTemplate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteDNSTemplateRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteDnsTemplateExecute(r)
}

// DeleteDNSTemplate returns the request "Delete DNS template"; send it with Execute.
//
// Used to delete a DNS template.
//
// API reference: https://realtimeregister.com/docs/api/dns/deleteDnsTemplate/
func (a *DNSAPIService) DeleteDNSTemplate(ctx context.Context, name string) DeleteDNSTemplateRequest {
	return DeleteDNSTemplateRequest{
		api:  a,
		ctx:  ctx,
		name: name,
	}
}

// rtrDeleteDnsTemplateTarget is where DeleteDNSTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrDeleteDnsTemplateTarget(r DeleteDNSTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/dnstemplates/{name}"
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/dnstemplates/{name}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.name) < 3 {
		return "", nil, reportError("name must be at least 3 characters")
	}
	if strlen(r.name) > 40 {
		return "", nil, reportError("name must be at most 40 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteDnsTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrDeleteDnsTemplateRequest(r DeleteDNSTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteDnsTemplateTarget(r)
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

func (a *DNSAPIService) rtrDeleteDnsTemplateExecute(r DeleteDNSTemplateRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteDnsTemplateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteDNSZoneRequest is a DeleteDNSZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteDNSZoneRequest struct {
	ctx    context.Context
	api    *DNSAPIService
	zoneID int64
}

// Execute sends DeleteDNSZone, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteDNSZoneRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteDnsZoneExecute(r)
}

// DeleteDNSZone returns the request "Delete DNS zone"; send it with Execute.
//
// Used to delete a DNS zone.
//
// Managed zones can only be removed through [domain update](/docs/api/domains/updateDomain/)
// and are automatically removed when the domain is deleted or transferred out.
//
// API reference: https://realtimeregister.com/docs/api/dns/deleteDnsZone/
func (a *DNSAPIService) DeleteDNSZone(ctx context.Context, zoneID int64) DeleteDNSZoneRequest {
	return DeleteDNSZoneRequest{
		api:    a,
		ctx:    ctx,
		zoneID: zoneID,
	}
}

// rtrDeleteDnsZoneTarget is where DeleteDNSZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrDeleteDnsZoneTarget(r DeleteDNSZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones/{zoneId}"
	localVarPath = strings.Replace(localVarPath, "{"+"zoneId"+"}", rtrPathSegment(parameterValueToString(r.zoneID, "zoneID")), -1)
	if err := rtrCheckPath("/dns/zones/{zoneId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteDnsZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrDeleteDnsZoneRequest(r DeleteDNSZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteDnsZoneTarget(r)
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

func (a *DNSAPIService) rtrDeleteDnsZoneExecute(r DeleteDNSZoneRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteDnsZoneRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetDNSTemplateRequest is a GetDNSTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetDNSTemplateRequest struct {
	ctx       context.Context
	api       *DNSAPIService
	name      string
	rtrFields []DNSTemplateFieldValue
}

// Execute sends GetDNSTemplate and answers the decoded DNSTemplate. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetDNSTemplateRequest) Execute() (*DNSTemplate, *http.Response, error) {
	return r.api.rtrGetDnsTemplateExecute(r)
}

// GetDNSTemplate returns the request "Get template"; send it with Execute.
//
// Used to get a template.
//
// API reference: https://realtimeregister.com/docs/api/dns/getDnsTemplate/
func (a *DNSAPIService) GetDNSTemplate(ctx context.Context, name string) GetDNSTemplateRequest {
	return GetDNSTemplateRequest{
		api:  a,
		ctx:  ctx,
		name: name,
	}
}

// rtrGetDnsTemplateTarget is where GetDNSTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrGetDnsTemplateTarget(r GetDNSTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/dnstemplates/{name}"
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/dnstemplates/{name}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.name) < 3 {
		return "", nil, reportError("name must be at least 3 characters")
	}
	if strlen(r.name) > 40 {
		return "", nil, reportError("name must be at most 40 characters")
	}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetDnsTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DNSTemplate, SparseExecute
// SparseDNSTemplate.
func (a *DNSAPIService) rtrGetDnsTemplateRequest(r GetDNSTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetDnsTemplateTarget(r)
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

func (a *DNSAPIService) rtrGetDnsTemplateExecute(r GetDNSTemplateRequest) (*DNSTemplate, *http.Response, error) {
	var localVarReturnValue *DNSTemplate
	localVarBody, localVarHTTPResponse, err := a.rtrGetDnsTemplateRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseDNSTemplate: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetDNSTemplateRequest) SparseExecute(field DNSTemplateFieldValue, fields ...DNSTemplateFieldValue) (*SparseDNSTemplate, *http.Response, error) {
	r.rtrFields = append([]DNSTemplateFieldValue{field}, fields...)
	return r.api.rtrGetDnsTemplateSparseExecute(r)
}

func (a *DNSAPIService) rtrGetDnsTemplateSparseExecute(r GetDNSTemplateRequest) (*SparseDNSTemplate, *http.Response, error) {
	var localVarReturnValue *SparseDNSTemplate
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetDNSTemplate: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetDnsTemplateRequest(r)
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

// GetDNSZoneRequest is a GetDNSZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetDNSZoneRequest struct {
	ctx       context.Context
	api       *DNSAPIService
	zoneID    int64
	rtrFields []DNSZoneFieldValue
}

// Execute sends GetDNSZone and answers the decoded DNSZone. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetDNSZoneRequest) Execute() (*DNSZone, *http.Response, error) {
	return r.api.rtrGetDnsZoneExecute(r)
}

// GetDNSZone returns the request "Get DNS zone"; send it with Execute.
//
// Used to get a DNS zone. For managed zones this call is also available on the url `/domains/{domainName}/zone`.
//
// API reference: https://realtimeregister.com/docs/api/dns/getDnsZone/
func (a *DNSAPIService) GetDNSZone(ctx context.Context, zoneID int64) GetDNSZoneRequest {
	return GetDNSZoneRequest{
		api:    a,
		ctx:    ctx,
		zoneID: zoneID,
	}
}

// rtrGetDnsZoneTarget is where GetDNSZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrGetDnsZoneTarget(r GetDNSZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones/{zoneId}"
	localVarPath = strings.Replace(localVarPath, "{"+"zoneId"+"}", rtrPathSegment(parameterValueToString(r.zoneID, "zoneID")), -1)
	if err := rtrCheckPath("/dns/zones/{zoneId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetDnsZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DNSZone, SparseExecute
// SparseDNSZone.
func (a *DNSAPIService) rtrGetDnsZoneRequest(r GetDNSZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetDnsZoneTarget(r)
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

func (a *DNSAPIService) rtrGetDnsZoneExecute(r GetDNSZoneRequest) (*DNSZone, *http.Response, error) {
	var localVarReturnValue *DNSZone
	localVarBody, localVarHTTPResponse, err := a.rtrGetDnsZoneRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseDNSZone: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetDNSZoneRequest) SparseExecute(field DNSZoneFieldValue, fields ...DNSZoneFieldValue) (*SparseDNSZone, *http.Response, error) {
	r.rtrFields = append([]DNSZoneFieldValue{field}, fields...)
	return r.api.rtrGetDnsZoneSparseExecute(r)
}

func (a *DNSAPIService) rtrGetDnsZoneSparseExecute(r GetDNSZoneRequest) (*SparseDNSZone, *http.Response, error) {
	var localVarReturnValue *SparseDNSZone
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetDNSZone: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetDnsZoneRequest(r)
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

// GetDNSZoneStatisticsRequest is a GetDNSZoneStatistics call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetDNSZoneStatisticsRequest struct {
	ctx       context.Context
	api       *DNSAPIService
	zoneID    int64
	rtrFields []DNSZoneStatsFieldValue
}

// Execute sends GetDNSZoneStatistics and answers the decoded DNSZoneStats. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetDNSZoneStatisticsRequest) Execute() (*DNSZoneStats, *http.Response, error) {
	return r.api.rtrGetDnsZoneStatisticsExecute(r)
}

// GetDNSZoneStatistics returns the request "Get DNS zone statistics"; send it with Execute.
//
// Used to get DNS zone statistics.
//
// API reference: https://realtimeregister.com/docs/api/dns/getDnsZoneStatistics/
func (a *DNSAPIService) GetDNSZoneStatistics(ctx context.Context, zoneID int64) GetDNSZoneStatisticsRequest {
	return GetDNSZoneStatisticsRequest{
		api:    a,
		ctx:    ctx,
		zoneID: zoneID,
	}
}

// rtrGetDnsZoneStatisticsTarget is where GetDNSZoneStatistics goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrGetDnsZoneStatisticsTarget(r GetDNSZoneStatisticsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones/{zoneId}/stats"
	localVarPath = strings.Replace(localVarPath, "{"+"zoneId"+"}", rtrPathSegment(parameterValueToString(r.zoneID, "zoneID")), -1)
	if err := rtrCheckPath("/dns/zones/{zoneId}/stats", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetDnsZoneStatisticsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DNSZoneStats, SparseExecute
// SparseDNSZoneStats.
func (a *DNSAPIService) rtrGetDnsZoneStatisticsRequest(r GetDNSZoneStatisticsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetDnsZoneStatisticsTarget(r)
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

func (a *DNSAPIService) rtrGetDnsZoneStatisticsExecute(r GetDNSZoneStatisticsRequest) (*DNSZoneStats, *http.Response, error) {
	var localVarReturnValue *DNSZoneStats
	localVarBody, localVarHTTPResponse, err := a.rtrGetDnsZoneStatisticsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseDNSZoneStats: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetDNSZoneStatisticsRequest) SparseExecute(field DNSZoneStatsFieldValue, fields ...DNSZoneStatsFieldValue) (*SparseDNSZoneStats, *http.Response, error) {
	r.rtrFields = append([]DNSZoneStatsFieldValue{field}, fields...)
	return r.api.rtrGetDnsZoneStatisticsSparseExecute(r)
}

func (a *DNSAPIService) rtrGetDnsZoneStatisticsSparseExecute(r GetDNSZoneStatisticsRequest) (*SparseDNSZoneStats, *http.Response, error) {
	var localVarReturnValue *SparseDNSZoneStats
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetDNSZoneStatistics: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetDnsZoneStatisticsRequest(r)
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

// KeyRolloverDNSZoneRequest is a KeyRolloverDNSZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type KeyRolloverDNSZoneRequest struct {
	ctx    context.Context
	api    *DNSAPIService
	zoneID int64
}

// Execute sends KeyRolloverDNSZone. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r KeyRolloverDNSZoneRequest) Execute() (*http.Response, error) {
	return r.api.rtrKeyRolloverDnsZoneExecute(r)
}

// KeyRolloverDNSZone returns the request "Request a key rollover for a DNSSEC signed zone"; send it with Execute.
//
// Request a key rollover for a DNSSEC signed zone. Normally this is initiated by the DNS service when necessary, this call can however be used to initiate the process to test your key rollover automation for unmanaged zones.
//
// API reference: https://realtimeregister.com/docs/api/dns/keyRolloverDnsZone/
func (a *DNSAPIService) KeyRolloverDNSZone(ctx context.Context, zoneID int64) KeyRolloverDNSZoneRequest {
	return KeyRolloverDNSZoneRequest{
		api:    a,
		ctx:    ctx,
		zoneID: zoneID,
	}
}

// rtrKeyRolloverDnsZoneTarget is where KeyRolloverDNSZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrKeyRolloverDnsZoneTarget(r KeyRolloverDNSZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones/{zoneId}/key-rollover"
	localVarPath = strings.Replace(localVarPath, "{"+"zoneId"+"}", rtrPathSegment(parameterValueToString(r.zoneID, "zoneID")), -1)
	if err := rtrCheckPath("/dns/zones/{zoneId}/key-rollover", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrKeyRolloverDnsZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrKeyRolloverDnsZoneRequest(r KeyRolloverDNSZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrKeyRolloverDnsZoneTarget(r)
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

func (a *DNSAPIService) rtrKeyRolloverDnsZoneExecute(r KeyRolloverDNSZoneRequest) (*http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrKeyRolloverDnsZoneRequest(r)
	if err != nil {
		return localVarHTTPResponse, err
	}
	return localVarHTTPResponse, nil
}

// ListDNSTemplatesRequest is a ListDNSTemplates call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListDNSTemplatesRequest struct {
	ctx       context.Context
	api       *DNSAPIService
	filter    []DNSTemplateCondition
	order     []Order[rtrDnsTemplateCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []DNSTemplateFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListDNSTemplates's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListDNSTemplatesRequest) Filter(conditions ...DNSTemplateCondition) ListDNSTemplatesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListDNSTemplates's documentation names.
func (r ListDNSTemplatesRequest) Order(order ...DNSTemplateOrderValue) ListDNSTemplatesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListDNSTemplatesRequest) Offset(value int32) ListDNSTemplatesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListDNSTemplatesRequest) Limit(value int32) ListDNSTemplatesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListDNSTemplatesRequest) Q(value string) ListDNSTemplatesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListDNSTemplatesRequest) Total(value bool) ListDNSTemplatesRequest {
	r.total = &value
	return r
}

// Execute sends ListDNSTemplates and answers the decoded DNSTemplatesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListDNSTemplatesRequest) Execute() (*DNSTemplatesList, *http.Response, error) {
	return r.api.rtrListDnsTemplatesExecute(r)
}

// ListDNSTemplates returns the request "List templates": set what it takes, then send it with Execute.
//
// Used to list and search templates.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name        | Type      | Sortable |
//	| ----------- | --------- | -------- |
//	| name        | String    | ✓        |
//	| createdDate | Timestamp | ✓        |
//	| updatedDate | Timestamp | ✓        |
//
// Filter takes the conditions built by the field handles of DNSTemplateFilter, this listing's typed
// filter, and Order the values of DNSTemplateOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/dns/listDnsTemplates/
func (a *DNSAPIService) ListDNSTemplates(ctx context.Context) ListDNSTemplatesRequest {
	return ListDNSTemplatesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListDnsTemplatesTarget is where ListDNSTemplates goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrListDnsTemplatesTarget(r ListDNSTemplatesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/dnstemplates"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/dnstemplates", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListDnsTemplatesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DNSTemplatesList, SparseExecute
// SparseDNSTemplatesList.
func (a *DNSAPIService) rtrListDnsTemplatesRequest(r ListDNSTemplatesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListDnsTemplatesTarget(r)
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

func (a *DNSAPIService) rtrListDnsTemplatesExecute(r ListDNSTemplatesRequest) (*DNSTemplatesList, *http.Response, error) {
	var localVarReturnValue *DNSTemplatesList
	localVarBody, localVarHTTPResponse, err := a.rtrListDnsTemplatesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseDNSTemplatesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListDNSTemplatesRequest) SparseExecute(field DNSTemplateFieldValue, fields ...DNSTemplateFieldValue) (*SparseDNSTemplatesList, *http.Response, error) {
	r.rtrFields = append([]DNSTemplateFieldValue{field}, fields...)
	return r.api.rtrListDnsTemplatesSparseExecute(r)
}

func (a *DNSAPIService) rtrListDnsTemplatesSparseExecute(r ListDNSTemplatesRequest) (*SparseDNSTemplatesList, *http.Response, error) {
	var localVarReturnValue *SparseDNSTemplatesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListDNSTemplates: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListDnsTemplatesRequest(r)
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

// Count answers how many records ListDNSTemplates matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListDNSTemplatesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListDNSTemplates: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListDNSTemplates: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListDNSTemplatesRequest) Pages() iter.Seq2[*DNSTemplatesList, error] {
	return func(yield func(*DNSTemplatesList, error) bool) {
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

// Entities iterates every DNSTemplate of ListDNSTemplates, page by page as Pages reads
// them, and stops at the first error.
func (r ListDNSTemplatesRequest) Entities() iter.Seq2[DNSTemplate, error] {
	return func(yield func(DNSTemplate, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none DNSTemplate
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

// Export reads every record ListDNSTemplates matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListDNSTemplatesRequest) Export(field DNSTemplateFieldValue, fields ...DNSTemplateFieldValue) iter.Seq2[SparseDNSTemplate, error] {
	r.rtrFields = append([]DNSTemplateFieldValue{field}, fields...)
	return func(yield func(SparseDNSTemplate, error) bool) {
		var none SparseDNSTemplate
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListDNSTemplates: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListDnsTemplatesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseDNSTemplate
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListDNSTemplates matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListDNSTemplatesRequest) ExportTo(sink io.Writer, fields ...DNSTemplateFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListDnsTemplatesExport(r)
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

// rtrListDnsTemplatesExport sends the export and hands back the answer, its body unread.
func (a *DNSAPIService) rtrListDnsTemplatesExport(r ListDNSTemplatesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListDnsTemplatesTarget(r)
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

// ListDNSZonesRequest is a ListDNSZones call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListDNSZonesRequest struct {
	ctx       context.Context
	api       *DNSAPIService
	filter    []DNSZoneCondition
	order     []Order[rtrDnsZoneCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []DNSZoneFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListDNSZones's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListDNSZonesRequest) Filter(conditions ...DNSZoneCondition) ListDNSZonesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListDNSZones's documentation names.
func (r ListDNSZonesRequest) Order(order ...DNSZoneOrderValue) ListDNSZonesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListDNSZonesRequest) Offset(value int32) ListDNSZonesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListDNSZonesRequest) Limit(value int32) ListDNSZonesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListDNSZonesRequest) Q(value string) ListDNSZonesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListDNSZonesRequest) Total(value bool) ListDNSZonesRequest {
	r.total = &value
	return r
}

// Execute sends ListDNSZones and answers the decoded DNSZonesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListDNSZonesRequest) Execute() (*DNSZonesList, *http.Response, error) {
	return r.api.rtrListDnsZonesExecute(r)
}

// ListDNSZones returns the request "List DNS zones": set what it takes, then send it with Execute.
//
// Used to list and search DNS zones.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name         | Type                | Sortable |
//	| ------------ | ------------------- | -------- |
//	| id           | Integer             | ✓        |
//	| name         | String              | ✓        |
//	| createdDate  | Timestamp           | ✓        |
//	| updatedDate  | Timestamp           | ✓        |
//	| deletionDate | Timestamp           | ✓        |
//	| service      | Enum                | ✓        |
//	| template     | String              | ✓        |
//	| master       | String              | ✓        |
//	| dnssec       | Boolean             | ✓        |
//	| ns           | List <String> |          |
//	| managed      | Boolean             | ✓        |
//	| content      | List <String> |          |
//	| publicKey    | List <String> |          |
//
// Filter takes the conditions built by the field handles of DNSZoneFilter, this listing's typed
// filter, and Order the values of DNSZoneOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/dns/listDnsZones/
func (a *DNSAPIService) ListDNSZones(ctx context.Context) ListDNSZonesRequest {
	return ListDNSZonesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListDnsZonesTarget is where ListDNSZones goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrListDnsZonesTarget(r ListDNSZonesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones"
	if err := rtrCheckPath("/dns/zones", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListDnsZonesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes DNSZonesList, SparseExecute
// SparseDNSZonesList.
func (a *DNSAPIService) rtrListDnsZonesRequest(r ListDNSZonesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListDnsZonesTarget(r)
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

func (a *DNSAPIService) rtrListDnsZonesExecute(r ListDNSZonesRequest) (*DNSZonesList, *http.Response, error) {
	var localVarReturnValue *DNSZonesList
	localVarBody, localVarHTTPResponse, err := a.rtrListDnsZonesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseDNSZonesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListDNSZonesRequest) SparseExecute(field DNSZoneFieldValue, fields ...DNSZoneFieldValue) (*SparseDNSZonesList, *http.Response, error) {
	r.rtrFields = append([]DNSZoneFieldValue{field}, fields...)
	return r.api.rtrListDnsZonesSparseExecute(r)
}

func (a *DNSAPIService) rtrListDnsZonesSparseExecute(r ListDNSZonesRequest) (*SparseDNSZonesList, *http.Response, error) {
	var localVarReturnValue *SparseDNSZonesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListDNSZones: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListDnsZonesRequest(r)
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

// Count answers how many records ListDNSZones matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListDNSZonesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListDNSZones: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListDNSZones: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListDNSZonesRequest) Pages() iter.Seq2[*DNSZonesList, error] {
	return func(yield func(*DNSZonesList, error) bool) {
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

// Entities iterates every DNSZone of ListDNSZones, page by page as Pages reads
// them, and stops at the first error.
func (r ListDNSZonesRequest) Entities() iter.Seq2[DNSZone, error] {
	return func(yield func(DNSZone, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none DNSZone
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

// Export reads every record ListDNSZones matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListDNSZonesRequest) Export(field DNSZoneFieldValue, fields ...DNSZoneFieldValue) iter.Seq2[SparseDNSZone, error] {
	r.rtrFields = append([]DNSZoneFieldValue{field}, fields...)
	return func(yield func(SparseDNSZone, error) bool) {
		var none SparseDNSZone
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListDNSZones: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListDnsZonesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseDNSZone
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListDNSZones matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListDNSZonesRequest) ExportTo(sink io.Writer, fields ...DNSZoneFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListDnsZonesExport(r)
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

// rtrListDnsZonesExport sends the export and hands back the answer, its body unread.
func (a *DNSAPIService) rtrListDnsZonesExport(r ListDNSZonesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListDnsZonesTarget(r)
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

// RetrieveDNSZoneRequest is a RetrieveDNSZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RetrieveDNSZoneRequest struct {
	ctx    context.Context
	api    *DNSAPIService
	zoneID int64
}

// Execute sends RetrieveDNSZone, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r RetrieveDNSZoneRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrRetrieveDnsZoneExecute(r)
}

// RetrieveDNSZone returns the request "Retrieve a zone from its master"; send it with Execute.
//
// Initiate a retrieval from the master. Normally this is initiated via DNS NOTIFY, this call can however be used for debugging purposes.
//
// API reference: https://realtimeregister.com/docs/api/dns/retrieveDnsZone/
func (a *DNSAPIService) RetrieveDNSZone(ctx context.Context, zoneID int64) RetrieveDNSZoneRequest {
	return RetrieveDNSZoneRequest{
		api:    a,
		ctx:    ctx,
		zoneID: zoneID,
	}
}

// rtrRetrieveDnsZoneTarget is where RetrieveDNSZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrRetrieveDnsZoneTarget(r RetrieveDNSZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones/{zoneId}/retrieve"
	localVarPath = strings.Replace(localVarPath, "{"+"zoneId"+"}", rtrPathSegment(parameterValueToString(r.zoneID, "zoneID")), -1)
	if err := rtrCheckPath("/dns/zones/{zoneId}/retrieve", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrRetrieveDnsZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrRetrieveDnsZoneRequest(r RetrieveDNSZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRetrieveDnsZoneTarget(r)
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

func (a *DNSAPIService) rtrRetrieveDnsZoneExecute(r RetrieveDNSZoneRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrRetrieveDnsZoneRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateDNSTemplateRequest is a UpdateDNSTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateDNSTemplateRequest struct {
	ctx     context.Context
	api     *DNSAPIService
	name    string
	command *UpdateTemplateCommand
}

// Execute sends UpdateDNSTemplate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateDNSTemplateRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateDnsTemplateExecute(r)
}

// UpdateDNSTemplate returns the request "Update DNS template"; send it with Execute.
//
// Used to update a DNS template.
//
// DNS templates can be linked to multiple zones. When a DNS-template is then updated, the update will be forced to all
// zones connected to that template.
//
// API reference: https://realtimeregister.com/docs/api/dns/updateDnsTemplate/
func (a *DNSAPIService) UpdateDNSTemplate(ctx context.Context, name string, command *UpdateTemplateCommand) UpdateDNSTemplateRequest {
	return UpdateDNSTemplateRequest{
		api:     a,
		ctx:     ctx,
		name:    name,
		command: command,
	}
}

// rtrUpdateDnsTemplateTarget is where UpdateDNSTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrUpdateDnsTemplateTarget(r UpdateDNSTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/dnstemplates/{name}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/dnstemplates/{name}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.name) < 3 {
		return "", nil, reportError("name must be at least 3 characters")
	}
	if strlen(r.name) > 40 {
		return "", nil, reportError("name must be at most 40 characters")
	}
	if r.command == nil {
		return "", nil, reportError("UpdateDNSTemplate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateDnsTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrUpdateDnsTemplateRequest(r UpdateDNSTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateDnsTemplateTarget(r)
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

func (a *DNSAPIService) rtrUpdateDnsTemplateExecute(r UpdateDNSTemplateRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateDnsTemplateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateDNSZoneRequest is a UpdateDNSZone call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateDNSZoneRequest struct {
	ctx     context.Context
	api     *DNSAPIService
	zoneID  int64
	command *UpdateZoneCommand
}

// Execute sends UpdateDNSZone, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateDNSZoneRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateDnsZoneExecute(r)
}

// UpdateDNSZone returns the request "Update DNS zone"; send it with Execute.
//
// Used to update a DNS zone. For managed zones this call is also available on the url `/domains/{domainName}/zone/update`.
//
// For managed zones the name servers and DNSSEC settings can only be changed through
// [domain update](/docs/api/domains/updateDomain/).
//
// API reference: https://realtimeregister.com/docs/api/dns/updateDnsZone/
func (a *DNSAPIService) UpdateDNSZone(ctx context.Context, zoneID int64, command *UpdateZoneCommand) UpdateDNSZoneRequest {
	return UpdateDNSZoneRequest{
		api:     a,
		ctx:     ctx,
		zoneID:  zoneID,
		command: command,
	}
}

// rtrUpdateDnsZoneTarget is where UpdateDNSZone goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *DNSAPIService) rtrUpdateDnsZoneTarget(r UpdateDNSZoneRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/dns/zones/{zoneId}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"zoneId"+"}", rtrPathSegment(parameterValueToString(r.zoneID, "zoneID")), -1)
	if err := rtrCheckPath("/dns/zones/{zoneId}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("UpdateDNSZone: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateDnsZoneRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *DNSAPIService) rtrUpdateDnsZoneRequest(r UpdateDNSZoneRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateDnsZoneTarget(r)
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

func (a *DNSAPIService) rtrUpdateDnsZoneExecute(r UpdateDNSZoneRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateDnsZoneRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}
