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

// BrandsAPIService holds the operations of BrandsAPI: each method returns a request,
// which Execute sends.
type BrandsAPIService service

// CreateBrandRequest is a CreateBrand call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateBrandRequest struct {
	ctx     context.Context
	api     *BrandsAPIService
	handle  string
	command *CreateBrandCommand
}

// Execute sends CreateBrand, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CreateBrandRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCreateBrandExecute(r)
}

// CreateBrand returns the request "Create Brand"; send it with Execute.
//
// Used to create a new brand.
//
// API reference: https://realtimeregister.com/docs/api/brands/createBrand/
func (a *BrandsAPIService) CreateBrand(ctx context.Context, handle string, command *CreateBrandCommand) CreateBrandRequest {
	return CreateBrandRequest{
		api:     a,
		ctx:     ctx,
		handle:  handle,
		command: command,
	}
}

// rtrCreateBrandTarget is where CreateBrand goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrCreateBrandTarget(r CreateBrandRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{handle}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{handle}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.handle) < 3 {
		return "", nil, reportError("handle must be at least 3 characters")
	}
	if strlen(r.handle) > 40 {
		return "", nil, reportError("handle must be at most 40 characters")
	}
	if r.command == nil {
		return "", nil, reportError("CreateBrand: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateBrandRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *BrandsAPIService) rtrCreateBrandRequest(r CreateBrandRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateBrandTarget(r)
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

func (a *BrandsAPIService) rtrCreateBrandExecute(r CreateBrandRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCreateBrandRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteBrandRequest is a DeleteBrand call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteBrandRequest struct {
	ctx    context.Context
	api    *BrandsAPIService
	handle string
}

// Execute sends DeleteBrand, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteBrandRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteBrandExecute(r)
}

// DeleteBrand returns the request "Delete Brand"; send it with Execute.
//
// Used to delete a brand.
//
// API reference: https://realtimeregister.com/docs/api/brands/deleteBrand/
func (a *BrandsAPIService) DeleteBrand(ctx context.Context, handle string) DeleteBrandRequest {
	return DeleteBrandRequest{
		api:    a,
		ctx:    ctx,
		handle: handle,
	}
}

// rtrDeleteBrandTarget is where DeleteBrand goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrDeleteBrandTarget(r DeleteBrandRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{handle}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{handle}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.handle) < 3 {
		return "", nil, reportError("handle must be at least 3 characters")
	}
	if strlen(r.handle) > 40 {
		return "", nil, reportError("handle must be at most 40 characters")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrDeleteBrandRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *BrandsAPIService) rtrDeleteBrandRequest(r DeleteBrandRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteBrandTarget(r)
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

func (a *BrandsAPIService) rtrDeleteBrandExecute(r DeleteBrandRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteBrandRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetBrandRequest is a GetBrand call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetBrandRequest struct {
	ctx       context.Context
	api       *BrandsAPIService
	handle    string
	rtrFields []BrandFieldValue
}

// Execute sends GetBrand and answers the decoded Brand. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetBrandRequest) Execute() (*Brand, *http.Response, error) {
	return r.api.rtrGetBrandExecute(r)
}

// GetBrand returns the request "Get Brand"; send it with Execute.
//
// Used to get a brand.
//
// API reference: https://realtimeregister.com/docs/api/brands/getBrand/
func (a *BrandsAPIService) GetBrand(ctx context.Context, handle string) GetBrandRequest {
	return GetBrandRequest{
		api:    a,
		ctx:    ctx,
		handle: handle,
	}
}

// rtrGetBrandTarget is where GetBrand goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrGetBrandTarget(r GetBrandRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{handle}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{handle}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.handle) < 3 {
		return "", nil, reportError("handle must be at least 3 characters")
	}
	if strlen(r.handle) > 40 {
		return "", nil, reportError("handle must be at most 40 characters")
	}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetBrandRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Brand, SparseExecute
// SparseBrand.
func (a *BrandsAPIService) rtrGetBrandRequest(r GetBrandRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetBrandTarget(r)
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

func (a *BrandsAPIService) rtrGetBrandExecute(r GetBrandRequest) (*Brand, *http.Response, error) {
	var localVarReturnValue *Brand
	localVarBody, localVarHTTPResponse, err := a.rtrGetBrandRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseBrand: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetBrandRequest) SparseExecute(field BrandFieldValue, fields ...BrandFieldValue) (*SparseBrand, *http.Response, error) {
	r.rtrFields = append([]BrandFieldValue{field}, fields...)
	return r.api.rtrGetBrandSparseExecute(r)
}

func (a *BrandsAPIService) rtrGetBrandSparseExecute(r GetBrandRequest) (*SparseBrand, *http.Response, error) {
	var localVarReturnValue *SparseBrand
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetBrand: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetBrandRequest(r)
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

// GetBrandTemplateRequest is a GetBrandTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetBrandTemplateRequest struct {
	ctx       context.Context
	api       *BrandsAPIService
	brand     string
	name      BrandTemplateName
	rtrFields []BrandTemplateFieldValue
}

// Execute sends GetBrandTemplate and answers the decoded BrandTemplate. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetBrandTemplateRequest) Execute() (*BrandTemplate, *http.Response, error) {
	return r.api.rtrGetBrandTemplateExecute(r)
}

// GetBrandTemplate returns the request "Get Brand template"; send it with Execute.
//
// Used to retrieve a brand's template.
//
// API reference: https://realtimeregister.com/docs/api/brands/getBrandTemplate/
func (a *BrandsAPIService) GetBrandTemplate(ctx context.Context, brand string, name BrandTemplateName) GetBrandTemplateRequest {
	return GetBrandTemplateRequest{
		api:   a,
		ctx:   ctx,
		brand: brand,
		name:  name,
	}
}

// rtrGetBrandTemplateTarget is where GetBrandTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrGetBrandTemplateTarget(r GetBrandTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{brand}/templates/{name}"
	localVarPath = strings.Replace(localVarPath, "{"+"brand"+"}", rtrPathSegment(parameterValueToString(r.brand, "brand")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{brand}/templates/{name}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.brand) < 3 {
		return "", nil, reportError("brand must be at least 3 characters")
	}
	if strlen(r.brand) > 40 {
		return "", nil, reportError("brand must be at most 40 characters")
	}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetBrandTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes BrandTemplate, SparseExecute
// SparseBrandTemplate.
func (a *BrandsAPIService) rtrGetBrandTemplateRequest(r GetBrandTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetBrandTemplateTarget(r)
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

func (a *BrandsAPIService) rtrGetBrandTemplateExecute(r GetBrandTemplateRequest) (*BrandTemplate, *http.Response, error) {
	var localVarReturnValue *BrandTemplate
	localVarBody, localVarHTTPResponse, err := a.rtrGetBrandTemplateRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseBrandTemplate: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetBrandTemplateRequest) SparseExecute(field BrandTemplateFieldValue, fields ...BrandTemplateFieldValue) (*SparseBrandTemplate, *http.Response, error) {
	r.rtrFields = append([]BrandTemplateFieldValue{field}, fields...)
	return r.api.rtrGetBrandTemplateSparseExecute(r)
}

func (a *BrandsAPIService) rtrGetBrandTemplateSparseExecute(r GetBrandTemplateRequest) (*SparseBrandTemplate, *http.Response, error) {
	var localVarReturnValue *SparseBrandTemplate
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetBrandTemplate: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetBrandTemplateRequest(r)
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

// ListBrandTemplatesRequest is a ListBrandTemplates call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListBrandTemplatesRequest struct {
	ctx       context.Context
	api       *BrandsAPIService
	brand     string
	filter    []BrandTemplateCondition
	order     []Order[rtrBrandTemplateCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []BrandTemplateFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListBrandTemplates's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListBrandTemplatesRequest) Filter(conditions ...BrandTemplateCondition) ListBrandTemplatesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListBrandTemplates's documentation names.
func (r ListBrandTemplatesRequest) Order(order ...BrandTemplateOrderValue) ListBrandTemplatesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListBrandTemplatesRequest) Offset(value int32) ListBrandTemplatesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListBrandTemplatesRequest) Limit(value int32) ListBrandTemplatesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListBrandTemplatesRequest) Q(value string) ListBrandTemplatesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListBrandTemplatesRequest) Total(value bool) ListBrandTemplatesRequest {
	r.total = &value
	return r
}

// Execute sends ListBrandTemplates and answers the decoded BrandTemplatesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListBrandTemplatesRequest) Execute() (*BrandTemplatesList, *http.Response, error) {
	return r.api.rtrListBrandTemplatesExecute(r)
}

