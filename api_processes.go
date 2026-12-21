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

// ProcessesAPIService holds the operations of ProcessesAPI: each method returns a request,
// which Execute sends.
type ProcessesAPIService service

// CancelProcessRequest is a CancelProcess call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CancelProcessRequest struct {
	ctx       context.Context
	api       *ProcessesAPIService
	processID int64
}

// Execute sends CancelProcess, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CancelProcessRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCancelProcessExecute(r)
}

// CancelProcess returns the request "Cancel process"; send it with Execute.
//
// Used to cancel a process. A process can be cancelled when the resumeType "CANCEL" is set.
//
// API reference: https://realtimeregister.com/docs/api/processes/cancelProcess/
func (a *ProcessesAPIService) CancelProcess(ctx context.Context, processID int64) CancelProcessRequest {
	return CancelProcessRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
	}
}

// rtrCancelProcessTarget is where CancelProcess goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProcessesAPIService) rtrCancelProcessTarget(r CancelProcessRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrCancelProcessRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ProcessesAPIService) rtrCancelProcessRequest(r CancelProcessRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCancelProcessTarget(r)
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

func (a *ProcessesAPIService) rtrCancelProcessExecute(r CancelProcessRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCancelProcessRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetProcessRequest is a GetProcess call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetProcessRequest struct {
	ctx       context.Context
	api       *ProcessesAPIService
	processID int64
	rtrFields []ProcessFieldValue
}

// Execute sends GetProcess and answers the decoded Process. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetProcessRequest) Execute() (*Process, *http.Response, error) {
	return r.api.rtrGetProcessExecute(r)
}

// GetProcess returns the request "Get process"; send it with Execute.
//
// Used to get a process.
//
// API reference: https://realtimeregister.com/docs/api/processes/getProcess/
func (a *ProcessesAPIService) GetProcess(ctx context.Context, processID int64) GetProcessRequest {
	return GetProcessRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
	}
}

// rtrGetProcessTarget is where GetProcess goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProcessesAPIService) rtrGetProcessTarget(r GetProcessRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetProcessRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Process, SparseExecute
// SparseProcess.
func (a *ProcessesAPIService) rtrGetProcessRequest(r GetProcessRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetProcessTarget(r)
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

func (a *ProcessesAPIService) rtrGetProcessExecute(r GetProcessRequest) (*Process, *http.Response, error) {
	var localVarReturnValue *Process
	localVarBody, localVarHTTPResponse, err := a.rtrGetProcessRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseProcess: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetProcessRequest) SparseExecute(field ProcessFieldValue, fields ...ProcessFieldValue) (*SparseProcess, *http.Response, error) {
	r.rtrFields = append([]ProcessFieldValue{field}, fields...)
	return r.api.rtrGetProcessSparseExecute(r)
}

func (a *ProcessesAPIService) rtrGetProcessSparseExecute(r GetProcessRequest) (*SparseProcess, *http.Response, error) {
	var localVarReturnValue *SparseProcess
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetProcess: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetProcessRequest(r)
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

// InfoProcessRequest is a InfoProcess call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type InfoProcessRequest struct {
	ctx       context.Context
	api       *ProcessesAPIService
	processID int64
}

// Execute sends InfoProcess and answers the decoded map[string]interface{}. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r InfoProcessRequest) Execute() (map[string]interface{}, *http.Response, error) {
	return r.api.rtrInfoProcessExecute(r)
}

// InfoProcess returns the request "Info process"; send it with Execute.
//
// Used to get context specific info on a process.
//
// The response to this request depends on the process type, currently only certificate and ACME request info
// responses are supported.
//
// API reference: https://realtimeregister.com/docs/api/processes/infoProcess/
func (a *ProcessesAPIService) InfoProcess(ctx context.Context, processID int64) InfoProcessRequest {
	return InfoProcessRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
	}
}

// rtrInfoProcessTarget is where InfoProcess goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProcessesAPIService) rtrInfoProcessTarget(r InfoProcessRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}/info"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}/info", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrInfoProcessRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes map[string]interface{}.
func (a *ProcessesAPIService) rtrInfoProcessRequest(r InfoProcessRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrInfoProcessTarget(r)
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

func (a *ProcessesAPIService) rtrInfoProcessExecute(r InfoProcessRequest) (map[string]interface{}, *http.Response, error) {
	var localVarReturnValue map[string]interface{}
	localVarBody, localVarHTTPResponse, err := a.rtrInfoProcessRequest(r)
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

// ListProcessesRequest is a ListProcesses call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListProcessesRequest struct {
	ctx       context.Context
	api       *ProcessesAPIService
	filter    []ProcessCondition
	order     []Order[rtrProcessCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []ProcessFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListProcesses's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListProcessesRequest) Filter(conditions ...ProcessCondition) ListProcessesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListProcesses's documentation names.
func (r ListProcessesRequest) Order(order ...ProcessOrderValue) ListProcessesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListProcessesRequest) Offset(value int32) ListProcessesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListProcessesRequest) Limit(value int32) ListProcessesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListProcessesRequest) Q(value string) ListProcessesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListProcessesRequest) Total(value bool) ListProcessesRequest {
	r.total = &value
	return r
}

// Execute sends ListProcesses and answers the decoded ProcessesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListProcessesRequest) Execute() (*ProcessesList, *http.Response, error) {
	return r.api.rtrListProcessesExecute(r)
}

