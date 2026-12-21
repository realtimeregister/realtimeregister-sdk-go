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

// SSLAPIService holds the operations of SSLAPI: each method returns a request,
// which Execute sends.
type SSLAPIService service

// DecodeCSRRequest is a DecodeCSR call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DecodeCSRRequest struct {
	ctx     context.Context
	api     *SSLAPIService
	command *DecodeCSRCommand
}

// Execute sends DecodeCSR and answers the decoded CSRInfoResponse. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r DecodeCSRRequest) Execute() (*CSRInfoResponse, *http.Response, error) {
	return r.api.rtrDecodeCsrExecute(r)
}

// DecodeCSR returns the request "Decode CSR"; send it with Execute.
//
// Used to decode a Certificate Signing Request.
//
// API reference: https://realtimeregister.com/docs/api/ssl/decodeCsr/
func (a *SSLAPIService) DecodeCSR(ctx context.Context, command *DecodeCSRCommand) DecodeCSRRequest {
	return DecodeCSRRequest{
		api:     a,
		ctx:     ctx,
		command: command,
	}
}

// rtrDecodeCsrTarget is where DecodeCSR goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrDecodeCsrTarget(r DecodeCSRRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/decodecsr"
	if err := rtrCheckPath("/ssl/decodecsr", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("DecodeCSR: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrDecodeCsrRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CSRInfoResponse.
func (a *SSLAPIService) rtrDecodeCsrRequest(r DecodeCSRRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDecodeCsrTarget(r)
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

func (a *SSLAPIService) rtrDecodeCsrExecute(r DecodeCSRRequest) (*CSRInfoResponse, *http.Response, error) {
	var localVarReturnValue *CSRInfoResponse
	localVarBody, localVarHTTPResponse, err := a.rtrDecodeCsrRequest(r)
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

// DownloadCertificateRequest is a DownloadCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DownloadCertificateRequest struct {
	ctx           context.Context
	api           *SSLAPIService
	certificateID int64
	format        *CertificateFormat
}

// Format sets format: The format to download the certificate in
func (r DownloadCertificateRequest) Format(value CertificateFormat) DownloadCertificateRequest {
	r.format = &value
	return r
}

// Execute sends DownloadCertificate and answers the content itself, as []byte: the api sends it
// base64 encoded and Execute decodes it, so the bytes can go to a file as they are. An
// answer that is not base64 is an error. The *http.Response keeps the wire's base64 text.
//
// The certificate in the requested format, base64 encoded. ZIP decodes to a zip archive holding the certificate and its chain, one directory per server type; CRT, CSR, PKCS7, CA_BUNDLE and FULLCHAIN to PEM text; CA to a json array of {Filename, Certificate} entries.
func (r DownloadCertificateRequest) Execute() ([]byte, *http.Response, error) {
	return r.api.rtrDownloadCertificateExecute(r)
}

// DownloadCertificate returns the request "Download": set what it takes, then send it with Execute.
//
// Used to download a certificate.
//
// API reference: https://realtimeregister.com/docs/api/ssl/downloadCertificate/
func (a *SSLAPIService) DownloadCertificate(ctx context.Context, certificateID int64) DownloadCertificateRequest {
	return DownloadCertificateRequest{
		api:           a,
		ctx:           ctx,
		certificateID: certificateID,
	}
}

// rtrDownloadCertificateTarget is where DownloadCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrDownloadCertificateTarget(r DownloadCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates/{certificateId}/download"
	localVarPath = strings.Replace(localVarPath, "{"+"certificateId"+"}", rtrPathSegment(parameterValueToString(r.certificateID, "certificateID")), -1)
	if err := rtrCheckPath("/ssl/certificates/{certificateId}/download", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	rtrAddQuery(localVarQueryParams, "format", r.format)
	return localVarPath, localVarQueryParams, nil
}

// rtrDownloadCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes []byte.
func (a *SSLAPIService) rtrDownloadCertificateRequest(r DownloadCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDownloadCertificateTarget(r)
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
	localVarHTTPHeaderAccepts := []string{"application/octet-stream", "application/json"}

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

func (a *SSLAPIService) rtrDownloadCertificateExecute(r DownloadCertificateRequest) ([]byte, *http.Response, error) {
	var localVarReturnValue []byte
	localVarBody, localVarHTTPResponse, err := a.rtrDownloadCertificateRequest(r)
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, err
	}
	// the api sends a `format: byte` answer base64 encoded; the caller gets the bytes it
	// stands for. The *http.Response keeps the wire as it was.
	localVarReturnValue, err = rtrDecodeBase64(localVarBody, localVarHTTPResponse.Header.Get("Content-Type"))
	if err != nil {
		return localVarReturnValue, localVarHTTPResponse, &APIError{
			body:  localVarBody,
			error: err.Error(),
		}
	}

	return localVarReturnValue, localVarHTTPResponse, nil
}

// GenerateAuthKeyRequest is a GenerateAuthKey call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GenerateAuthKeyRequest struct {
	ctx     context.Context
	api     *SSLAPIService
	command *GenerateAuthKeyCommand
}

// Execute sends GenerateAuthKey and answers the decoded AuthKeyResponse. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GenerateAuthKeyRequest) Execute() (*AuthKeyResponse, *http.Response, error) {
	return r.api.rtrGenerateAuthKeyExecute(r)
}

// GenerateAuthKey returns the request "Generate authKey"; send it with Execute.
//
// Used to generate an authKey for immediate issuance certificates.
//
// API reference: https://realtimeregister.com/docs/api/ssl/generateAuthKey/
func (a *SSLAPIService) GenerateAuthKey(ctx context.Context, command *GenerateAuthKeyCommand) GenerateAuthKeyRequest {
	return GenerateAuthKeyRequest{
		api:     a,
		ctx:     ctx,
		command: command,
	}
}

// rtrGenerateAuthKeyTarget is where GenerateAuthKey goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrGenerateAuthKeyTarget(r GenerateAuthKeyRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/authkey"
	if err := rtrCheckPath("/ssl/authkey", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("GenerateAuthKey: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGenerateAuthKeyRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes AuthKeyResponse.
func (a *SSLAPIService) rtrGenerateAuthKeyRequest(r GenerateAuthKeyRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGenerateAuthKeyTarget(r)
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

func (a *SSLAPIService) rtrGenerateAuthKeyExecute(r GenerateAuthKeyRequest) (*AuthKeyResponse, *http.Response, error) {
	var localVarReturnValue *AuthKeyResponse
	localVarBody, localVarHTTPResponse, err := a.rtrGenerateAuthKeyRequest(r)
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

// GetCertificateRequest is a GetCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetCertificateRequest struct {
	ctx           context.Context
	api           *SSLAPIService
	certificateID int64
	rtrFields     []CertificateFieldValue
}

// Execute sends GetCertificate and answers the decoded Certificate. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetCertificateRequest) Execute() (*Certificate, *http.Response, error) {
	return r.api.rtrGetCertificateExecute(r)
}

// GetCertificate returns the request "Get"; send it with Execute.
//
// Used to get information about a certificate.
//
// API reference: https://realtimeregister.com/docs/api/ssl/getCertificate/
func (a *SSLAPIService) GetCertificate(ctx context.Context, certificateID int64) GetCertificateRequest {
	return GetCertificateRequest{
		api:           a,
		ctx:           ctx,
		certificateID: certificateID,
	}
}

// rtrGetCertificateTarget is where GetCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrGetCertificateTarget(r GetCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates/{certificateId}"
	localVarPath = strings.Replace(localVarPath, "{"+"certificateId"+"}", rtrPathSegment(parameterValueToString(r.certificateID, "certificateID")), -1)
	if err := rtrCheckPath("/ssl/certificates/{certificateId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Certificate, SparseExecute
// SparseCertificate.
func (a *SSLAPIService) rtrGetCertificateRequest(r GetCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetCertificateTarget(r)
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

func (a *SSLAPIService) rtrGetCertificateExecute(r GetCertificateRequest) (*Certificate, *http.Response, error) {
	var localVarReturnValue *Certificate
	localVarBody, localVarHTTPResponse, err := a.rtrGetCertificateRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseCertificate: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetCertificateRequest) SparseExecute(field CertificateFieldValue, fields ...CertificateFieldValue) (*SparseCertificate, *http.Response, error) {
	r.rtrFields = append([]CertificateFieldValue{field}, fields...)
	return r.api.rtrGetCertificateSparseExecute(r)
}

func (a *SSLAPIService) rtrGetCertificateSparseExecute(r GetCertificateRequest) (*SparseCertificate, *http.Response, error) {
	var localVarReturnValue *SparseCertificate
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetCertificate: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetCertificateRequest(r)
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

// GetSSLProductRequest is a GetSSLProduct call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetSSLProductRequest struct {
	ctx       context.Context
	api       *SSLAPIService
	product   string
	rtrFields []SSLProductFieldValue
}

// Execute sends GetSSLProduct and answers the decoded SSLProduct. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetSSLProductRequest) Execute() (*SSLProduct, *http.Response, error) {
	return r.api.rtrGetSslProductExecute(r)
}

// GetSSLProduct returns the request "Get SSL Product"; send it with Execute.
//
// Used to get information about a SSL product.
//
// API reference: https://realtimeregister.com/docs/api/ssl/getSslProduct/
func (a *SSLAPIService) GetSSLProduct(ctx context.Context, product string) GetSSLProductRequest {
	return GetSSLProductRequest{
		api:     a,
		ctx:     ctx,
		product: product,
	}
}

// rtrGetSslProductTarget is where GetSSLProduct goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrGetSslProductTarget(r GetSSLProductRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/products/{product}"
	localVarPath = strings.Replace(localVarPath, "{"+"product"+"}", rtrPathSegment(parameterValueToString(r.product, "product")), -1)
	if err := rtrCheckPath("/ssl/products/{product}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetSslProductRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SSLProduct, SparseExecute
// SparseSSLProduct.
func (a *SSLAPIService) rtrGetSslProductRequest(r GetSSLProductRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetSslProductTarget(r)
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

func (a *SSLAPIService) rtrGetSslProductExecute(r GetSSLProductRequest) (*SSLProduct, *http.Response, error) {
	var localVarReturnValue *SSLProduct
	localVarBody, localVarHTTPResponse, err := a.rtrGetSslProductRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseSSLProduct: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetSSLProductRequest) SparseExecute(field SSLProductFieldValue, fields ...SSLProductFieldValue) (*SparseSSLProduct, *http.Response, error) {
	r.rtrFields = append([]SSLProductFieldValue{field}, fields...)
	return r.api.rtrGetSslProductSparseExecute(r)
}

func (a *SSLAPIService) rtrGetSslProductSparseExecute(r GetSSLProductRequest) (*SparseSSLProduct, *http.Response, error) {
	var localVarReturnValue *SparseSSLProduct
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetSSLProduct: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetSslProductRequest(r)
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

// ExecuteCached answers GetSSLProduct from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r GetSSLProductRequest) ExecuteCached() (*SSLProduct, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "GetSslProduct", r.product)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached SSLProduct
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

// ImportCertificateRequest is a ImportCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ImportCertificateRequest struct {
	ctx     context.Context
	api     *SSLAPIService
	command *ImportCertificateCommand
}

// Execute sends ImportCertificate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r ImportCertificateRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrImportCertificateExecute(r)
}

// ImportCertificate returns the request "Import SSL certificate"; send it with Execute.
//
// Existing SSL certificates can be imported when migrating to Realtime Register. This can help maintain a complete
// overview of your certificates.
//
// API reference: https://realtimeregister.com/docs/api/ssl/importCertificate/
func (a *SSLAPIService) ImportCertificate(ctx context.Context, command *ImportCertificateCommand) ImportCertificateRequest {
	return ImportCertificateRequest{
		api:     a,
		ctx:     ctx,
		command: command,
	}
}

// rtrImportCertificateTarget is where ImportCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrImportCertificateTarget(r ImportCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/import"
	if err := rtrCheckPath("/ssl/import", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("ImportCertificate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrImportCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SSLAPIService) rtrImportCertificateRequest(r ImportCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrImportCertificateTarget(r)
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

func (a *SSLAPIService) rtrImportCertificateExecute(r ImportCertificateRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrImportCertificateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ListCertificatesRequest is a ListCertificates call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListCertificatesRequest struct {
	ctx       context.Context
	api       *SSLAPIService
	filter    []CertificateCondition
	order     []Order[rtrCertificateCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []CertificateFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListCertificates's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListCertificatesRequest) Filter(conditions ...CertificateCondition) ListCertificatesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListCertificates's documentation names.
func (r ListCertificatesRequest) Order(order ...CertificateOrderValue) ListCertificatesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListCertificatesRequest) Offset(value int32) ListCertificatesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListCertificatesRequest) Limit(value int32) ListCertificatesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListCertificatesRequest) Q(value string) ListCertificatesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListCertificatesRequest) Total(value bool) ListCertificatesRequest {
	r.total = &value
	return r
}

// Execute sends ListCertificates and answers the decoded CertificatesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListCertificatesRequest) Execute() (*CertificatesList, *http.Response, error) {
	return r.api.rtrListCertificatesExecute(r)
}

// ListCertificates returns the request "List certificates": set what it takes, then send it with Execute.
//
// Used to list and search certificates.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name                | Type                | Sortable |
//	| ------------------- | ------------------- | -------- |
//	| id                  | Integer             | ✓        |
//	| domainName          | String              | ✓        |
//	| validationType      | Enum                | ✓        |
//	| certificateType     | Enum                | ✓        |
//	| product             | String              | ✓        |
//	| organization        | String              | ✓        |
//	| department          | String              | ✓        |
//	| providerId          | String              | ✓        |
//	| postalCode          | String              | ✓        |
//	| city                | String              | ✓        |
//	| state               | String              | ✓        |
//	| country             | String              | ✓        |
//	| startDate           | Timestamp           | ✓        |
//	| expiryDate          | Timestamp           | ✓        |
//	| subscriptionEndDate | Timestamp           | ✓        |
//	| contact             | String              | ✓        |
//	| coc                 | String              | ✓        |
//	| status              | Enum                | ✓        |
//	| publicKeyAlgorithm  | Enum                | ✓        |
//	| publicKeySize       | Integer             | ✓        |
//	| fingerprint         | String              | ✓        |
//	| process             | Integer             | ✓        |
//	| addressLine         | List <String> |          |
//	| san                 | List <String> |          |
//
// Filter takes the conditions built by the field handles of CertificateFilter, this listing's typed
// filter, and Order the values of CertificateOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/ssl/listCertificates/
func (a *SSLAPIService) ListCertificates(ctx context.Context) ListCertificatesRequest {
	return ListCertificatesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListCertificatesTarget is where ListCertificates goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrListCertificatesTarget(r ListCertificatesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates"
	if err := rtrCheckPath("/ssl/certificates", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListCertificatesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CertificatesList, SparseExecute
// SparseCertificatesList.
func (a *SSLAPIService) rtrListCertificatesRequest(r ListCertificatesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListCertificatesTarget(r)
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

func (a *SSLAPIService) rtrListCertificatesExecute(r ListCertificatesRequest) (*CertificatesList, *http.Response, error) {
	var localVarReturnValue *CertificatesList
	localVarBody, localVarHTTPResponse, err := a.rtrListCertificatesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseCertificatesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListCertificatesRequest) SparseExecute(field CertificateFieldValue, fields ...CertificateFieldValue) (*SparseCertificatesList, *http.Response, error) {
	r.rtrFields = append([]CertificateFieldValue{field}, fields...)
	return r.api.rtrListCertificatesSparseExecute(r)
}

func (a *SSLAPIService) rtrListCertificatesSparseExecute(r ListCertificatesRequest) (*SparseCertificatesList, *http.Response, error) {
	var localVarReturnValue *SparseCertificatesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListCertificates: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListCertificatesRequest(r)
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

// Count answers how many records ListCertificates matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListCertificatesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListCertificates: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListCertificates: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListCertificatesRequest) Pages() iter.Seq2[*CertificatesList, error] {
	return func(yield func(*CertificatesList, error) bool) {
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

// Entities iterates every Certificate of ListCertificates, page by page as Pages reads
// them, and stops at the first error.
func (r ListCertificatesRequest) Entities() iter.Seq2[Certificate, error] {
	return func(yield func(Certificate, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Certificate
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

// Export reads every record ListCertificates matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListCertificatesRequest) Export(field CertificateFieldValue, fields ...CertificateFieldValue) iter.Seq2[SparseCertificate, error] {
	r.rtrFields = append([]CertificateFieldValue{field}, fields...)
	return func(yield func(SparseCertificate, error) bool) {
		var none SparseCertificate
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListCertificates: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListCertificatesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseCertificate
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListCertificates matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListCertificatesRequest) ExportTo(sink io.Writer, fields ...CertificateFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListCertificatesExport(r)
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

// rtrListCertificatesExport sends the export and hands back the answer, its body unread.
func (a *SSLAPIService) rtrListCertificatesExport(r ListCertificatesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListCertificatesTarget(r)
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

// ListDCVEmailAddressesRequest is a ListDCVEmailAddresses call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListDCVEmailAddressesRequest struct {
	ctx        context.Context
	api        *SSLAPIService
	domainName string
	product    *string
}

// Product sets product: The product to get the email addresses for, this determines the certificate authority that is asked
func (r ListDCVEmailAddressesRequest) Product(value string) ListDCVEmailAddressesRequest {
	r.product = &value
	return r
}

// Execute sends ListDCVEmailAddresses and answers the decoded []string. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListDCVEmailAddressesRequest) Execute() ([]string, *http.Response, error) {
	return r.api.rtrListDcvEmailAddressesExecute(r)
}

// ListDCVEmailAddresses returns the request "List DCV email addresses": set what it takes, then send it with Execute.
//
// Used to get a list of the email addresses that can be used for email based domain control validation.
//
// API reference: https://realtimeregister.com/docs/api/ssl/listDcvEmailAddresses/
func (a *SSLAPIService) ListDCVEmailAddresses(ctx context.Context, domainName string) ListDCVEmailAddressesRequest {
	return ListDCVEmailAddressesRequest{
		api:        a,
		ctx:        ctx,
		domainName: domainName,
	}
}

// rtrListDcvEmailAddressesTarget is where ListDCVEmailAddresses goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrListDcvEmailAddressesTarget(r ListDCVEmailAddressesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/dcvemailaddresslist/{domainName}"
	localVarPath = strings.Replace(localVarPath, "{"+"domainName"+"}", rtrPathSegment(parameterValueToString(r.domainName, "domainName")), -1)
	if err := rtrCheckPath("/ssl/dcvemailaddresslist/{domainName}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.domainName) < 3 {
		return "", nil, reportError("domainName must be at least 3 characters")
	}
	if strlen(r.domainName) > 255 {
		return "", nil, reportError("domainName must be at most 255 characters")
	}
	rtrAddQuery(localVarQueryParams, "product", r.product)
	return localVarPath, localVarQueryParams, nil
}

// rtrListDcvEmailAddressesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes []string.
func (a *SSLAPIService) rtrListDcvEmailAddressesRequest(r ListDCVEmailAddressesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListDcvEmailAddressesTarget(r)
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

func (a *SSLAPIService) rtrListDcvEmailAddressesExecute(r ListDCVEmailAddressesRequest) ([]string, *http.Response, error) {
	var localVarReturnValue []string
	localVarBody, localVarHTTPResponse, err := a.rtrListDcvEmailAddressesRequest(r)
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

// ListSSLProductsRequest is a ListSSLProducts call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListSSLProductsRequest struct {
	ctx       context.Context
	api       *SSLAPIService
	filter    []SSLProductCondition
	order     []Order[rtrSslProductCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []SSLProductFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListSSLProducts's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListSSLProductsRequest) Filter(conditions ...SSLProductCondition) ListSSLProductsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListSSLProducts's documentation names.
func (r ListSSLProductsRequest) Order(order ...SSLProductOrderValue) ListSSLProductsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListSSLProductsRequest) Offset(value int32) ListSSLProductsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListSSLProductsRequest) Limit(value int32) ListSSLProductsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListSSLProductsRequest) Q(value string) ListSSLProductsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListSSLProductsRequest) Total(value bool) ListSSLProductsRequest {
	r.total = &value
	return r
}

// Execute sends ListSSLProducts and answers the decoded SSLProductsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListSSLProductsRequest) Execute() (*SSLProductsList, *http.Response, error) {
	return r.api.rtrListSslProductsExecute(r)
}

// ListSSLProducts returns the request "List SSL Products": set what it takes, then send it with Execute.
//
// Used to list ssl products.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name            | Type                 | Sortable |
//	| --------------- | -------------------- | -------- |
//	| product         | String               | ✓        |
//	| brand           | String               | ✓        |
//	| name            | String               | ✓        |
//	| validationType  | Enum                 | ✓        |
//	| certificateType | Enum                 | ✓        |
//	| features        | List <Enum>    |          |
//	| periods         | List <Integer> |          |
//	| renewFrom       | List <String>  |          |
//	| warranty        | Integer              | ✓        |
//	| issueTime       | String               | ✓        |
//	| includedDomains | Integer              | ✓        |
//	| maxDomains      | Integer              | ✓        |
//
// Filter takes the conditions built by the field handles of SSLProductFilter, this listing's typed
// filter, and Order the values of SSLProductOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/ssl/listSslProducts/
func (a *SSLAPIService) ListSSLProducts(ctx context.Context) ListSSLProductsRequest {
	return ListSSLProductsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListSslProductsTarget is where ListSSLProducts goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrListSslProductsTarget(r ListSSLProductsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/products"
	if err := rtrCheckPath("/ssl/products", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListSslProductsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes SSLProductsList, SparseExecute
// SparseSSLProductsList.
func (a *SSLAPIService) rtrListSslProductsRequest(r ListSSLProductsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListSslProductsTarget(r)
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

func (a *SSLAPIService) rtrListSslProductsExecute(r ListSSLProductsRequest) (*SSLProductsList, *http.Response, error) {
	var localVarReturnValue *SSLProductsList
	localVarBody, localVarHTTPResponse, err := a.rtrListSslProductsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseSSLProductsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListSSLProductsRequest) SparseExecute(field SSLProductFieldValue, fields ...SSLProductFieldValue) (*SparseSSLProductsList, *http.Response, error) {
	r.rtrFields = append([]SSLProductFieldValue{field}, fields...)
	return r.api.rtrListSslProductsSparseExecute(r)
}

func (a *SSLAPIService) rtrListSslProductsSparseExecute(r ListSSLProductsRequest) (*SparseSSLProductsList, *http.Response, error) {
	var localVarReturnValue *SparseSSLProductsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListSSLProducts: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListSslProductsRequest(r)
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

// Count answers how many records ListSSLProducts matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListSSLProductsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListSSLProducts: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListSSLProducts: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListSSLProductsRequest) Pages() iter.Seq2[*SSLProductsList, error] {
	return func(yield func(*SSLProductsList, error) bool) {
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

// Entities iterates every SSLProduct of ListSSLProducts, page by page as Pages reads
// them, and stops at the first error.
func (r ListSSLProductsRequest) Entities() iter.Seq2[SSLProduct, error] {
	return func(yield func(SSLProduct, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none SSLProduct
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

// Export reads every record ListSSLProducts matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListSSLProductsRequest) Export(field SSLProductFieldValue, fields ...SSLProductFieldValue) iter.Seq2[SparseSSLProduct, error] {
	r.rtrFields = append([]SSLProductFieldValue{field}, fields...)
	return func(yield func(SparseSSLProduct, error) bool) {
		var none SparseSSLProduct
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListSSLProducts: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListSslProductsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseSSLProduct
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListSSLProducts matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListSSLProductsRequest) ExportTo(sink io.Writer, fields ...SSLProductFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListSslProductsExport(r)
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

// rtrListSslProductsExport sends the export and hands back the answer, its body unread.
func (a *SSLAPIService) rtrListSslProductsExport(r ListSSLProductsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListSslProductsTarget(r)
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

// ExecuteCached answers ListSSLProducts from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListSSLProductsRequest) ExecuteCached() (*SSLProductsList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListSslProducts", rtrFilterKey(r.filter), rtrOrderKey(r.order), r.offset, r.limit, r.q, r.total)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached SSLProductsList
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

// ReissueCertificateRequest is a ReissueCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ReissueCertificateRequest struct {
	ctx           context.Context
	api           *SSLAPIService
	certificateID int64
	command       *ReissueCertificateCommand
}

// Execute sends ReissueCertificate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded CertificateResponse.
// The *http.Response is the raw answer, unchanged.
func (r ReissueCertificateRequest) Execute() (*ProcessResponse[CertificateResponse], *http.Response, error) {
	return r.api.rtrReissueCertificateExecute(r)
}

// ReissueCertificate returns the request "Reissue"; send it with Execute.
//
// Used to reissue a certificate.
//
// API reference: https://realtimeregister.com/docs/api/ssl/reissueCertificate/
func (a *SSLAPIService) ReissueCertificate(ctx context.Context, certificateID int64, command *ReissueCertificateCommand) ReissueCertificateRequest {
	return ReissueCertificateRequest{
		api:           a,
		ctx:           ctx,
		certificateID: certificateID,
		command:       command,
	}
}

// rtrReissueCertificateTarget is where ReissueCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrReissueCertificateTarget(r ReissueCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates/{certificateId}/reissue"
	localVarPath = strings.Replace(localVarPath, "{"+"certificateId"+"}", rtrPathSegment(parameterValueToString(r.certificateID, "certificateID")), -1)
	if err := rtrCheckPath("/ssl/certificates/{certificateId}/reissue", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("ReissueCertificate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrReissueCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CertificateResponse.
func (a *SSLAPIService) rtrReissueCertificateRequest(r ReissueCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrReissueCertificateTarget(r)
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

func (a *SSLAPIService) rtrReissueCertificateExecute(r ReissueCertificateRequest) (*ProcessResponse[CertificateResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrReissueCertificateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[CertificateResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult CertificateResponse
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

// ExecuteAsQuote asks what ReissueCertificate would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r ReissueCertificateRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrReissueCertificateTarget(r)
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

// RenewCertificateRequest is a RenewCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RenewCertificateRequest struct {
	ctx           context.Context
	api           *SSLAPIService
	certificateID int64
	command       *RenewCertificateCommand
}

// Execute sends RenewCertificate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded CertificateResponse.
// The *http.Response is the raw answer, unchanged.
func (r RenewCertificateRequest) Execute() (*ProcessResponse[CertificateResponse], *http.Response, error) {
	return r.api.rtrRenewCertificateExecute(r)
}

// RenewCertificate returns the request "Renew"; send it with Execute.
//
// Used to renew a certificate that is about to expire.
//
// API reference: https://realtimeregister.com/docs/api/ssl/renewCertificate/
func (a *SSLAPIService) RenewCertificate(ctx context.Context, certificateID int64, command *RenewCertificateCommand) RenewCertificateRequest {
	return RenewCertificateRequest{
		api:           a,
		ctx:           ctx,
		certificateID: certificateID,
		command:       command,
	}
}

// rtrRenewCertificateTarget is where RenewCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrRenewCertificateTarget(r RenewCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates/{certificateId}/renew"
	localVarPath = strings.Replace(localVarPath, "{"+"certificateId"+"}", rtrPathSegment(parameterValueToString(r.certificateID, "certificateID")), -1)
	if err := rtrCheckPath("/ssl/certificates/{certificateId}/renew", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("RenewCertificate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrRenewCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CertificateResponse.
func (a *SSLAPIService) rtrRenewCertificateRequest(r RenewCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRenewCertificateTarget(r)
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

func (a *SSLAPIService) rtrRenewCertificateExecute(r RenewCertificateRequest) (*ProcessResponse[CertificateResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrRenewCertificateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[CertificateResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult CertificateResponse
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

// ExecuteAsQuote asks what RenewCertificate would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r RenewCertificateRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrRenewCertificateTarget(r)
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

// RequestCertificateRequest is a RequestCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RequestCertificateRequest struct {
	ctx     context.Context
	api     *SSLAPIService
	command *RequestCertificateCommand
}

// Execute sends RequestCertificate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// Result is the decoded CertificateResponse.
// The *http.Response is the raw answer, unchanged.
func (r RequestCertificateRequest) Execute() (*ProcessResponse[CertificateResponse], *http.Response, error) {
	return r.api.rtrRequestCertificateExecute(r)
}

// RequestCertificate returns the request "Request"; send it with Execute.
//
// Used to request a certificate.
//
// API reference: https://realtimeregister.com/docs/api/ssl/requestCertificate/
func (a *SSLAPIService) RequestCertificate(ctx context.Context, command *RequestCertificateCommand) RequestCertificateRequest {
	return RequestCertificateRequest{
		api:     a,
		ctx:     ctx,
		command: command,
	}
}

// rtrRequestCertificateTarget is where RequestCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrRequestCertificateTarget(r RequestCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates"
	if err := rtrCheckPath("/ssl/certificates", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("RequestCertificate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrRequestCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CertificateResponse.
func (a *SSLAPIService) rtrRequestCertificateRequest(r RequestCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRequestCertificateTarget(r)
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

func (a *SSLAPIService) rtrRequestCertificateExecute(r RequestCertificateRequest) (*ProcessResponse[CertificateResponse], *http.Response, error) {
	localVarBody, localVarHTTPResponse, err := a.rtrRequestCertificateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[CertificateResponse]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	// a status may answer without a body although the command declares one, and that is
	// a success with no result yet, not a decoding failure
	if len(localVarBody) > 0 {
		var localVarResult CertificateResponse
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

// ExecuteAsQuote asks what RequestCertificate would cost, without performing it: the same
// request with quote=true, which the api answers with the price.
func (r RequestCertificateRequest) ExecuteAsQuote() (*QuoteResponse, *http.Response, error) {
	a := r.api
	// the same path and argument checks as Execute
	localVarPath, localVarQueryParams, err := a.rtrRequestCertificateTarget(r)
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

// RevokeCertificateRequest is a RevokeCertificate call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type RevokeCertificateRequest struct {
	ctx           context.Context
	api           *SSLAPIService
	certificateID int64
	command       *RevokeCertificateCommand
}

// Execute sends RevokeCertificate, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r RevokeCertificateRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrRevokeCertificateExecute(r)
}

// RevokeCertificate returns the request "Revoke"; send it with Execute.
//
// Used to revoke a certificate.
//
// API reference: https://realtimeregister.com/docs/api/ssl/revokeCertificate/
func (a *SSLAPIService) RevokeCertificate(ctx context.Context, certificateID int64, command *RevokeCertificateCommand) RevokeCertificateRequest {
	return RevokeCertificateRequest{
		api:           a,
		ctx:           ctx,
		certificateID: certificateID,
		command:       command,
	}
}

// rtrRevokeCertificateTarget is where RevokeCertificate goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrRevokeCertificateTarget(r RevokeCertificateRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/ssl/certificates/{certificateId}"
	localVarPath = strings.Replace(localVarPath, "{"+"certificateId"+"}", rtrPathSegment(parameterValueToString(r.certificateID, "certificateID")), -1)
	if err := rtrCheckPath("/ssl/certificates/{certificateId}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("RevokeCertificate: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrRevokeCertificateRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SSLAPIService) rtrRevokeCertificateRequest(r RevokeCertificateRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrRevokeCertificateTarget(r)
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

func (a *SSLAPIService) rtrRevokeCertificateExecute(r RevokeCertificateRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrRevokeCertificateRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ScheduleValidationCallRequest is a ScheduleValidationCall call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ScheduleValidationCallRequest struct {
	ctx       context.Context
	api       *SSLAPIService
	processID int64
	command   *ScheduleValidationCallCommand
}

// Execute sends ScheduleValidationCall. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ScheduleValidationCallRequest) Execute() (*http.Response, error) {
	return r.api.rtrScheduleValidationCallExecute(r)
}

// ScheduleValidationCall returns the request "Schedule validation call"; send it with Execute.
//
// Used to schedule a validation call. This call is only available for Sectigo products.
//
// API reference: https://realtimeregister.com/docs/api/ssl/scheduleValidationCall/
func (a *SSLAPIService) ScheduleValidationCall(ctx context.Context, processID int64, command *ScheduleValidationCallCommand) ScheduleValidationCallRequest {
	return ScheduleValidationCallRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
		command:   command,
	}
}

// rtrScheduleValidationCallTarget is where ScheduleValidationCall goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrScheduleValidationCallTarget(r ScheduleValidationCallRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}/schedule-validation-call"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}/schedule-validation-call", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("ScheduleValidationCall: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrScheduleValidationCallRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SSLAPIService) rtrScheduleValidationCallRequest(r ScheduleValidationCallRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrScheduleValidationCallTarget(r)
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

func (a *SSLAPIService) rtrScheduleValidationCallExecute(r ScheduleValidationCallRequest) (*http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrScheduleValidationCallRequest(r)
	if err != nil {
		return localVarHTTPResponse, err
	}
	return localVarHTTPResponse, nil
}

// SendSubscriberAgreementRequest is a SendSubscriberAgreement call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type SendSubscriberAgreementRequest struct {
	ctx       context.Context
	api       *SSLAPIService
	processID int64
	command   *SendSubscriberAgreementCommand
}

// Execute sends SendSubscriberAgreement. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r SendSubscriberAgreementRequest) Execute() (*http.Response, error) {
	return r.api.rtrSendSubscriberAgreementExecute(r)
}

// SendSubscriberAgreement returns the request "Send subscriber agreement"; send it with Execute.
//
// Used to send a subscriber agreement for a certificate. This call is only available for Sectigo products.
//
// API reference: https://realtimeregister.com/docs/api/ssl/sendSubscriberAgreement/
func (a *SSLAPIService) SendSubscriberAgreement(ctx context.Context, processID int64, command *SendSubscriberAgreementCommand) SendSubscriberAgreementRequest {
	return SendSubscriberAgreementRequest{
		api:       a,
		ctx:       ctx,
		processID: processID,
		command:   command,
	}
}

// rtrSendSubscriberAgreementTarget is where SendSubscriberAgreement goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *SSLAPIService) rtrSendSubscriberAgreementTarget(r SendSubscriberAgreementRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/processes/{processId}/send-subscriber-agreement"
	localVarPath = strings.Replace(localVarPath, "{"+"processId"+"}", rtrPathSegment(parameterValueToString(r.processID, "processID")), -1)
	if err := rtrCheckPath("/processes/{processId}/send-subscriber-agreement", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if r.command == nil {
		return "", nil, reportError("SendSubscriberAgreement: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrSendSubscriberAgreementRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *SSLAPIService) rtrSendSubscriberAgreementRequest(r SendSubscriberAgreementRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrSendSubscriberAgreementTarget(r)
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

func (a *SSLAPIService) rtrSendSubscriberAgreementExecute(r SendSubscriberAgreementRequest) (*http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrSendSubscriberAgreementRequest(r)
	if err != nil {
		return localVarHTTPResponse, err
	}
	return localVarHTTPResponse, nil
}
