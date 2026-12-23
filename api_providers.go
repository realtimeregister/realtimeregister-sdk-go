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

// ProvidersAPIService holds the operations of ProvidersAPI: each method returns a request,
// which Execute sends.
type ProvidersAPIService service

// GetProviderRequest is a GetProvider call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetProviderRequest struct {
	ctx       context.Context
	api       *ProvidersAPIService
	name      string
	rtrFields []RegistryFieldValue
}

// Execute sends GetProvider and answers the decoded Registry. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetProviderRequest) Execute() (*Registry, *http.Response, error) {
	return r.api.rtrGetProviderExecute(r)
}

// GetProvider returns the request "Get provider"; send it with Execute.
//
// Used to get a provider.
//
// API reference: https://realtimeregister.com/docs/api/providers/getProvider/
func (a *ProvidersAPIService) GetProvider(ctx context.Context, name string) GetProviderRequest {
	return GetProviderRequest{
		api:  a,
		ctx:  ctx,
		name: name,
	}
}

// rtrGetProviderTarget is where GetProvider goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrGetProviderTarget(r GetProviderRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/providers/REGISTRY/{name}"
	localVarPath = strings.Replace(localVarPath, "{"+"name"+"}", rtrPathSegment(parameterValueToString(r.name, "name")), -1)
	if err := rtrCheckPath("/providers/REGISTRY/{name}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetProviderRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Registry, SparseExecute
// SparseRegistry.
func (a *ProvidersAPIService) rtrGetProviderRequest(r GetProviderRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetProviderTarget(r)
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

func (a *ProvidersAPIService) rtrGetProviderExecute(r GetProviderRequest) (*Registry, *http.Response, error) {
	var localVarReturnValue *Registry
	localVarBody, localVarHTTPResponse, err := a.rtrGetProviderRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseRegistry: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetProviderRequest) SparseExecute(field RegistryFieldValue, fields ...RegistryFieldValue) (*SparseRegistry, *http.Response, error) {
	r.rtrFields = append([]RegistryFieldValue{field}, fields...)
	return r.api.rtrGetProviderSparseExecute(r)
}

func (a *ProvidersAPIService) rtrGetProviderSparseExecute(r GetProviderRequest) (*SparseRegistry, *http.Response, error) {
	var localVarReturnValue *SparseRegistry
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetProvider: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetProviderRequest(r)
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

// ExecuteCached answers GetProvider from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r GetProviderRequest) ExecuteCached() (*Registry, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "GetProvider", r.name)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached Registry
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return &cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 86400)
}

// GetProviderDowntimeWindowRequest is a GetProviderDowntimeWindow call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetProviderDowntimeWindowRequest struct {
	ctx       context.Context
	api       *ProvidersAPIService
	iD        int64
	rtrFields []ProviderDowntimeFieldValue
}

// Execute sends GetProviderDowntimeWindow and answers the decoded ProviderDowntime. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetProviderDowntimeWindowRequest) Execute() (*ProviderDowntime, *http.Response, error) {
	return r.api.rtrGetProviderDowntimeWindowExecute(r)
}

// GetProviderDowntimeWindow returns the request "Get provider downtime"; send it with Execute.
//
// Used to get a provider downtime window.
//
// API reference: https://realtimeregister.com/docs/api/providers/getProviderDowntimeWindow/
func (a *ProvidersAPIService) GetProviderDowntimeWindow(ctx context.Context, iD int64) GetProviderDowntimeWindowRequest {
	return GetProviderDowntimeWindowRequest{
		api: a,
		ctx: ctx,
		iD:  iD,
	}
}