// ListProcesses returns the request "List processes": set what it takes, then send it with Execute.
//
// Used to list and search processes.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name             | Type      | Sortable |
//	| ---------------- | --------- | -------- |
//	| status           | Enum      | ✓        |
//	| statusDetail     | String    | ✓        |
//	| id               | Integer   | ✓        |
//	| createdDate      | Timestamp | ✓        |
//	| updatedDate      | Timestamp | ✓        |
//	| startedDate      | Timestamp | ✓        |
//	| error            | String    |          |
//	| type             | String    | ✓        |
//	| action           | String    | ✓        |
//	| identifier       | String    | ✓        |
//	| userLogin        | String    | ✓        |
//	| accountLogin     | String    | ✓        |
//	| billableAction   | String    |          |
//	| billableProduct  | String    |          |
//	| billableProvider | String    |          |
//	| billableQuantity | Integer   |          |
//	| refunded         | Boolean   | ✓        |
//	| detailStatus     | Enum      |          |
//
// Filter takes the conditions built by the field handles of ProcessFilter, this listing's typed
// filter, and Order the values of ProcessOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/processes/listProcesses/
func (a *ProcessesAPIService) ListProcesses(ctx context.Context) ListProcessesRequest {
	return ListProcessesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListProcessesTarget is where ListProcesses goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProcessesAPIService) rtrListProcessesTarget(r ListProcessesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes"
	if err := rtrCheckPath("/processes", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListProcessesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ProcessesList, SparseExecute
// SparseProcessesList.
func (a *ProcessesAPIService) rtrListProcessesRequest(r ListProcessesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListProcessesTarget(r)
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

func (a *ProcessesAPIService) rtrListProcessesExecute(r ListProcessesRequest) (*ProcessesList, *http.Response, error) {
	var localVarReturnValue *ProcessesList
	localVarBody, localVarHTTPResponse, err := a.rtrListProcessesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseProcessesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListProcessesRequest) SparseExecute(field ProcessFieldValue, fields ...ProcessFieldValue) (*SparseProcessesList, *http.Response, error) {
	r.rtrFields = append([]ProcessFieldValue{field}, fields...)
	return r.api.rtrListProcessesSparseExecute(r)
}

func (a *ProcessesAPIService) rtrListProcessesSparseExecute(r ListProcessesRequest) (*SparseProcessesList, *http.Response, error) {
	var localVarReturnValue *SparseProcessesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListProcesses: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListProcessesRequest(r)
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

// Count answers how many records ListProcesses matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListProcessesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListProcesses: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListProcesses: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListProcessesRequest) Pages() iter.Seq2[*ProcessesList, error] {
	return func(yield func(*ProcessesList, error) bool) {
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

// Entities iterates every Process of ListProcesses, page by page as Pages reads
// them, and stops at the first error.
func (r ListProcessesRequest) Entities() iter.Seq2[Process, error] {
	return func(yield func(Process, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Process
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

// Export reads every record ListProcesses matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListProcessesRequest) Export(field ProcessFieldValue, fields ...ProcessFieldValue) iter.Seq2[SparseProcess, error] {
	r.rtrFields = append([]ProcessFieldValue{field}, fields...)
	return func(yield func(SparseProcess, error) bool) {
		var none SparseProcess
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListProcesses: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListProcessesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseProcess
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListProcesses matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListProcessesRequest) ExportTo(sink io.Writer, fields ...ProcessFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListProcessesExport(r)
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

// rtrListProcessesExport sends the export and hands back the answer, its body unread.
func (a *ProcessesAPIService) rtrListProcessesExport(r ListProcessesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListProcessesTarget(r)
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

// ResendProcessRequest is a ResendProcess call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ResendProcessRequest struct {
	ctx       context.Context
	api       *ProcessesAPIService
	processID int64
	command   *ResendCertificateRequestCommand
}

// Command sets the command ResendProcess sends, which it may go without.
func (r ResendProcessRequest) Command(command *ResendCertificateRequestCommand) ResendProcessRequest {
	r.command = command
	return r
}

// Execute sends ResendProcess, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded WarningResponse.
// The *http.Response is the raw answer, unchanged.
func (r ResendProcessRequest) Execute() (*ProcessResponse[WarningResponse], *http.Response, error) {
	return r.api.rtrResendProcessExecute(r)
}

// ResendProcess returns the request "Resend process": set what it takes, then send it with Execute.
//
// Used to resend the request the process is pending on, e.g. a FOA mail to a registrant. A process can be resent when the resumeType "RESEND" is set.
//
// API reference: https://realtimeregister.com/docs/api/processes/resendProcess/
func (a *ProcessesAPIService) ResendProcess(ctx context.Context, processID int64) ResendProcessRequest {
	return ResendProcessRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
	}
}

// rtrResendProcessTarget is where ResendProcess goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProcessesAPIService) rtrResendProcessTarget(r ResendProcessRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}/resend"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}/resend", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrResendProcessRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes WarningResponse.
func (a *ProcessesAPIService) rtrResendProcessRequest(r ResendProcessRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrResendProcessTarget(r)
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

func (a *ProcessesAPIService) rtrResendProcessExecute(r ResendProcessRequest) (*ProcessResponse[WarningResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrResendProcessRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[WarningResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult WarningResponse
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
