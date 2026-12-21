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

// HostsAPIService holds the operations of HostsAPI: each method returns a request,
// which Execute sends.
type HostsAPIService service

// CreateHostRequest is a CreateHost call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateHostRequest struct {
	ctx      context.Context
	api      *HostsAPIService
	hostName string
	command  *CreateHostCommand
}

// Execute sends CreateHost, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CreateHostRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCreateHostExecute(r)
}

// CreateHost returns the request "Create a host"; send it with Execute.
//
// Used to create a host.
//
// API reference: https://realtimeregister.com/docs/api/hosts/createHost/
func (a *HostsAPIService) CreateHost(ctx context.Context, hostName string, command *CreateHostCommand) CreateHostRequest {
	return CreateHostRequest{
		api:      a,
		ctx:      ctx,
		hostName: hostName,
		command:  command,
	}
}

// rtrCreateHostTarget is where CreateHost goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *HostsAPIService) rtrCreateHostTarget(r CreateHostRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/hosts/{hostName}"
	localVarPath = strings.Replace(localVarPath, "{"+"hostName"+"}", rtrPathSegment(parameterValueToString(r.hostName, "hostName")), -1)
	if err := rtrCheckPath("/hosts/{hostName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.hostName) < 4 {
		return "", nil, reportError("hostName must be at least 4 characters")
	}
	if strlen(r.hostName) > 255 {
		return "", nil, reportError("hostName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("CreateHost: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateHostRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *HostsAPIService) rtrCreateHostRequest(r CreateHostRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateHostTarget(r)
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

func (a *HostsAPIService) rtrCreateHostExecute(r CreateHostRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCreateHostRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteHostRequest is a DeleteHost call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteHostRequest struct {
	ctx      context.Context
	api      *HostsAPIService
	hostName string
}

// Execute sends DeleteHost, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteHostRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteHostExecute(r)
}

// DeleteHost returns the request "Delete host"; send it with Execute.
//
// Used to delete a host.
//
// API reference: https://realtimeregister.com/docs/api/hosts/deleteHost/
func (a *HostsAPIService) DeleteHost(ctx context.Context, hostName string) DeleteHostRequest {
	return DeleteHostRequest{
		api:      a,
		ctx:      ctx,
		hostName: hostName,
	}
}

// rtrDeleteHostTarget is where DeleteHost goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *HostsAPIService) rtrDeleteHostTarget(r DeleteHostRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/hosts/{hostName}"
	localVarPath = strings.Replace(localVarPath, "{"+"hostName"+"}", rtrPathSegment(parameterValueToString(r.hostName, "hostName")), -1)
	if err := rtrCheckPath("/hosts/{hostName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.hostName) < 4 {
		return "", nil, reportError("hostName must be at least 4 characters")
	}
	if strlen(r.hostName) > 255 {
		return "", nil, reportError("hostName must be at most 255 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteHostRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *HostsAPIService) rtrDeleteHostRequest(r DeleteHostRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteHostTarget(r)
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

func (a *HostsAPIService) rtrDeleteHostExecute(r DeleteHostRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteHostRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetHostRequest is a GetHost call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetHostRequest struct {
	ctx       context.Context
	api       *HostsAPIService
	hostName  string
	rtrFields []HostFieldValue
}

// Execute sends GetHost and answers the decoded Host. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetHostRequest) Execute() (*Host, *http.Response, error) {
	return r.api.rtrGetHostExecute(r)
}

// GetHost returns the request "Get host"; send it with Execute.
//
// Used to get a host.
//
// API reference: https://realtimeregister.com/docs/api/hosts/getHost/
func (a *HostsAPIService) GetHost(ctx context.Context, hostName string) GetHostRequest {
	return GetHostRequest{
		api:      a,
		ctx:      ctx,
		hostName: hostName,
	}
}

// rtrGetHostTarget is where GetHost goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *HostsAPIService) rtrGetHostTarget(r GetHostRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/hosts/{hostName}"
	localVarPath = strings.Replace(localVarPath, "{"+"hostName"+"}", rtrPathSegment(parameterValueToString(r.hostName, "hostName")), -1)
	if err := rtrCheckPath("/hosts/{hostName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.hostName) < 4 {
		return "", nil, reportError("hostName must be at least 4 characters")
	}
	if strlen(r.hostName) > 255 {
		return "", nil, reportError("hostName must be at most 255 characters")
	}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetHostRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Host, SparseExecute
// SparseHost.
func (a *HostsAPIService) rtrGetHostRequest(r GetHostRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetHostTarget(r)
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

func (a *HostsAPIService) rtrGetHostExecute(r GetHostRequest) (*Host, *http.Response, error) {
	var localVarReturnValue *Host
	localVarBody, localVarHTTPResponse, err := a.rtrGetHostRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseHost: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetHostRequest) SparseExecute(field HostFieldValue, fields ...HostFieldValue) (*SparseHost, *http.Response, error) {
	r.rtrFields = append([]HostFieldValue{field}, fields...)
	return r.api.rtrGetHostSparseExecute(r)
}

func (a *HostsAPIService) rtrGetHostSparseExecute(r GetHostRequest) (*SparseHost, *http.Response, error) {
	var localVarReturnValue *SparseHost
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetHost: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetHostRequest(r)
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

// ListHostsRequest is a ListHosts call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListHostsRequest struct {
	ctx       context.Context
	api       *HostsAPIService
	filter    []HostCondition
	order     []Order[rtrHostCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []HostFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListHosts's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListHostsRequest) Filter(conditions ...HostCondition) ListHostsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListHosts's documentation names.
func (r ListHostsRequest) Order(order ...HostOrderValue) ListHostsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListHostsRequest) Offset(value int32) ListHostsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListHostsRequest) Limit(value int32) ListHostsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListHostsRequest) Q(value string) ListHostsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListHostsRequest) Total(value bool) ListHostsRequest {
	r.total = &value
	return r
}

// Execute sends ListHosts and answers the decoded HostsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListHostsRequest) Execute() (*HostsList, *http.Response, error) {
	return r.api.rtrListHostsExecute(r)
}

// ListHosts returns the request "List hosts": set what it takes, then send it with Execute.
//
// Used to list and search hosts.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name        | Type      | Sortable |
//	| ----------- | --------- | -------- |
//	| hostName    | String    | ✓        |
//	| domain      | String    | ✓        |
//	| createdDate | Timestamp | ✓        |
//	| updatedDate | Timestamp | ✓        |
//
// Filter takes the conditions built by the field handles of HostFilter, this listing's typed
// filter, and Order the values of HostOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/hosts/listHosts/
func (a *HostsAPIService) ListHosts(ctx context.Context) ListHostsRequest {
	return ListHostsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListHostsTarget is where ListHosts goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *HostsAPIService) rtrListHostsTarget(r ListHostsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/hosts"
	if err := rtrCheckPath("/hosts", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListHostsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes HostsList, SparseExecute
// SparseHostsList.
func (a *HostsAPIService) rtrListHostsRequest(r ListHostsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListHostsTarget(r)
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

func (a *HostsAPIService) rtrListHostsExecute(r ListHostsRequest) (*HostsList, *http.Response, error) {
	var localVarReturnValue *HostsList
	localVarBody, localVarHTTPResponse, err := a.rtrListHostsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseHostsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListHostsRequest) SparseExecute(field HostFieldValue, fields ...HostFieldValue) (*SparseHostsList, *http.Response, error) {
	r.rtrFields = append([]HostFieldValue{field}, fields...)
	return r.api.rtrListHostsSparseExecute(r)
}

func (a *HostsAPIService) rtrListHostsSparseExecute(r ListHostsRequest) (*SparseHostsList, *http.Response, error) {
	var localVarReturnValue *SparseHostsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListHosts: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListHostsRequest(r)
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

// Count answers how many records ListHosts matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListHostsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListHosts: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListHosts: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListHostsRequest) Pages() iter.Seq2[*HostsList, error] {
	return func(yield func(*HostsList, error) bool) {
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

// Entities iterates every Host of ListHosts, page by page as Pages reads
// them, and stops at the first error.
func (r ListHostsRequest) Entities() iter.Seq2[Host, error] {
	return func(yield func(Host, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Host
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

// Export reads every record ListHosts matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListHostsRequest) Export(field HostFieldValue, fields ...HostFieldValue) iter.Seq2[SparseHost, error] {
	r.rtrFields = append([]HostFieldValue{field}, fields...)
	return func(yield func(SparseHost, error) bool) {
		var none SparseHost
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListHosts: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListHostsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseHost
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListHosts matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListHostsRequest) ExportTo(sink io.Writer, fields ...HostFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListHostsExport(r)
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

// rtrListHostsExport sends the export and hands back the answer, its body unread.
func (a *HostsAPIService) rtrListHostsExport(r ListHostsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListHostsTarget(r)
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

// UpdateHostRequest is a UpdateHost call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateHostRequest struct {
	ctx      context.Context
	api      *HostsAPIService
	hostName string
	command  *UpdateHostCommand
}

// Execute sends UpdateHost, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateHostRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateHostExecute(r)
}

// UpdateHost returns the request "Update host"; send it with Execute.
//
// Used to update a host.
//
// API reference: https://realtimeregister.com/docs/api/hosts/updateHost/
func (a *HostsAPIService) UpdateHost(ctx context.Context, hostName string, command *UpdateHostCommand) UpdateHostRequest {
	return UpdateHostRequest{
		api:      a,
		ctx:      ctx,
		hostName: hostName,
		command:  command,
	}
}

// rtrUpdateHostTarget is where UpdateHost goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *HostsAPIService) rtrUpdateHostTarget(r UpdateHostRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/hosts/{hostName}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"hostName"+"}", rtrPathSegment(parameterValueToString(r.hostName, "hostName")), -1)
	if err := rtrCheckPath("/hosts/{hostName}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.hostName) < 4 {
		return "", nil, reportError("hostName must be at least 4 characters")
	}
	if strlen(r.hostName) > 255 {
		return "", nil, reportError("hostName must be at most 255 characters")
	}
	if r.command == nil {
		return "", nil, reportError("UpdateHost: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateHostRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *HostsAPIService) rtrUpdateHostRequest(r UpdateHostRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateHostTarget(r)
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

func (a *HostsAPIService) rtrUpdateHostExecute(r UpdateHostRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateHostRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}