// ListBrandTemplates returns the request "List brand templates": set what it takes, then send it with Execute.
//
// Used to list and search a brand's templates.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name    | Type   | Sortable |
//	| ------- | ------ | -------- |
//	| name    | Enum   | ✓        |
//	| subject | String | ✓        |
//	| text    | String | ✓        |
//	| html    | String | ✓        |
//
// Filter takes the conditions built by the field handles of BrandTemplateFilter, this listing's typed
// filter, and Order the values of BrandTemplateOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/brands/listBrandTemplates/
func (a *BrandsAPIService) ListBrandTemplates(ctx context.Context, brand string) ListBrandTemplatesRequest {
	return ListBrandTemplatesRequest{
		api:   a,
		ctx:   ctx,
		brand: brand,
	}
}

// rtrListBrandTemplatesTarget is where ListBrandTemplates goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrListBrandTemplatesTarget(r ListBrandTemplatesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{brand}/templates"
	localVarPath = strings.Replace(localVarPath, "{"+"brand"+"}", rtrPathSegment(parameterValueToString(r.brand, "brand")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{brand}/templates", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.brand) < 3 {
		return "", nil, reportError("brand must be at least 3 characters")
	}
	if strlen(r.brand) > 40 {
		return "", nil, reportError("brand must be at most 40 characters")
	}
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

// rtrListBrandTemplatesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes BrandTemplatesList, SparseExecute
// SparseBrandTemplatesList.
func (a *BrandsAPIService) rtrListBrandTemplatesRequest(r ListBrandTemplatesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListBrandTemplatesTarget(r)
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

func (a *BrandsAPIService) rtrListBrandTemplatesExecute(r ListBrandTemplatesRequest) (*BrandTemplatesList, *http.Response, error) {
	var localVarReturnValue *BrandTemplatesList
	localVarBody, localVarHTTPResponse, err := a.rtrListBrandTemplatesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseBrandTemplatesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListBrandTemplatesRequest) SparseExecute(field BrandTemplateFieldValue, fields ...BrandTemplateFieldValue) (*SparseBrandTemplatesList, *http.Response, error) {
	r.rtrFields = append([]BrandTemplateFieldValue{field}, fields...)
	return r.api.rtrListBrandTemplatesSparseExecute(r)
}

func (a *BrandsAPIService) rtrListBrandTemplatesSparseExecute(r ListBrandTemplatesRequest) (*SparseBrandTemplatesList, *http.Response, error) {
	var localVarReturnValue *SparseBrandTemplatesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListBrandTemplates: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListBrandTemplatesRequest(r)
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

// Count answers how many records ListBrandTemplates matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListBrandTemplatesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListBrandTemplates: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListBrandTemplates: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListBrandTemplatesRequest) Pages() iter.Seq2[*BrandTemplatesList, error] {
	return func(yield func(*BrandTemplatesList, error) bool) {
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

// Entities iterates every BrandTemplate of ListBrandTemplates, page by page as Pages reads
// them, and stops at the first error.
func (r ListBrandTemplatesRequest) Entities() iter.Seq2[BrandTemplate, error] {
	return func(yield func(BrandTemplate, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none BrandTemplate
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

// Export reads every record ListBrandTemplates matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListBrandTemplatesRequest) Export(field BrandTemplateFieldValue, fields ...BrandTemplateFieldValue) iter.Seq2[SparseBrandTemplate, error] {
	r.rtrFields = append([]BrandTemplateFieldValue{field}, fields...)
	return func(yield func(SparseBrandTemplate, error) bool) {
		var none SparseBrandTemplate
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListBrandTemplates: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListBrandTemplatesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseBrandTemplate
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListBrandTemplates matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListBrandTemplatesRequest) ExportTo(sink io.Writer, fields ...BrandTemplateFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListBrandTemplatesExport(r)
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

// rtrListBrandTemplatesExport sends the export and hands back the answer, its body unread.
func (a *BrandsAPIService) rtrListBrandTemplatesExport(r ListBrandTemplatesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListBrandTemplatesTarget(r)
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

// ListBrandsRequest is a ListBrands call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListBrandsRequest struct {
	ctx       context.Context
	api       *BrandsAPIService
	filter    []BrandCondition
	order     []Order[rtrBrandCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []BrandFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListBrands's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListBrandsRequest) Filter(conditions ...BrandCondition) ListBrandsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListBrands's documentation names.
func (r ListBrandsRequest) Order(order ...BrandOrderValue) ListBrandsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListBrandsRequest) Offset(value int32) ListBrandsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListBrandsRequest) Limit(value int32) ListBrandsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListBrandsRequest) Q(value string) ListBrandsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListBrandsRequest) Total(value bool) ListBrandsRequest {
	r.total = &value
	return r
}

// Execute sends ListBrands and answers the decoded BrandsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListBrandsRequest) Execute() (*BrandsList, *http.Response, error) {
	return r.api.rtrListBrandsExecute(r)
}

// ListBrands returns the request "List Brands": set what it takes, then send it with Execute.
//
// Used to list and search brands.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name              | Type                | Sortable |
//	| ----------------- | ------------------- | -------- |
//	| handle            | String              | ✓        |
//	| locale            | Enum                | ✓        |
//	| hideOptionalTerms | Boolean             | ✓        |
//	| organization      | String              | ✓        |
//	| addressLine       | List <String> |          |
//	| postalCode        | String              | ✓        |
//	| city              | String              | ✓        |
//	| state             | String              | ✓        |
//	| country           | String              | ✓        |
//	| contactUrl        | String              | ✓        |
//	| url               | String              | ✓        |
//	| email             | String              | ✓        |
//	| contactEmail      | String              | ✓        |
//	| replyToEmail      | String              | ✓        |
//	| voice             | String              | ✓        |
//	| fax               | String              | ✓        |
//	| privacyContact    | String              | ✓        |
//	| abuseContact      | String              | ✓        |
//	| createdDate       | Timestamp           | ✓        |
//	| updatedDate       | Timestamp           | ✓        |
//	| spfInvalidSince   | Timestamp           | ✓        |
//	| dkimInvalidSince  | Timestamp           | ✓        |
//	| dkimSelector      | String              | ✓        |
//
// Filter takes the conditions built by the field handles of BrandFilter, this listing's typed
// filter, and Order the values of BrandOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/brands/listBrands/
func (a *BrandsAPIService) ListBrands(ctx context.Context) ListBrandsRequest {
	return ListBrandsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListBrandsTarget is where ListBrands goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrListBrandsTarget(r ListBrandsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListBrandsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes BrandsList, SparseExecute
// SparseBrandsList.
func (a *BrandsAPIService) rtrListBrandsRequest(r ListBrandsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListBrandsTarget(r)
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

func (a *BrandsAPIService) rtrListBrandsExecute(r ListBrandsRequest) (*BrandsList, *http.Response, error) {
	var localVarReturnValue *BrandsList
	localVarBody, localVarHTTPResponse, err := a.rtrListBrandsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseBrandsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListBrandsRequest) SparseExecute(field BrandFieldValue, fields ...BrandFieldValue) (*SparseBrandsList, *http.Response, error) {
	r.rtrFields = append([]BrandFieldValue{field}, fields...)
	return r.api.rtrListBrandsSparseExecute(r)
}

func (a *BrandsAPIService) rtrListBrandsSparseExecute(r ListBrandsRequest) (*SparseBrandsList, *http.Response, error) {
	var localVarReturnValue *SparseBrandsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListBrands: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListBrandsRequest(r)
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

// Count answers how many records ListBrands matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListBrandsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListBrands: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListBrands: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListBrandsRequest) Pages() iter.Seq2[*BrandsList, error] {
	return func(yield func(*BrandsList, error) bool) {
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

// Entities iterates every Brand of ListBrands, page by page as Pages reads
// them, and stops at the first error.
func (r ListBrandsRequest) Entities() iter.Seq2[Brand, error] {
	return func(yield func(Brand, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Brand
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

// Export reads every record ListBrands matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListBrandsRequest) Export(field BrandFieldValue, fields ...BrandFieldValue) iter.Seq2[SparseBrand, error] {
	r.rtrFields = append([]BrandFieldValue{field}, fields...)
	return func(yield func(SparseBrand, error) bool) {
		var none SparseBrand
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListBrands: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListBrandsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseBrand
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListBrands matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListBrandsRequest) ExportTo(sink io.Writer, fields ...BrandFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListBrandsExport(r)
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

// rtrListBrandsExport sends the export and hands back the answer, its body unread.
func (a *BrandsAPIService) rtrListBrandsExport(r ListBrandsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListBrandsTarget(r)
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

// ListLocalesRequest is a ListLocales call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListLocalesRequest struct {
	ctx context.Context
	api *BrandsAPIService
}

// Execute sends ListLocales and answers the decoded []Locale. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListLocalesRequest) Execute() ([]Locale, *http.Response, error) {
	return r.api.rtrListLocalesExecute(r)
}

// ListLocales returns the request "List locales"; send it with Execute.
//
// List all possibles locales than can be used in brand templates.
//
// API reference: https://realtimeregister.com/docs/api/brands/listLocales/
func (a *BrandsAPIService) ListLocales(ctx context.Context) ListLocalesRequest {
	return ListLocalesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListLocalesTarget is where ListLocales goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrListLocalesTarget(r ListLocalesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/brands/locales"
	if err := rtrCheckPath("/brands/locales", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrListLocalesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes []Locale.
func (a *BrandsAPIService) rtrListLocalesRequest(r ListLocalesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListLocalesTarget(r)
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

func (a *BrandsAPIService) rtrListLocalesExecute(r ListLocalesRequest) ([]Locale, *http.Response, error) {
	var localVarReturnValue []Locale
	localVarBody, localVarHTTPResponse, err := a.rtrListLocalesRequest(r)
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

// ExecuteCached answers ListLocales from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListLocalesRequest) ExecuteCached() ([]Locale, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListLocales")
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached []Locale
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 86400)
}

// PreviewBrandTemplateRequest is a PreviewBrandTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type PreviewBrandTemplateRequest struct {
	ctx     context.Context
	api     *BrandsAPIService
	brand   string
	name    BrandTemplateName
	context *string
}

// Context sets context: The context to request a preview for
func (r PreviewBrandTemplateRequest) Context(value string) PreviewBrandTemplateRequest {
	r.context = &value
	return r
}

// Execute sends PreviewBrandTemplate and answers the decoded BrandTemplatePreview. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r PreviewBrandTemplateRequest) Execute() (*BrandTemplatePreview, *http.Response, error) {
	return r.api.rtrPreviewBrandTemplateExecute(r)
}

// PreviewBrandTemplate returns the request "Preview Brand template": set what it takes, then send it with Execute.
//
// Used to preview a brand's template, preview is available for all templates except HEADER and FOOTER templates.
//
// API reference: https://realtimeregister.com/docs/api/brands/previewBrandTemplate/
func (a *BrandsAPIService) PreviewBrandTemplate(ctx context.Context, brand string, name BrandTemplateName) PreviewBrandTemplateRequest {
	return PreviewBrandTemplateRequest{
		api:   a,
		ctx:   ctx,
		brand: brand,
		name:  name,
	}
}

// rtrPreviewBrandTemplateTarget is where PreviewBrandTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrPreviewBrandTemplateTarget(r PreviewBrandTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{brand}/templates/{name}/preview"
	localVarPath = strings.Replace(localVarPath, "{"+"brand"+"}", rtrPathSegment(parameterValueToString(r.brand, "brand")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{brand}/templates/{name}/preview", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.brand) < 3 {
		return "", nil, reportError("brand must be at least 3 characters")
	}
	if strlen(r.brand) > 40 {
		return "", nil, reportError("brand must be at most 40 characters")
	}
	rtrAddQuery(localVarQueryParams, "context", r.context)
	return localVarPath, localVarQueryParams, nil
}

// rtrPreviewBrandTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes BrandTemplatePreview.
func (a *BrandsAPIService) rtrPreviewBrandTemplateRequest(r PreviewBrandTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrPreviewBrandTemplateTarget(r)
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

func (a *BrandsAPIService) rtrPreviewBrandTemplateExecute(r PreviewBrandTemplateRequest) (*BrandTemplatePreview, *http.Response, error) {
	var localVarReturnValue *BrandTemplatePreview
	localVarBody, localVarHTTPResponse, err := a.rtrPreviewBrandTemplateRequest(r)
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

// UpdateBrandRequest is a UpdateBrand call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateBrandRequest struct {
	ctx     context.Context
	api     *BrandsAPIService
	handle  string
	command *UpdateBrandCommand
}

// Execute sends UpdateBrand, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateBrandRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateBrandExecute(r)
}

// UpdateBrand returns the request "Update Brand"; send it with Execute.
//
// Used to update an existing brand. Only specified fields are updated, to remove an optional field specify it as an empty string ("")
//
// API reference: https://realtimeregister.com/docs/api/brands/updateBrand/
func (a *BrandsAPIService) UpdateBrand(ctx context.Context, handle string, command *UpdateBrandCommand) UpdateBrandRequest {
	return UpdateBrandRequest{
		api:     a,
		ctx:     ctx,
		handle:  handle,
		command: command,
	}
}

// rtrUpdateBrandTarget is where UpdateBrand goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrUpdateBrandTarget(r UpdateBrandRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{handle}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{handle}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.handle) < 3 {
		return "", nil, reportError("handle must be at least 3 characters")
	}
	if strlen(r.handle) > 40 {
		return "", nil, reportError("handle must be at most 40 characters")
	}
	if r.command == nil {
		return "", nil, reportError("UpdateBrand: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateBrandRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *BrandsAPIService) rtrUpdateBrandRequest(r UpdateBrandRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateBrandTarget(r)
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

func (a *BrandsAPIService) rtrUpdateBrandExecute(r UpdateBrandRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateBrandRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateBrandTemplateRequest is a UpdateBrandTemplate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateBrandTemplateRequest struct {
	ctx     context.Context
	api     *BrandsAPIService
	brand   string
	name    BrandTemplateName
	command *UpdateBrandTemplateCommand
}

// Execute sends UpdateBrandTemplate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateBrandTemplateRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateBrandTemplateExecute(r)
}

// UpdateBrandTemplate returns the request "Update brand template"; send it with Execute.
//
// Used to update a template for in the brand.
//
// API reference: https://realtimeregister.com/docs/api/brands/updateBrandTemplate/
func (a *BrandsAPIService) UpdateBrandTemplate(ctx context.Context, brand string, name BrandTemplateName, command *UpdateBrandTemplateCommand) UpdateBrandTemplateRequest {
	return UpdateBrandTemplateRequest{
		api:     a,
		ctx:     ctx,
		brand:   brand,
		name:    name,
		command: command,
	}
}

// rtrUpdateBrandTemplateTarget is where UpdateBrandTemplate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *BrandsAPIService) rtrUpdateBrandTemplateTarget(r UpdateBrandTemplateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/brands/{brand}/templates/{name}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"brand"+"}", rtrPathSegment(parameterValueToString(r.brand, "brand")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/brands/{brand}/templates/{name}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.brand) < 3 {
		return "", nil, reportError("brand must be at least 3 characters")
	}
	if strlen(r.brand) > 40 {
		return "", nil, reportError("brand must be at most 40 characters")
	}
	if r.command == nil {
		return "", nil, reportError("UpdateBrandTemplate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateBrandTemplateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *BrandsAPIService) rtrUpdateBrandTemplateRequest(r UpdateBrandTemplateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateBrandTemplateTarget(r)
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

func (a *BrandsAPIService) rtrUpdateBrandTemplateExecute(r UpdateBrandTemplateRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateBrandTemplateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}
