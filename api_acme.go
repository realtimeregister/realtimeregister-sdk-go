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

// ACMEAPIService holds the operations of ACMEAPI: each method returns a request,
// which Execute sends.
type ACMEAPIService service

// CreateACMESubscriptionRequest is a CreateACMESubscription call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateACMESubscriptionRequest struct {
	ctx     context.Context
	api     *ACMEAPIService
	command *CreateACMESubscriptionCommand
}

// Execute sends CreateACMESubscription, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded ACMECredentials.
// The *http.Response is the raw answer, unchanged.
func (r CreateACMESubscriptionRequest) Execute() (*ProcessResponse[ACMECredentials], *http.Response, error) {
	return r.api.rtrCreateAcmeSubscriptionExecute(r)
}

// CreateACMESubscription returns the request "Create ACME Subscription"; send it with Execute.
//
// Used to create an ACME subscription.
//
// API reference: https://realtimeregister.com/docs/api/acme/createAcmeSubscription/
func (a *ACMEAPIService) CreateACMESubscription(ctx context.Context, command *CreateACMESubscriptionCommand) CreateACMESubscriptionRequest {
	return CreateACMESubscriptionRequest{
		api:     a,
		ctx:     ctx,
		command: command,
	}
}

// rtrCreateAcmeSubscriptionTarget is where CreateACMESubscription goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrCreateAcmeSubscriptionTarget(r CreateACMESubscriptionRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme"
	if err := rtrCheckPath("/ssl/acme", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("CreateACMESubscription: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateAcmeSubscriptionRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ACMECredentials.
func (a *ACMEAPIService) rtrCreateAcmeSubscriptionRequest(r CreateACMESubscriptionRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateAcmeSubscriptionTarget(r)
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

func (a *ACMEAPIService) rtrCreateAcmeSubscriptionExecute(r CreateACMESubscriptionRequest) (*ProcessResponse[ACMECredentials], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrCreateAcmeSubscriptionRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[ACMECredentials]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult ACMECredentials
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

// ExecuteAsQuote asks what CreateACMESubscription would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r CreateACMESubscriptionRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrCreateAcmeSubscriptionTarget(r)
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

// DeleteACMESubscriptionRequest is a DeleteACMESubscription call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteACMESubscriptionRequest struct {
	ctx                context.Context
	api                *ACMEAPIService
	acmeSubscriptionID int64
}

// Execute sends DeleteACMESubscription, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteACMESubscriptionRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteAcmeSubscriptionExecute(r)
}

// DeleteACMESubscription returns the request "Delete ACME Subscription"; send it with Execute.
//
// Used to delete an ACME subscription.
//
// API reference: https://realtimeregister.com/docs/api/acme/deleteAcmeSubscription/
func (a *ACMEAPIService) DeleteACMESubscription(ctx context.Context, acmeSubscriptionID int64) DeleteACMESubscriptionRequest {
	return DeleteACMESubscriptionRequest{
		api:                a,
		ctx:                ctx,
		acmeSubscriptionID: acmeSubscriptionID,
	}
}

// rtrDeleteAcmeSubscriptionTarget is where DeleteACMESubscription goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrDeleteAcmeSubscriptionTarget(r DeleteACMESubscriptionRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme/{acmeSubscriptionId}"
	localVarPath = strings.Replace(localVarPath, "{"+"acmeSubscriptionId"+"}", rtrPathSegment(parameterValueToString(r.acmeSubscriptionID, "acmeSubscriptionID")), -1)
	if err := rtrCheckPath("/ssl/acme/{acmeSubscriptionId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteAcmeSubscriptionRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ACMEAPIService) rtrDeleteAcmeSubscriptionRequest(r DeleteACMESubscriptionRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteAcmeSubscriptionTarget(r)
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

func (a *ACMEAPIService) rtrDeleteAcmeSubscriptionExecute(r DeleteACMESubscriptionRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteAcmeSubscriptionRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetACMESubscriptionRequest is a GetACMESubscription call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetACMESubscriptionRequest struct {
	ctx                context.Context
	api                *ACMEAPIService
	acmeSubscriptionID int64
	rtrFields          []ACMESubscriptionFieldValue
}

// Execute sends GetACMESubscription and answers the decoded ACMESubscription. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetACMESubscriptionRequest) Execute() (*ACMESubscription, *http.Response, error) {
	return r.api.rtrGetAcmeSubscriptionExecute(r)
}

// GetACMESubscription returns the request "Get"; send it with Execute.
//
// Used to get information about an ACME subscription.
//
// API reference: https://realtimeregister.com/docs/api/acme/getAcmeSubscription/
func (a *ACMEAPIService) GetACMESubscription(ctx context.Context, acmeSubscriptionID int64) GetACMESubscriptionRequest {
	return GetACMESubscriptionRequest{
		api:                a,
		ctx:                ctx,
		acmeSubscriptionID: acmeSubscriptionID,
	}
}

// rtrGetAcmeSubscriptionTarget is where GetACMESubscription goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrGetAcmeSubscriptionTarget(r GetACMESubscriptionRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme/{acmeSubscriptionId}"
	localVarPath = strings.Replace(localVarPath, "{"+"acmeSubscriptionId"+"}", rtrPathSegment(parameterValueToString(r.acmeSubscriptionID, "acmeSubscriptionID")), -1)
	if err := rtrCheckPath("/ssl/acme/{acmeSubscriptionId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetAcmeSubscriptionRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ACMESubscription, SparseExecute
// SparseACMESubscription.
func (a *ACMEAPIService) rtrGetAcmeSubscriptionRequest(r GetACMESubscriptionRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetAcmeSubscriptionTarget(r)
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

func (a *ACMEAPIService) rtrGetAcmeSubscriptionExecute(r GetACMESubscriptionRequest) (*ACMESubscription, *http.Response, error) {
	var localVarReturnValue *ACMESubscription
	localVarBody, localVarHTTPResponse, err := a.rtrGetAcmeSubscriptionRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseACMESubscription: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetACMESubscriptionRequest) SparseExecute(field ACMESubscriptionFieldValue, fields ...ACMESubscriptionFieldValue) (*SparseACMESubscription, *http.Response, error) {
	r.rtrFields = append([]ACMESubscriptionFieldValue{field}, fields...)
	return r.api.rtrGetAcmeSubscriptionSparseExecute(r)
}

func (a *ACMEAPIService) rtrGetAcmeSubscriptionSparseExecute(r GetACMESubscriptionRequest) (*SparseACMESubscription, *http.Response, error) {
	var localVarReturnValue *SparseACMESubscription
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetACMESubscription: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetAcmeSubscriptionRequest(r)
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

// ListACMESubscriptionsRequest is a ListACMESubscriptions call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListACMESubscriptionsRequest struct {
	ctx       context.Context
	api       *ACMEAPIService
	filter    []ACMESubscriptionCondition
	order     []Order[rtrAcmeSubscriptionCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []ACMESubscriptionFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListACMESubscriptions's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListACMESubscriptionsRequest) Filter(conditions ...ACMESubscriptionCondition) ListACMESubscriptionsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListACMESubscriptions's documentation names.
func (r ListACMESubscriptionsRequest) Order(order ...ACMESubscriptionOrderValue) ListACMESubscriptionsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListACMESubscriptionsRequest) Offset(value int32) ListACMESubscriptionsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListACMESubscriptionsRequest) Limit(value int32) ListACMESubscriptionsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListACMESubscriptionsRequest) Q(value string) ListACMESubscriptionsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListACMESubscriptionsRequest) Total(value bool) ListACMESubscriptionsRequest {
	r.total = &value
	return r
}

// Execute sends ListACMESubscriptions and answers the decoded ACMESubscriptionsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListACMESubscriptionsRequest) Execute() (*ACMESubscriptionsList, *http.Response, error) {
	return r.api.rtrListAcmeSubscriptionsExecute(r)
}

// ListACMESubscriptions returns the request "List ACME Subscriptions": set what it takes, then send it with Execute.
//
// Used to list and search ACME subscriptions.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name          | Type                | Sortable |
//	| ------------- | ------------------- | -------- |
//	| id            | Integer             | ✓        |
//	| domainNames   | List <String> |          |
//	| product       | String              | ✓        |
//	| organization  | String              | ✓        |
//	| postalCode    | String              | ✓        |
//	| city          | String              | ✓        |
//	| state         | String              | ✓        |
//	| address       | String              | ✓        |
//	| status        | Enum                | ✓        |
//	| country       | String              | ✓        |
//	| expiryDate    | Timestamp           | ✓        |
//	| createdDate   | Timestamp           | ✓        |
//	| updatedDate   | Timestamp           | ✓        |
//	| period        | Integer             | ✓        |
//	| directoryUrl  | String              | ✓        |
//	| autoRenew     | Boolean             | ✓        |
//	| orgValidUntil | Timestamp           | ✓        |
//
// Filter takes the conditions built by the field handles of ACMESubscriptionFilter, this listing's typed
// filter, and Order the values of ACMESubscriptionOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/acme/listAcmeSubscriptions/
func (a *ACMEAPIService) ListACMESubscriptions(ctx context.Context) ListACMESubscriptionsRequest {
	return ListACMESubscriptionsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListAcmeSubscriptionsTarget is where ListACMESubscriptions goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrListAcmeSubscriptionsTarget(r ListACMESubscriptionsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme"
	if err := rtrCheckPath("/ssl/acme", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListAcmeSubscriptionsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ACMESubscriptionsList, SparseExecute
// SparseACMESubscriptionsList.
func (a *ACMEAPIService) rtrListAcmeSubscriptionsRequest(r ListACMESubscriptionsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListAcmeSubscriptionsTarget(r)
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

func (a *ACMEAPIService) rtrListAcmeSubscriptionsExecute(r ListACMESubscriptionsRequest) (*ACMESubscriptionsList, *http.Response, error) {
	var localVarReturnValue *ACMESubscriptionsList
	localVarBody, localVarHTTPResponse, err := a.rtrListAcmeSubscriptionsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseACMESubscriptionsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListACMESubscriptionsRequest) SparseExecute(field ACMESubscriptionFieldValue, fields ...ACMESubscriptionFieldValue) (*SparseACMESubscriptionsList, *http.Response, error) {
	r.rtrFields = append([]ACMESubscriptionFieldValue{field}, fields...)
	return r.api.rtrListAcmeSubscriptionsSparseExecute(r)
}

func (a *ACMEAPIService) rtrListAcmeSubscriptionsSparseExecute(r ListACMESubscriptionsRequest) (*SparseACMESubscriptionsList, *http.Response, error) {
	var localVarReturnValue *SparseACMESubscriptionsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListACMESubscriptions: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListAcmeSubscriptionsRequest(r)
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

// Count answers how many records ListACMESubscriptions matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListACMESubscriptionsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListACMESubscriptions: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListACMESubscriptions: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListACMESubscriptionsRequest) Pages() iter.Seq2[*ACMESubscriptionsList, error] {
	return func(yield func(*ACMESubscriptionsList, error) bool) {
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

// Entities iterates every ACMESubscription of ListACMESubscriptions, page by page as Pages reads
// them, and stops at the first error.
func (r ListACMESubscriptionsRequest) Entities() iter.Seq2[ACMESubscription, error] {
	return func(yield func(ACMESubscription, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none ACMESubscription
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

// Export reads every record ListACMESubscriptions matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListACMESubscriptionsRequest) Export(field ACMESubscriptionFieldValue, fields ...ACMESubscriptionFieldValue) iter.Seq2[SparseACMESubscription, error] {
	r.rtrFields = append([]ACMESubscriptionFieldValue{field}, fields...)
	return func(yield func(SparseACMESubscription, error) bool) {
		var none SparseACMESubscription
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListACMESubscriptions: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListAcmeSubscriptionsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseACMESubscription
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListACMESubscriptions matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListACMESubscriptionsRequest) ExportTo(sink io.Writer, fields ...ACMESubscriptionFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListAcmeSubscriptionsExport(r)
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

// rtrListAcmeSubscriptionsExport sends the export and hands back the answer, its body unread.
func (a *ACMEAPIService) rtrListAcmeSubscriptionsExport(r ListACMESubscriptionsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListAcmeSubscriptionsTarget(r)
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

// RecreateACMECredentialsRequest is a RecreateACMECredentials call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RecreateACMECredentialsRequest struct {
	ctx                context.Context
	api                *ACMEAPIService
	acmeSubscriptionID int64
}

// Execute sends RecreateACMECredentials and answers the decoded ACMECredentials. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r RecreateACMECredentialsRequest) Execute() (*ACMECredentials, *http.Response, error) {
	return r.api.rtrRecreateAcmeCredentialsExecute(r)
}

// RecreateACMECredentials returns the request "Recreate/Get ACME credentials"; send it with Execute.
//
// Used to retrieve ACME subscription credentials for the subscription in case they are lost. For Sectigo the existing credentials are returned, for other brands new credentials are created and the old are invalidated.
//
// API reference: https://realtimeregister.com/docs/api/acme/recreateAcmeCredentials/
func (a *ACMEAPIService) RecreateACMECredentials(ctx context.Context, acmeSubscriptionID int64) RecreateACMECredentialsRequest {
	return RecreateACMECredentialsRequest{
		api:                a,
		ctx:                ctx,
		acmeSubscriptionID: acmeSubscriptionID,
	}
}

// rtrRecreateAcmeCredentialsTarget is where RecreateACMECredentials goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrRecreateAcmeCredentialsTarget(r RecreateACMECredentialsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme/{acmeSubscriptionId}/credentials"
	localVarPath = strings.Replace(localVarPath, "{"+"acmeSubscriptionId"+"}", rtrPathSegment(parameterValueToString(r.acmeSubscriptionID, "acmeSubscriptionID")), -1)
	if err := rtrCheckPath("/ssl/acme/{acmeSubscriptionId}/credentials", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrRecreateAcmeCredentialsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ACMECredentials.
func (a *ACMEAPIService) rtrRecreateAcmeCredentialsRequest(r RecreateACMECredentialsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRecreateAcmeCredentialsTarget(r)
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

func (a *ACMEAPIService) rtrRecreateAcmeCredentialsExecute(r RecreateACMECredentialsRequest) (*ACMECredentials, *http.Response, error) {
	var localVarReturnValue *ACMECredentials
	localVarBody, localVarHTTPResponse, err := a.rtrRecreateAcmeCredentialsRequest(r)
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

// RenewACMESubscriptionRequest is a RenewACMESubscription call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RenewACMESubscriptionRequest struct {
	ctx                context.Context
	api                *ACMEAPIService
	acmeSubscriptionID int64
	command            *RenewACMESubscriptionCommand
}

// Execute sends RenewACMESubscription, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r RenewACMESubscriptionRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrRenewAcmeSubscriptionExecute(r)
}

// RenewACMESubscription returns the request "Renew ACME Subscription"; send it with Execute.
//
// Used to renew an ACME subscription.
//
// API reference: https://realtimeregister.com/docs/api/acme/renewAcmeSubscription/
func (a *ACMEAPIService) RenewACMESubscription(ctx context.Context, acmeSubscriptionID int64, command *RenewACMESubscriptionCommand) RenewACMESubscriptionRequest {
	return RenewACMESubscriptionRequest{
		api:                a,
		ctx:                ctx,
		acmeSubscriptionID: acmeSubscriptionID,
		command:            command,
	}
}

// rtrRenewAcmeSubscriptionTarget is where RenewACMESubscription goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrRenewAcmeSubscriptionTarget(r RenewACMESubscriptionRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme/{acmeSubscriptionId}/renew"
	localVarPath = strings.Replace(localVarPath, "{"+"acmeSubscriptionId"+"}", rtrPathSegment(parameterValueToString(r.acmeSubscriptionID, "acmeSubscriptionID")), -1)
	if err := rtrCheckPath("/ssl/acme/{acmeSubscriptionId}/renew", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("RenewACMESubscription: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrRenewAcmeSubscriptionRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ACMEAPIService) rtrRenewAcmeSubscriptionRequest(r RenewACMESubscriptionRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRenewAcmeSubscriptionTarget(r)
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

func (a *ACMEAPIService) rtrRenewAcmeSubscriptionExecute(r RenewACMESubscriptionRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrRenewAcmeSubscriptionRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what RenewACMESubscription would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r RenewACMESubscriptionRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrRenewAcmeSubscriptionTarget(r)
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

// UpdateACMESubscriptionRequest is a UpdateACMESubscription call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateACMESubscriptionRequest struct {
	ctx                context.Context
	api                *ACMEAPIService
	acmeSubscriptionID int64
	command            *UpdateACMESubscriptionCommand
}

// Execute sends UpdateACMESubscription, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateACMESubscriptionRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateAcmeSubscriptionExecute(r)
}

// UpdateACMESubscription returns the request "Update ACME Subscription"; send it with Execute.
//
// Used to update an ACME subscription.
//
// API reference: https://realtimeregister.com/docs/api/acme/updateAcmeSubscription/
func (a *ACMEAPIService) UpdateACMESubscription(ctx context.Context, acmeSubscriptionID int64, command *UpdateACMESubscriptionCommand) UpdateACMESubscriptionRequest {
	return UpdateACMESubscriptionRequest{
		api:                a,
		ctx:                ctx,
		acmeSubscriptionID: acmeSubscriptionID,
		command:            command,
	}
}

// rtrUpdateAcmeSubscriptionTarget is where UpdateACMESubscription goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ACMEAPIService) rtrUpdateAcmeSubscriptionTarget(r UpdateACMESubscriptionRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/acme/{acmeSubscriptionId}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"acmeSubscriptionId"+"}", rtrPathSegment(parameterValueToString(r.acmeSubscriptionID, "acmeSubscriptionID")), -1)
	if err := rtrCheckPath("/ssl/acme/{acmeSubscriptionId}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("UpdateACMESubscription: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateAcmeSubscriptionRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ACMEAPIService) rtrUpdateAcmeSubscriptionRequest(r UpdateACMESubscriptionRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateAcmeSubscriptionTarget(r)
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

func (a *ACMEAPIService) rtrUpdateAcmeSubscriptionExecute(r UpdateACMESubscriptionRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateAcmeSubscriptionRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ExecuteAsQuote asks what UpdateACMESubscription would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r UpdateACMESubscriptionRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrUpdateAcmeSubscriptionTarget(r)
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