// rtrGetProviderDowntimeWindowTarget is where GetProviderDowntimeWindow goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrGetProviderDowntimeWindowTarget(r GetProviderDowntimeWindowRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/providers/downtime/{id}"
	localVarPath = strings.Replace(localVarPath, "{"+"id"+"}", rtrPathSegment(parameterValueToString(r.iD, "iD")), -1)
	if err := rtrCheckPath("/providers/downtime/{id}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetProviderDowntimeWindowRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ProviderDowntime, SparseExecute
// SparseProviderDowntime.
func (a *ProvidersAPIService) rtrGetProviderDowntimeWindowRequest(r GetProviderDowntimeWindowRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetProviderDowntimeWindowTarget(r)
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

func (a *ProvidersAPIService) rtrGetProviderDowntimeWindowExecute(r GetProviderDowntimeWindowRequest) (*ProviderDowntime, *http.Response, error) {
	var localVarReturnValue *ProviderDowntime
	localVarBody, localVarHTTPResponse, err := a.rtrGetProviderDowntimeWindowRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseProviderDowntime: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetProviderDowntimeWindowRequest) SparseExecute(field ProviderDowntimeFieldValue, fields ...ProviderDowntimeFieldValue) (*SparseProviderDowntime, *http.Response, error) {
	r.rtrFields = append([]ProviderDowntimeFieldValue{field}, fields...)
	return r.api.rtrGetProviderDowntimeWindowSparseExecute(r)
}

func (a *ProvidersAPIService) rtrGetProviderDowntimeWindowSparseExecute(r GetProviderDowntimeWindowRequest) (*SparseProviderDowntime, *http.Response, error) {
	var localVarReturnValue *SparseProviderDowntime
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetProviderDowntimeWindow: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetProviderDowntimeWindowRequest(r)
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

// GetRegistryAccountRequest is a GetRegistryAccount call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetRegistryAccountRequest struct {
	ctx       context.Context
	api       *ProvidersAPIService
	registry  string
	loginName string
	rtrFields []RegistryAccountFieldValue
}

// Execute sends GetRegistryAccount and answers the decoded RegistryAccount. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetRegistryAccountRequest) Execute() (*RegistryAccount, *http.Response, error) {
	return r.api.rtrGetRegistryAccountExecute(r)
}

// GetRegistryAccount returns the request "Get registry account"; send it with Execute.
//
// Used to get a registry account.
//
// API reference: https://realtimeregister.com/docs/api/providers/getRegistryAccount/
func (a *ProvidersAPIService) GetRegistryAccount(ctx context.Context, registry string, loginName string) GetRegistryAccountRequest {
	return GetRegistryAccountRequest{
		api:       a,
		ctx:       ctx,
		registry:  registry,
		loginName: loginName,
	}
}

// rtrGetRegistryAccountTarget is where GetRegistryAccount goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrGetRegistryAccountTarget(r GetRegistryAccountRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/registryAccounts/{registry}/{loginName}"
	localVarPath = strings.Replace(localVarPath, "{"+"registry"+"}", rtrPathSegment(parameterValueToString(r.registry, "registry")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"loginName"+"}", rtrPathSegment(parameterValueToString(r.loginName, "loginName")), -1)
	if err := rtrCheckPath("/registryAccounts/{registry}/{loginName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetRegistryAccountRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes RegistryAccount, SparseExecute
// SparseRegistryAccount.
func (a *ProvidersAPIService) rtrGetRegistryAccountRequest(r GetRegistryAccountRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetRegistryAccountTarget(r)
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

func (a *ProvidersAPIService) rtrGetRegistryAccountExecute(r GetRegistryAccountRequest) (*RegistryAccount, *http.Response, error) {
	var localVarReturnValue *RegistryAccount
	localVarBody, localVarHTTPResponse, err := a.rtrGetRegistryAccountRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseRegistryAccount: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetRegistryAccountRequest) SparseExecute(field RegistryAccountFieldValue, fields ...RegistryAccountFieldValue) (*SparseRegistryAccount, *http.Response, error) {
	r.rtrFields = append([]RegistryAccountFieldValue{field}, fields...)
	return r.api.rtrGetRegistryAccountSparseExecute(r)
}

func (a *ProvidersAPIService) rtrGetRegistryAccountSparseExecute(r GetRegistryAccountRequest) (*SparseRegistryAccount, *http.Response, error) {
	var localVarReturnValue *SparseRegistryAccount
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetRegistryAccount: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetRegistryAccountRequest(r)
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

// ExecuteCached answers GetRegistryAccount from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r GetRegistryAccountRequest) ExecuteCached() (*RegistryAccount, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "GetRegistryAccount", r.registry, r.loginName)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached RegistryAccount
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return &cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 86400)
}

// InfoTLDRequest is a InfoTLD call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type InfoTLDRequest struct {
	ctx context.Context
	api *ProvidersAPIService
	tld string
}

// Execute sends InfoTLD and answers the decoded TLDInfo. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r InfoTLDRequest) Execute() (*TLDInfo, *http.Response, error) {
	return r.api.rtrInfoTldExecute(r)
}

// InfoTLD returns the request "TLD info"; send it with Execute.
//
// Used to get TLD metadata.
//
// API reference: https://realtimeregister.com/docs/api/providers/infoTld/
func (a *ProvidersAPIService) InfoTLD(ctx context.Context, tld string) InfoTLDRequest {
	return InfoTLDRequest{
		api: a,
		ctx: ctx,
		tld: tld,
	}
}

// rtrInfoTldTarget is where InfoTLD goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrInfoTldTarget(r InfoTLDRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/tlds/{tld}/info"
	localVarPath = strings.Replace(localVarPath, "{"+"tld"+"}", rtrPathSegment(parameterValueToString(r.tld, "tld")), -1)
	if err := rtrCheckPath("/tlds/{tld}/info", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrInfoTldRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes TLDInfo.
func (a *ProvidersAPIService) rtrInfoTldRequest(r InfoTLDRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrInfoTldTarget(r)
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

func (a *ProvidersAPIService) rtrInfoTldExecute(r InfoTLDRequest) (*TLDInfo, *http.Response, error) {
	var localVarReturnValue *TLDInfo
	localVarBody, localVarHTTPResponse, err := a.rtrInfoTldRequest(r)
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

// ExecuteCached answers InfoTLD from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r InfoTLDRequest) ExecuteCached() (*TLDInfo, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "InfoTld", r.tld)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached TLDInfo
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return &cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 86400)
}

// ListProviderDowntimeWindowsRequest is a ListProviderDowntimeWindows call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListProviderDowntimeWindowsRequest struct {
	ctx       context.Context
	api       *ProvidersAPIService
	filter    []ProviderDowntimeWindowCondition
	order     []Order[rtrProviderDowntimeWindowCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []ProviderDowntimeFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListProviderDowntimeWindows's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListProviderDowntimeWindowsRequest) Filter(conditions ...ProviderDowntimeWindowCondition) ListProviderDowntimeWindowsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListProviderDowntimeWindows's documentation names.
func (r ListProviderDowntimeWindowsRequest) Order(order ...ProviderDowntimeWindowOrderValue) ListProviderDowntimeWindowsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListProviderDowntimeWindowsRequest) Offset(value int32) ListProviderDowntimeWindowsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListProviderDowntimeWindowsRequest) Limit(value int32) ListProviderDowntimeWindowsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListProviderDowntimeWindowsRequest) Q(value string) ListProviderDowntimeWindowsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListProviderDowntimeWindowsRequest) Total(value bool) ListProviderDowntimeWindowsRequest {
	r.total = &value
	return r
}

