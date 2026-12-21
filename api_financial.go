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

// FinancialAPIService holds the operations of FinancialAPI: each method returns a request,
// which Execute sends.
type FinancialAPIService service

// GetCreditRequest is a GetCredit call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetCreditRequest struct {
	ctx context.Context
	api *FinancialAPIService
}

// Execute sends GetCredit and answers the decoded CreditInfo. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetCreditRequest) Execute() (*CreditInfo, *http.Response, error) {
	return r.api.rtrGetCreditExecute(r)
}

// GetCredit returns the request "Get credits"; send it with Execute.
//
// Used to retrieve the available credits of the customer account.
//
// API reference: https://realtimeregister.com/docs/api/financial/getCredit/
func (a *FinancialAPIService) GetCredit(ctx context.Context) GetCreditRequest {
	return GetCreditRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrGetCreditTarget is where GetCredit goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrGetCreditTarget(r GetCreditRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/credit"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/credit", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetCreditRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CreditInfo.
func (a *FinancialAPIService) rtrGetCreditRequest(r GetCreditRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetCreditTarget(r)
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

func (a *FinancialAPIService) rtrGetCreditExecute(r GetCreditRequest) (*CreditInfo, *http.Response, error) {
	var localVarReturnValue *CreditInfo
	localVarBody, localVarHTTPResponse, err := a.rtrGetCreditRequest(r)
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

// GetCustomerRequest is a GetCustomer call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetCustomerRequest struct {
	ctx       context.Context
	api       *FinancialAPIService
	rtrFields []CustomerFieldValue
}

// Execute sends GetCustomer and answers the decoded Customer. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetCustomerRequest) Execute() (*Customer, *http.Response, error) {
	return r.api.rtrGetCustomerExecute(r)
}

// GetCustomer returns the request "Get customer"; send it with Execute.
//
// Used to get the customer account.
//
// API reference: https://realtimeregister.com/docs/api/financial/getCustomer/
func (a *FinancialAPIService) GetCustomer(ctx context.Context) GetCustomerRequest {
	return GetCustomerRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrGetCustomerTarget is where GetCustomer goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrGetCustomerTarget(r GetCustomerRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetCustomerRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Customer, SparseExecute
// SparseCustomer.
func (a *FinancialAPIService) rtrGetCustomerRequest(r GetCustomerRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetCustomerTarget(r)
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

func (a *FinancialAPIService) rtrGetCustomerExecute(r GetCustomerRequest) (*Customer, *http.Response, error) {
	var localVarReturnValue *Customer
	localVarBody, localVarHTTPResponse, err := a.rtrGetCustomerRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseCustomer: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetCustomerRequest) SparseExecute(field CustomerFieldValue, fields ...CustomerFieldValue) (*SparseCustomer, *http.Response, error) {
	r.rtrFields = append([]CustomerFieldValue{field}, fields...)
	return r.api.rtrGetCustomerSparseExecute(r)
}

func (a *FinancialAPIService) rtrGetCustomerSparseExecute(r GetCustomerRequest) (*SparseCustomer, *http.Response, error) {
	var localVarReturnValue *SparseCustomer
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetCustomer: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetCustomerRequest(r)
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

// GetExchangeRatesRequest is a GetExchangeRates call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetExchangeRatesRequest struct {
	ctx      context.Context
	api      *FinancialAPIService
	currency ConversionCurrency
}

// Execute sends GetExchangeRates and answers the decoded ExchangeRate. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetExchangeRatesRequest) Execute() (*ExchangeRate, *http.Response, error) {
	return r.api.rtrGetExchangeRatesExecute(r)
}

// GetExchangeRates returns the request "Get exchange rates"; send it with Execute.
//
// Used to get current exchange rates used when converting to the requested currency, only USD and EUR supported.
//
// API reference: https://realtimeregister.com/docs/api/financial/getExchangeRates/
func (a *FinancialAPIService) GetExchangeRates(ctx context.Context, currency ConversionCurrency) GetExchangeRatesRequest {
	return GetExchangeRatesRequest{
		api:      a,
		ctx:      ctx,
		currency: currency,
	}
}

// rtrGetExchangeRatesTarget is where GetExchangeRates goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrGetExchangeRatesTarget(r GetExchangeRatesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/exchangerates/{currency}"
	localVarPath = strings.Replace(localVarPath, "{"+"currency"+"}", rtrPathSegment(parameterValueToString(r.currency, "currency")), -1)
	if err := rtrCheckPath("/exchangerates/{currency}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetExchangeRatesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ExchangeRate.
func (a *FinancialAPIService) rtrGetExchangeRatesRequest(r GetExchangeRatesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetExchangeRatesTarget(r)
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

func (a *FinancialAPIService) rtrGetExchangeRatesExecute(r GetExchangeRatesRequest) (*ExchangeRate, *http.Response, error) {
	var localVarReturnValue *ExchangeRate
	localVarBody, localVarHTTPResponse, err := a.rtrGetExchangeRatesRequest(r)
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

// GetFinancialTransactionRequest is a GetFinancialTransaction call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetFinancialTransactionRequest struct {
	ctx       context.Context
	api       *FinancialAPIService
	iD        int64
	rtrFields []FinancialTransactionFieldValue
}

// Execute sends GetFinancialTransaction and answers the decoded FinancialTransaction. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetFinancialTransactionRequest) Execute() (*FinancialTransaction, *http.Response, error) {
	return r.api.rtrGetFinancialTransactionExecute(r)
}

// GetFinancialTransaction returns the request "Get financial transaction"; send it with Execute.
//
// Used to get a financial transaction.
//
// API reference: https://realtimeregister.com/docs/api/financial/getFinancialTransaction/
func (a *FinancialAPIService) GetFinancialTransaction(ctx context.Context, iD int64) GetFinancialTransactionRequest {
	return GetFinancialTransactionRequest{
		api: a,
		ctx: ctx,
		iD:  iD,
	}
}

// rtrGetFinancialTransactionTarget is where GetFinancialTransaction goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrGetFinancialTransactionTarget(r GetFinancialTransactionRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/billing/financialtransactions/{id}"
	localVarPath = strings.Replace(localVarPath, "{"+"id"+"}", rtrPathSegment(parameterValueToString(r.iD, "iD")), -1)
	if err := rtrCheckPath("/billing/financialtransactions/{id}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetFinancialTransactionRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes FinancialTransaction, SparseExecute
// SparseFinancialTransaction.
func (a *FinancialAPIService) rtrGetFinancialTransactionRequest(r GetFinancialTransactionRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetFinancialTransactionTarget(r)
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

func (a *FinancialAPIService) rtrGetFinancialTransactionExecute(r GetFinancialTransactionRequest) (*FinancialTransaction, *http.Response, error) {
	var localVarReturnValue *FinancialTransaction
	localVarBody, localVarHTTPResponse, err := a.rtrGetFinancialTransactionRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseFinancialTransaction: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetFinancialTransactionRequest) SparseExecute(field FinancialTransactionFieldValue, fields ...FinancialTransactionFieldValue) (*SparseFinancialTransaction, *http.Response, error) {
	r.rtrFields = append([]FinancialTransactionFieldValue{field}, fields...)
	return r.api.rtrGetFinancialTransactionSparseExecute(r)
}

func (a *FinancialAPIService) rtrGetFinancialTransactionSparseExecute(r GetFinancialTransactionRequest) (*SparseFinancialTransaction, *http.Response, error) {
	var localVarReturnValue *SparseFinancialTransaction
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetFinancialTransaction: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetFinancialTransactionRequest(r)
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

// GetPriceListRequest is a GetPriceList call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetPriceListRequest struct {
	ctx      context.Context
	api      *FinancialAPIService
	currency *ConversionCurrency
}

// Currency sets currency: The currency to convert to. The conversion is done using exchange rates that are updated daily
func (r GetPriceListRequest) Currency(value ConversionCurrency) GetPriceListRequest {
	r.currency = &value
	return r
}

// Execute sends GetPriceList and answers the decoded PriceList. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetPriceListRequest) Execute() (*PriceList, *http.Response, error) {
	return r.api.rtrGetPriceListExecute(r)
}

// GetPriceList returns the request "Get pricelist": set what it takes, then send it with Execute.
//
// Used to get a topical list of prices for all products that are applicable for the specified customer.
//
// API reference: https://realtimeregister.com/docs/api/financial/getPriceList/
func (a *FinancialAPIService) GetPriceList(ctx context.Context) GetPriceListRequest {
	return GetPriceListRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrGetPriceListTarget is where GetPriceList goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrGetPriceListTarget(r GetPriceListRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/pricelist"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/pricelist", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	rtrAddQuery(localVarQueryParams, "currency", r.currency)
	return localVarPath, localVarQueryParams, nil
}

// rtrGetPriceListRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes PriceList.
func (a *FinancialAPIService) rtrGetPriceListRequest(r GetPriceListRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetPriceListTarget(r)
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

func (a *FinancialAPIService) rtrGetPriceListExecute(r GetPriceListRequest) (*PriceList, *http.Response, error) {
	var localVarReturnValue *PriceList
	localVarBody, localVarHTTPResponse, err := a.rtrGetPriceListRequest(r)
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

// ExecuteCached answers GetPriceList from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r GetPriceListRequest) ExecuteCached() (*PriceList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "GetPriceList", r.currency)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached PriceList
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

// ListExchangeRatesRequest is a ListExchangeRates call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListExchangeRatesRequest struct {
	ctx context.Context
	api *FinancialAPIService
}

// Execute sends ListExchangeRates and answers the decoded []ExchangeRate. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListExchangeRatesRequest) Execute() ([]ExchangeRate, *http.Response, error) {
	return r.api.rtrListExchangeRatesExecute(r)
}

// ListExchangeRates returns the request "List exchange rates"; send it with Execute.
//
// Used to list all available exchangerates.
//
// API reference: https://realtimeregister.com/docs/api/financial/listExchangeRates/
func (a *FinancialAPIService) ListExchangeRates(ctx context.Context) ListExchangeRatesRequest {
	return ListExchangeRatesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListExchangeRatesTarget is where ListExchangeRates goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrListExchangeRatesTarget(r ListExchangeRatesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/exchangerates"
	if err := rtrCheckPath("/exchangerates", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrListExchangeRatesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes []ExchangeRate.
func (a *FinancialAPIService) rtrListExchangeRatesRequest(r ListExchangeRatesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListExchangeRatesTarget(r)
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

func (a *FinancialAPIService) rtrListExchangeRatesExecute(r ListExchangeRatesRequest) ([]ExchangeRate, *http.Response, error) {
	var localVarReturnValue []ExchangeRate
	localVarBody, localVarHTTPResponse, err := a.rtrListExchangeRatesRequest(r)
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

// ListFinancialTransactionsRequest is a ListFinancialTransactions call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListFinancialTransactionsRequest struct {
	ctx       context.Context
	api       *FinancialAPIService
	filter    []FinancialTransactionCondition
	order     []Order[rtrFinancialTransactionCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []FinancialTransactionFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListFinancialTransactions's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListFinancialTransactionsRequest) Filter(conditions ...FinancialTransactionCondition) ListFinancialTransactionsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListFinancialTransactions's documentation names.
func (r ListFinancialTransactionsRequest) Order(order ...FinancialTransactionOrderValue) ListFinancialTransactionsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListFinancialTransactionsRequest) Offset(value int32) ListFinancialTransactionsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListFinancialTransactionsRequest) Limit(value int32) ListFinancialTransactionsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListFinancialTransactionsRequest) Q(value string) ListFinancialTransactionsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListFinancialTransactionsRequest) Total(value bool) ListFinancialTransactionsRequest {
	r.total = &value
	return r
}

// Execute sends ListFinancialTransactions and answers the decoded FinancialTransactionsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListFinancialTransactionsRequest) Execute() (*FinancialTransactionsList, *http.Response, error) {
	return r.api.rtrListFinancialTransactionsExecute(r)
}

// ListFinancialTransactions returns the request "List financial transactions": set what it takes, then send it with Execute.
//
// Used to list and search financial transactions.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name                 | Type                 | Sortable |
//	| -------------------- | -------------------- | -------- |
//	| id                   | Integer              | ✓        |
//	| date                 | Timestamp            | ✓        |
//	| amount               | Integer              | ✓        |
//	| processId            | Integer              | ✓        |
//	| processType          | String               | ✓        |
//	| processAction        | String               | ✓        |
//	| processIdentifier    | String               | ✓        |
//	| billableAmount       | List <Integer> |          |
//	| billableProduct      | String               |          |
//	| billableAction       | String               |          |
//	| billableProviderName | String               |          |
//	| currency             | String               | ✓        |
//
// Filter takes the conditions built by the field handles of FinancialTransactionFilter, this listing's typed
// filter, and Order the values of FinancialTransactionOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/financial/listFinancialTransactions/
func (a *FinancialAPIService) ListFinancialTransactions(ctx context.Context) ListFinancialTransactionsRequest {
	return ListFinancialTransactionsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListFinancialTransactionsTarget is where ListFinancialTransactions goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *FinancialAPIService) rtrListFinancialTransactionsTarget(r ListFinancialTransactionsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/billing/financialtransactions"
	if err := rtrCheckPath("/billing/financialtransactions", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListFinancialTransactionsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes FinancialTransactionsList, SparseExecute
// SparseFinancialTransactionsList.
func (a *FinancialAPIService) rtrListFinancialTransactionsRequest(r ListFinancialTransactionsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListFinancialTransactionsTarget(r)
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

func (a *FinancialAPIService) rtrListFinancialTransactionsExecute(r ListFinancialTransactionsRequest) (*FinancialTransactionsList, *http.Response, error) {
	var localVarReturnValue *FinancialTransactionsList
	localVarBody, localVarHTTPResponse, err := a.rtrListFinancialTransactionsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseFinancialTransactionsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListFinancialTransactionsRequest) SparseExecute(field FinancialTransactionFieldValue, fields ...FinancialTransactionFieldValue) (*SparseFinancialTransactionsList, *http.Response, error) {
	r.rtrFields = append([]FinancialTransactionFieldValue{field}, fields...)
	return r.api.rtrListFinancialTransactionsSparseExecute(r)
}

func (a *FinancialAPIService) rtrListFinancialTransactionsSparseExecute(r ListFinancialTransactionsRequest) (*SparseFinancialTransactionsList, *http.Response, error) {
	var localVarReturnValue *SparseFinancialTransactionsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListFinancialTransactions: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListFinancialTransactionsRequest(r)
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

// Count answers how many records ListFinancialTransactions matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListFinancialTransactionsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListFinancialTransactions: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListFinancialTransactions: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListFinancialTransactionsRequest) Pages() iter.Seq2[*FinancialTransactionsList, error] {
	return func(yield func(*FinancialTransactionsList, error) bool) {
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

// Entities iterates every FinancialTransaction of ListFinancialTransactions, page by page as Pages reads
// them, and stops at the first error.
func (r ListFinancialTransactionsRequest) Entities() iter.Seq2[FinancialTransaction, error] {
	return func(yield func(FinancialTransaction, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none FinancialTransaction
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

// Export reads every record ListFinancialTransactions matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListFinancialTransactionsRequest) Export(field FinancialTransactionFieldValue, fields ...FinancialTransactionFieldValue) iter.Seq2[SparseFinancialTransaction, error] {
	r.rtrFields = append([]FinancialTransactionFieldValue{field}, fields...)
	return func(yield func(SparseFinancialTransaction, error) bool) {
		var none SparseFinancialTransaction
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListFinancialTransactions: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListFinancialTransactionsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseFinancialTransaction
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListFinancialTransactions matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListFinancialTransactionsRequest) ExportTo(sink io.Writer, fields ...FinancialTransactionFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListFinancialTransactionsExport(r)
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

// rtrListFinancialTransactionsExport sends the export and hands back the answer, its body unread.
func (a *FinancialAPIService) rtrListFinancialTransactionsExport(r ListFinancialTransactionsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListFinancialTransactionsTarget(r)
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