// Execute sends ListProviderDowntimeWindows and answers the decoded ProviderDowntimesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListProviderDowntimeWindowsRequest) Execute() (*ProviderDowntimesList, *http.Response, error) {
	return r.api.rtrListProviderDowntimeWindowsExecute(r)
}

// ListProviderDowntimeWindows returns the request "List provider downtime windows": set what it takes, then send it with Execute.
//
// Used to list and search provider downtime windows.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name      | Type      | Sortable |
//	| --------- | --------- | -------- |
//	| id        | Integer   | ✓        |
//	| startDate | Timestamp | ✓        |
//	| endDate   | Timestamp | ✓        |
//	| name      | String    | ✓        |
//
// Filter takes the conditions built by the field handles of ProviderDowntimeWindowFilter, this listing's typed
// filter, and Order the values of ProviderDowntimeWindowOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/providers/listProviderDowntimeWindows/
func (a *ProvidersAPIService) ListProviderDowntimeWindows(ctx context.Context) ListProviderDowntimeWindowsRequest {
	return ListProviderDowntimeWindowsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListProviderDowntimeWindowsTarget is where ListProviderDowntimeWindows goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrListProviderDowntimeWindowsTarget(r ListProviderDowntimeWindowsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/providers/downtime"
	if err := rtrCheckPath("/providers/downtime", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListProviderDowntimeWindowsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ProviderDowntimesList, SparseExecute
// SparseProviderDowntimesList.
func (a *ProvidersAPIService) rtrListProviderDowntimeWindowsRequest(r ListProviderDowntimeWindowsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListProviderDowntimeWindowsTarget(r)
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

func (a *ProvidersAPIService) rtrListProviderDowntimeWindowsExecute(r ListProviderDowntimeWindowsRequest) (*ProviderDowntimesList, *http.Response, error) {
	var localVarReturnValue *ProviderDowntimesList
	localVarBody, localVarHTTPResponse, err := a.rtrListProviderDowntimeWindowsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseProviderDowntimesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListProviderDowntimeWindowsRequest) SparseExecute(field ProviderDowntimeFieldValue, fields ...ProviderDowntimeFieldValue) (*SparseProviderDowntimesList, *http.Response, error) {
	r.rtrFields = append([]ProviderDowntimeFieldValue{field}, fields...)
	return r.api.rtrListProviderDowntimeWindowsSparseExecute(r)
}

func (a *ProvidersAPIService) rtrListProviderDowntimeWindowsSparseExecute(r ListProviderDowntimeWindowsRequest) (*SparseProviderDowntimesList, *http.Response, error) {
	var localVarReturnValue *SparseProviderDowntimesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListProviderDowntimeWindows: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListProviderDowntimeWindowsRequest(r)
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

// Count answers how many records ListProviderDowntimeWindows matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListProviderDowntimeWindowsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListProviderDowntimeWindows: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListProviderDowntimeWindows: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListProviderDowntimeWindowsRequest) Pages() iter.Seq2[*ProviderDowntimesList, error] {
	return func(yield func(*ProviderDowntimesList, error) bool) {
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

// Entities iterates every ProviderDowntime of ListProviderDowntimeWindows, page by page as Pages reads
// them, and stops at the first error.
func (r ListProviderDowntimeWindowsRequest) Entities() iter.Seq2[ProviderDowntime, error] {
	return func(yield func(ProviderDowntime, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none ProviderDowntime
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

// Export reads every record ListProviderDowntimeWindows matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListProviderDowntimeWindowsRequest) Export(field ProviderDowntimeFieldValue, fields ...ProviderDowntimeFieldValue) iter.Seq2[SparseProviderDowntime, error] {
	r.rtrFields = append([]ProviderDowntimeFieldValue{field}, fields...)
	return func(yield func(SparseProviderDowntime, error) bool) {
		var none SparseProviderDowntime
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListProviderDowntimeWindows: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListProviderDowntimeWindowsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseProviderDowntime
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListProviderDowntimeWindows matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListProviderDowntimeWindowsRequest) ExportTo(sink io.Writer, fields ...ProviderDowntimeFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListProviderDowntimeWindowsExport(r)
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

// rtrListProviderDowntimeWindowsExport sends the export and hands back the answer, its body unread.
func (a *ProvidersAPIService) rtrListProviderDowntimeWindowsExport(r ListProviderDowntimeWindowsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListProviderDowntimeWindowsTarget(r)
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

// ExecuteCached answers ListProviderDowntimeWindows from the client's cache while the answer is younger
// than 1800 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListProviderDowntimeWindowsRequest) ExecuteCached() (*ProviderDowntimesList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListProviderDowntimeWindows", rtrFilterKey(r.filter), rtrOrderKey(r.order), r.offset, r.limit, r.q, r.total)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached ProviderDowntimesList
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return &cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 1800)
}

// ListProvidersRequest is a ListProviders call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListProvidersRequest struct {
	ctx       context.Context
	api       *ProvidersAPIService
	filter    []ProviderCondition
	order     []Order[rtrProviderCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []RegistryFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListProviders's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListProvidersRequest) Filter(conditions ...ProviderCondition) ListProvidersRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListProviders's documentation names.
func (r ListProvidersRequest) Order(order ...ProviderOrderValue) ListProvidersRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListProvidersRequest) Offset(value int32) ListProvidersRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListProvidersRequest) Limit(value int32) ListProvidersRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListProvidersRequest) Q(value string) ListProvidersRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListProvidersRequest) Total(value bool) ListProvidersRequest {
	r.total = &value
	return r
}

// Execute sends ListProviders and answers the decoded ProvidersList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListProvidersRequest) Execute() (*ProvidersList, *http.Response, error) {
	return r.api.rtrListProvidersExecute(r)
}

// ListProviders returns the request "List providers": set what it takes, then send it with Execute.
//
// Used to list and search providers.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name         | Type                | Sortable |
//	| ------------ | ------------------- | -------- |
//	| name         | String              | ✓        |
//	| providerType | Enum                | ✓        |
//	| tlds         | List <String> |          |
//
// Filter takes the conditions built by the field handles of ProviderFilter, this listing's typed
// filter, and Order the values of ProviderOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/providers/listProviders/
func (a *ProvidersAPIService) ListProviders(ctx context.Context) ListProvidersRequest {
	return ListProvidersRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListProvidersTarget is where ListProviders goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrListProvidersTarget(r ListProvidersRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/providers"
	if err := rtrCheckPath("/providers", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListProvidersRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ProvidersList, SparseExecute
// SparseProvidersList.
func (a *ProvidersAPIService) rtrListProvidersRequest(r ListProvidersRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListProvidersTarget(r)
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

func (a *ProvidersAPIService) rtrListProvidersExecute(r ListProvidersRequest) (*ProvidersList, *http.Response, error) {
	var localVarReturnValue *ProvidersList
	localVarBody, localVarHTTPResponse, err := a.rtrListProvidersRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseProvidersList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListProvidersRequest) SparseExecute(field RegistryFieldValue, fields ...RegistryFieldValue) (*SparseProvidersList, *http.Response, error) {
	r.rtrFields = append([]RegistryFieldValue{field}, fields...)
	return r.api.rtrListProvidersSparseExecute(r)
}

func (a *ProvidersAPIService) rtrListProvidersSparseExecute(r ListProvidersRequest) (*SparseProvidersList, *http.Response, error) {
	var localVarReturnValue *SparseProvidersList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListProviders: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListProvidersRequest(r)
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

// Count answers how many records ListProviders matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListProvidersRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListProviders: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListProviders: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListProvidersRequest) Pages() iter.Seq2[*ProvidersList, error] {
	return func(yield func(*ProvidersList, error) bool) {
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

// Entities iterates every Registry of ListProviders, page by page as Pages reads
// them, and stops at the first error.
func (r ListProvidersRequest) Entities() iter.Seq2[Registry, error] {
	return func(yield func(Registry, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Registry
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

// Export reads every record ListProviders matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListProvidersRequest) Export(field RegistryFieldValue, fields ...RegistryFieldValue) iter.Seq2[SparseRegistry, error] {
	r.rtrFields = append([]RegistryFieldValue{field}, fields...)
	return func(yield func(SparseRegistry, error) bool) {
		var none SparseRegistry
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListProviders: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListProvidersExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseRegistry
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListProviders matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListProvidersRequest) ExportTo(sink io.Writer, fields ...RegistryFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListProvidersExport(r)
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

// rtrListProvidersExport sends the export and hands back the answer, its body unread.
func (a *ProvidersAPIService) rtrListProvidersExport(r ListProvidersRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListProvidersTarget(r)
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

// ExecuteCached answers ListProviders from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListProvidersRequest) ExecuteCached() (*ProvidersList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListProviders", rtrFilterKey(r.filter), rtrOrderKey(r.order), r.offset, r.limit, r.q, r.total)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached ProvidersList
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return &cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 86400)
}

// ListRegistryAccountsRequest is a ListRegistryAccounts call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListRegistryAccountsRequest struct {
	ctx       context.Context
	api       *ProvidersAPIService
	filter    []RegistryAccountCondition
	order     []Order[rtrRegistryAccountCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []RegistryAccountFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListRegistryAccounts's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListRegistryAccountsRequest) Filter(conditions ...RegistryAccountCondition) ListRegistryAccountsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListRegistryAccounts's documentation names.
func (r ListRegistryAccountsRequest) Order(order ...RegistryAccountOrderValue) ListRegistryAccountsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListRegistryAccountsRequest) Offset(value int32) ListRegistryAccountsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListRegistryAccountsRequest) Limit(value int32) ListRegistryAccountsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListRegistryAccountsRequest) Q(value string) ListRegistryAccountsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListRegistryAccountsRequest) Total(value bool) ListRegistryAccountsRequest {
	r.total = &value
	return r
}

// Execute sends ListRegistryAccounts and answers the decoded RegistryAccountsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListRegistryAccountsRequest) Execute() (*RegistryAccountsList, *http.Response, error) {
	return r.api.rtrListRegistryAccountsExecute(r)
}

// ListRegistryAccounts returns the request "List registry accounts": set what it takes, then send it with Execute.
//
// Used to list and search registry accounts.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name                             | Type                | Sortable |
//	| -------------------------------- | ------------------- | -------- |
//	| registry                         | String              | ✓        |
//	| name                             | String              | ✓        |
//	| loginName                        | String              | ✓        |
//	| sendWdrpNotifications            | Boolean             | ✓        |
//	| sendErrpNotifications            | Boolean             | ✓        |
//	| showRdapReseller                 | Boolean             | ✓        |
//	| ianaId                           | Integer             | ✓        |
//	| registrarIdentifier              | String              | ✓        |
//	| registrarSignature               | String              | ✓        |
//	| renamedHostDomain                | String              | ✓        |
//	| validationCategory               | String              | ✓        |
//	| registrantChangeApprovalRequired | Boolean             | ✓        |
//	| registrantChangeTransferLock     | Boolean             | ✓        |
//	| allowDesignatedAgent             | Enum                | ✓        |
//	| owner                            | String              | ✓        |
//	| tlds                             | List <String> |          |
//
// Filter takes the conditions built by the field handles of RegistryAccountFilter, this listing's typed
// filter, and Order the values of RegistryAccountOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/providers/listRegistryAccounts/
func (a *ProvidersAPIService) ListRegistryAccounts(ctx context.Context) ListRegistryAccountsRequest {
	return ListRegistryAccountsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListRegistryAccountsTarget is where ListRegistryAccounts goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ProvidersAPIService) rtrListRegistryAccountsTarget(r ListRegistryAccountsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/registryAccounts"
	if err := rtrCheckPath("/registryAccounts", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListRegistryAccountsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes RegistryAccountsList, SparseExecute
// SparseRegistryAccountsList.
func (a *ProvidersAPIService) rtrListRegistryAccountsRequest(r ListRegistryAccountsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListRegistryAccountsTarget(r)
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

func (a *ProvidersAPIService) rtrListRegistryAccountsExecute(r ListRegistryAccountsRequest) (*RegistryAccountsList, *http.Response, error) {
	var localVarReturnValue *RegistryAccountsList
	localVarBody, localVarHTTPResponse, err := a.rtrListRegistryAccountsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseRegistryAccountsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListRegistryAccountsRequest) SparseExecute(field RegistryAccountFieldValue, fields ...RegistryAccountFieldValue) (*SparseRegistryAccountsList, *http.Response, error) {
	r.rtrFields = append([]RegistryAccountFieldValue{field}, fields...)
	return r.api.rtrListRegistryAccountsSparseExecute(r)
}

func (a *ProvidersAPIService) rtrListRegistryAccountsSparseExecute(r ListRegistryAccountsRequest) (*SparseRegistryAccountsList, *http.Response, error) {
	var localVarReturnValue *SparseRegistryAccountsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListRegistryAccounts: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListRegistryAccountsRequest(r)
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

// Count answers how many records ListRegistryAccounts matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListRegistryAccountsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListRegistryAccounts: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListRegistryAccounts: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListRegistryAccountsRequest) Pages() iter.Seq2[*RegistryAccountsList, error] {
	return func(yield func(*RegistryAccountsList, error) bool) {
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

// Entities iterates every RegistryAccount of ListRegistryAccounts, page by page as Pages reads
// them, and stops at the first error.
func (r ListRegistryAccountsRequest) Entities() iter.Seq2[RegistryAccount, error] {
	return func(yield func(RegistryAccount, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none RegistryAccount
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

// Export reads every record ListRegistryAccounts matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListRegistryAccountsRequest) Export(field RegistryAccountFieldValue, fields ...RegistryAccountFieldValue) iter.Seq2[SparseRegistryAccount, error] {
	r.rtrFields = append([]RegistryAccountFieldValue{field}, fields...)
	return func(yield func(SparseRegistryAccount, error) bool) {
		var none SparseRegistryAccount
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListRegistryAccounts: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListRegistryAccountsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseRegistryAccount
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListRegistryAccounts matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListRegistryAccountsRequest) ExportTo(sink io.Writer, fields ...RegistryAccountFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListRegistryAccountsExport(r)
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

// rtrListRegistryAccountsExport sends the export and hands back the answer, its body unread.
func (a *ProvidersAPIService) rtrListRegistryAccountsExport(r ListRegistryAccountsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListRegistryAccountsTarget(r)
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

// ExecuteCached answers ListRegistryAccounts from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListRegistryAccountsRequest) ExecuteCached() (*RegistryAccountsList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListRegistryAccounts", rtrFilterKey(r.filter), rtrOrderKey(r.order), r.offset, r.limit, r.q, r.total)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached RegistryAccountsList
		if err := rtrUnmarshal([]byte(hit), &cached); err == nil {
			return &cached, nil
		}
	}
	result, _, err := r.Execute()
	if err != nil {
		return result, err
	}
	return result, rtrCachePut(r.ctx, provider, key, result, 86400)
}
