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

// ContactsAPIService holds the operations of ContactsAPI: each method returns a request,
// which Execute sends.
type ContactsAPIService service

// AddContactRegistryPropertiesRequest is a AddContactRegistryProperties call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type AddContactRegistryPropertiesRequest struct {
	ctx      context.Context
	api      *ContactsAPIService
	handle   string
	registry string
	command  *AddContactRegistryPropertiesCommand
}

// Execute sends AddContactRegistryProperties, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r AddContactRegistryPropertiesRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrAddContactRegistryPropertiesExecute(r)
}

// AddContactRegistryProperties returns the request "Add contact registry properties"; send it with Execute.
//
// Used to add contact registry properties, available properties can be dynamically listed using the
// [tld info](/docs/api/providers/infoTld/) call. Also an overview is provided on the
// [properties overview](https://dm.realtimeregister.com/docs/api/tlds/metadata#contactProperties) page.
//
// API reference: https://realtimeregister.com/docs/api/contacts/addContactRegistryProperties/
func (a *ContactsAPIService) AddContactRegistryProperties(ctx context.Context, handle string, registry string, command *AddContactRegistryPropertiesCommand) AddContactRegistryPropertiesRequest {
	return AddContactRegistryPropertiesRequest{
		api:      a,
		ctx:      ctx,
		handle:   handle,
		registry: registry,
		command:  command,
	}
}

// rtrAddContactRegistryPropertiesTarget is where AddContactRegistryProperties goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrAddContactRegistryPropertiesTarget(r AddContactRegistryPropertiesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}/{registry}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"registry"+"}", rtrPathSegment(parameterValueToString(r.registry, "registry")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}/{registry}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("AddContactRegistryProperties: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrAddContactRegistryPropertiesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrAddContactRegistryPropertiesRequest(r AddContactRegistryPropertiesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrAddContactRegistryPropertiesTarget(r)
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

func (a *ContactsAPIService) rtrAddContactRegistryPropertiesExecute(r AddContactRegistryPropertiesRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrAddContactRegistryPropertiesRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// CreateContactRequest is a CreateContact call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type CreateContactRequest struct {
	ctx     context.Context
	api     *ContactsAPIService
	handle  string
	command *CreateContactCommand
}

// Execute sends CreateContact, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r CreateContactRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrCreateContactExecute(r)
}

// CreateContact returns the request "Create Contact"; send it with Execute.
//
// Used to create a contact.
//
// API reference: https://realtimeregister.com/docs/api/contacts/createContact/
func (a *ContactsAPIService) CreateContact(ctx context.Context, handle string, command *CreateContactCommand) CreateContactRequest {
	return CreateContactRequest{
		api:     a,
		ctx:     ctx,
		handle:  handle,
		command: command,
	}
}

// rtrCreateContactTarget is where CreateContact goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrCreateContactTarget(r CreateContactRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("CreateContact: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrCreateContactRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrCreateContactRequest(r CreateContactRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrCreateContactTarget(r)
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

func (a *ContactsAPIService) rtrCreateContactExecute(r CreateContactRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrCreateContactRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// DeleteContactRequest is a DeleteContact call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type DeleteContactRequest struct {
	ctx    context.Context
	api    *ContactsAPIService
	handle string
}

// Execute sends DeleteContact, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r DeleteContactRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrDeleteContactExecute(r)
}

// DeleteContact returns the request "Delete contact"; send it with Execute.
//
// Used to delete a contact.
//
// API reference: https://realtimeregister.com/docs/api/contacts/deleteContact/
func (a *ContactsAPIService) DeleteContact(ctx context.Context, handle string) DeleteContactRequest {
	return DeleteContactRequest{
		api:    a,
		ctx:    ctx,
		handle: handle,
	}
}

// rtrDeleteContactTarget is where DeleteContact goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrDeleteContactTarget(r DeleteContactRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrDeleteContactRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrDeleteContactRequest(r DeleteContactRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrDeleteContactTarget(r)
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

func (a *ContactsAPIService) rtrDeleteContactExecute(r DeleteContactRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrDeleteContactRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// GetContactRequest is a GetContact call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetContactRequest struct {
	ctx       context.Context
	api       *ContactsAPIService
	handle    string
	rtrFields []ContactFieldValue
}

// Execute sends GetContact and answers the decoded Contact. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetContactRequest) Execute() (*Contact, *http.Response, error) {
	return r.api.rtrGetContactExecute(r)
}

// GetContact returns the request "Get contact"; send it with Execute.
//
// Used to get a contact.
//
// API reference: https://realtimeregister.com/docs/api/contacts/getContact/
func (a *ContactsAPIService) GetContact(ctx context.Context, handle string) GetContactRequest {
	return GetContactRequest{
		api:    a,
		ctx:    ctx,
		handle: handle,
	}
}

// rtrGetContactTarget is where GetContact goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrGetContactTarget(r GetContactRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrGetContactRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Contact, SparseExecute
// SparseContact.
func (a *ContactsAPIService) rtrGetContactRequest(r GetContactRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetContactTarget(r)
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

func (a *ContactsAPIService) rtrGetContactExecute(r GetContactRequest) (*Contact, *http.Response, error) {
	var localVarReturnValue *Contact
	localVarBody, localVarHTTPResponse, err := a.rtrGetContactRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseContact: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetContactRequest) SparseExecute(field ContactFieldValue, fields ...ContactFieldValue) (*SparseContact, *http.Response, error) {
	r.rtrFields = append([]ContactFieldValue{field}, fields...)
	return r.api.rtrGetContactSparseExecute(r)
}

func (a *ContactsAPIService) rtrGetContactSparseExecute(r GetContactRequest) (*SparseContact, *http.Response, error) {
	var localVarReturnValue *SparseContact
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetContact: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetContactRequest(r)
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

// GetCountryRequest is a GetCountry call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetCountryRequest struct {
	ctx       context.Context
	api       *ContactsAPIService
	code      string
	rtrFields []CountryFieldValue
}

// Execute sends GetCountry and answers the decoded Country. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetCountryRequest) Execute() (*Country, *http.Response, error) {
	return r.api.rtrGetCountryExecute(r)
}

// GetCountry returns the request "Get country"; send it with Execute.
//
// Used to get a country.
//
// API reference: https://realtimeregister.com/docs/api/contacts/getCountry/
func (a *ContactsAPIService) GetCountry(ctx context.Context, code string) GetCountryRequest {
	return GetCountryRequest{
		api:  a,
		ctx:  ctx,
		code: code,
	}
}

// rtrGetCountryTarget is where GetCountry goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrGetCountryTarget(r GetCountryRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/countries/{code}"
	localVarPath = strings.Replace(localVarPath, "{"+"code"+"}", rtrPathSegment(parameterValueToString(r.code, "code")), -1)
	if err := rtrCheckPath("/countries/{code}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if strlen(r.code) < 2 {
		return "", nil, reportError("code must be at least 2 characters")
	}
	if strlen(r.code) > 2 {
		return "", nil, reportError("code must be at most 2 characters")
	}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetCountryRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Country, SparseExecute
// SparseCountry.
func (a *ContactsAPIService) rtrGetCountryRequest(r GetCountryRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetCountryTarget(r)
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

func (a *ContactsAPIService) rtrGetCountryExecute(r GetCountryRequest) (*Country, *http.Response, error) {
	var localVarReturnValue *Country
	localVarBody, localVarHTTPResponse, err := a.rtrGetCountryRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseCountry: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetCountryRequest) SparseExecute(field CountryFieldValue, fields ...CountryFieldValue) (*SparseCountry, *http.Response, error) {
	r.rtrFields = append([]CountryFieldValue{field}, fields...)
	return r.api.rtrGetCountrySparseExecute(r)
}

func (a *ContactsAPIService) rtrGetCountrySparseExecute(r GetCountryRequest) (*SparseCountry, *http.Response, error) {
	var localVarReturnValue *SparseCountry
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetCountry: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetCountryRequest(r)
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

// ExecuteCached answers GetCountry from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r GetCountryRequest) ExecuteCached() (*Country, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "GetCountry", r.code)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached Country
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

// GetValidationCategoryRequest is a GetValidationCategory call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetValidationCategoryRequest struct {
	ctx       context.Context
	api       *ContactsAPIService
	category  string
	rtrFields []ValidationCategoryFieldValue
}

// Execute sends GetValidationCategory and answers the decoded ValidationCategory. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetValidationCategoryRequest) Execute() (*ValidationCategory, *http.Response, error) {
	return r.api.rtrGetValidationCategoryExecute(r)
}

// GetValidationCategory returns the request "Get validation category"; send it with Execute.
//
// Used to get a validation category.
//
// API reference: https://realtimeregister.com/docs/api/contacts/getValidationCategory/
func (a *ContactsAPIService) GetValidationCategory(ctx context.Context, category string) GetValidationCategoryRequest {
	return GetValidationCategoryRequest{
		api:      a,
		ctx:      ctx,
		category: category,
	}
}

// rtrGetValidationCategoryTarget is where GetValidationCategory goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrGetValidationCategoryTarget(r GetValidationCategoryRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/validation/categories/{category}"
	localVarPath = strings.Replace(localVarPath, "{"+"category"+"}", rtrPathSegment(parameterValueToString(r.category, "category")), -1)
	if err := rtrCheckPath("/validation/categories/{category}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetValidationCategoryRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ValidationCategory, SparseExecute
// SparseValidationCategory.
func (a *ContactsAPIService) rtrGetValidationCategoryRequest(r GetValidationCategoryRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetValidationCategoryTarget(r)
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

func (a *ContactsAPIService) rtrGetValidationCategoryExecute(r GetValidationCategoryRequest) (*ValidationCategory, *http.Response, error) {
	var localVarReturnValue *ValidationCategory
	localVarBody, localVarHTTPResponse, err := a.rtrGetValidationCategoryRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseValidationCategory: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetValidationCategoryRequest) SparseExecute(field ValidationCategoryFieldValue, fields ...ValidationCategoryFieldValue) (*SparseValidationCategory, *http.Response, error) {
	r.rtrFields = append([]ValidationCategoryFieldValue{field}, fields...)
	return r.api.rtrGetValidationCategorySparseExecute(r)
}

func (a *ContactsAPIService) rtrGetValidationCategorySparseExecute(r GetValidationCategoryRequest) (*SparseValidationCategory, *http.Response, error) {
	var localVarReturnValue *SparseValidationCategory
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetValidationCategory: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetValidationCategoryRequest(r)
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

// ExecuteCached answers GetValidationCategory from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r GetValidationCategoryRequest) ExecuteCached() (*ValidationCategory, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "GetValidationCategory", r.category)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached ValidationCategory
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

// ListContactsRequest is a ListContacts call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListContactsRequest struct {
	ctx       context.Context
	api       *ContactsAPIService
	filter    []ContactCondition
	order     []Order[rtrContactCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []ContactFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListContacts's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListContactsRequest) Filter(conditions ...ContactCondition) ListContactsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListContacts's documentation names.
func (r ListContactsRequest) Order(order ...ContactOrderValue) ListContactsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListContactsRequest) Offset(value int32) ListContactsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListContactsRequest) Limit(value int32) ListContactsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListContactsRequest) Q(value string) ListContactsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListContactsRequest) Total(value bool) ListContactsRequest {
	r.total = &value
	return r
}

// Execute sends ListContacts and answers the decoded ContactsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListContactsRequest) Execute() (*ContactsList, *http.Response, error) {
	return r.api.rtrListContactsExecute(r)
}

// ListContacts returns the request "List contacts": set what it takes, then send it with Execute.
//
// Used to list and search contacts.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name                   | Type                | Sortable |
//	| ---------------------- | ------------------- | -------- |
//	| addressLine            | List <String> |          |
//	| handle                 | String              | ✓        |
//	| organization           | String              | ✓        |
//	| name                   | String              | ✓        |
//	| postalCode             | String              | ✓        |
//	| city                   | String              | ✓        |
//	| state                  | String              | ✓        |
//	| country                | String              | ✓        |
//	| registries             | String              |          |
//	| email                  | String              | ✓        |
//	| voice                  | String              | ✓        |
//	| fax                    | String              | ✓        |
//	| brand                  | String              | ✓        |
//	| validation             | String              |          |
//	| createdDate            | Timestamp           | ✓        |
//	| updatedDate            | Timestamp           | ✓        |
//	| disclosedFields        | List <Enum>   |          |
//	| verificationClaims     | List <Enum>   |          |
//	| verificationSource     | String              |          |
//	| verificationDate       | Timestamp           |          |
//	| verificationMethod     | Enum                |          |
//	| verificationProof      | Enum                |          |
//	| verificationExternalId | String              |          |
//
// Filter takes the conditions built by the field handles of ContactFilter, this listing's typed
// filter, and Order the values of ContactOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/contacts/listContacts/
func (a *ContactsAPIService) ListContacts(ctx context.Context) ListContactsRequest {
	return ListContactsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListContactsTarget is where ListContacts goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrListContactsTarget(r ListContactsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListContactsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ContactsList, SparseExecute
// SparseContactsList.
func (a *ContactsAPIService) rtrListContactsRequest(r ListContactsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListContactsTarget(r)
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

func (a *ContactsAPIService) rtrListContactsExecute(r ListContactsRequest) (*ContactsList, *http.Response, error) {
	var localVarReturnValue *ContactsList
	localVarBody, localVarHTTPResponse, err := a.rtrListContactsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseContactsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListContactsRequest) SparseExecute(field ContactFieldValue, fields ...ContactFieldValue) (*SparseContactsList, *http.Response, error) {
	r.rtrFields = append([]ContactFieldValue{field}, fields...)
	return r.api.rtrListContactsSparseExecute(r)
}

func (a *ContactsAPIService) rtrListContactsSparseExecute(r ListContactsRequest) (*SparseContactsList, *http.Response, error) {
	var localVarReturnValue *SparseContactsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListContacts: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListContactsRequest(r)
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

// Count answers how many records ListContacts matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListContactsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListContacts: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListContacts: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListContactsRequest) Pages() iter.Seq2[*ContactsList, error] {
	return func(yield func(*ContactsList, error) bool) {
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

// Entities iterates every Contact of ListContacts, page by page as Pages reads
// them, and stops at the first error.
func (r ListContactsRequest) Entities() iter.Seq2[Contact, error] {
	return func(yield func(Contact, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Contact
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

// Export reads every record ListContacts matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListContactsRequest) Export(field ContactFieldValue, fields ...ContactFieldValue) iter.Seq2[SparseContact, error] {
	r.rtrFields = append([]ContactFieldValue{field}, fields...)
	return func(yield func(SparseContact, error) bool) {
		var none SparseContact
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListContacts: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListContactsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseContact
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListContacts matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListContactsRequest) ExportTo(sink io.Writer, fields ...ContactFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListContactsExport(r)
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

// rtrListContactsExport sends the export and hands back the answer, its body unread.
func (a *ContactsAPIService) rtrListContactsExport(r ListContactsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListContactsTarget(r)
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

// ListCountriesRequest is a ListCountries call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListCountriesRequest struct {
	ctx       context.Context
	api       *ContactsAPIService
	filter    []CountryCondition
	order     []Order[rtrCountryCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []CountryFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListCountries's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListCountriesRequest) Filter(conditions ...CountryCondition) ListCountriesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListCountries's documentation names.
func (r ListCountriesRequest) Order(order ...CountryOrderValue) ListCountriesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListCountriesRequest) Offset(value int32) ListCountriesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListCountriesRequest) Limit(value int32) ListCountriesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListCountriesRequest) Q(value string) ListCountriesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListCountriesRequest) Total(value bool) ListCountriesRequest {
	r.total = &value
	return r
}

// Execute sends ListCountries and answers the decoded CountriesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListCountriesRequest) Execute() (*CountriesList, *http.Response, error) {
	return r.api.rtrListCountriesExecute(r)
}

// ListCountries returns the request "List countries": set what it takes, then send it with Execute.
//
// Used to list and search countries.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name | Type   | Sortable |
//	| ---- | ------ | -------- |
//	| code | String | ✓        |
//	| name | String | ✓        |
//
// Filter takes the conditions built by the field handles of CountryFilter, this listing's typed
// filter, and Order the values of CountryOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/contacts/listCountries/
func (a *ContactsAPIService) ListCountries(ctx context.Context) ListCountriesRequest {
	return ListCountriesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListCountriesTarget is where ListCountries goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrListCountriesTarget(r ListCountriesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/countries"
	if err := rtrCheckPath("/countries", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListCountriesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes CountriesList, SparseExecute
// SparseCountriesList.
func (a *ContactsAPIService) rtrListCountriesRequest(r ListCountriesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListCountriesTarget(r)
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

func (a *ContactsAPIService) rtrListCountriesExecute(r ListCountriesRequest) (*CountriesList, *http.Response, error) {
	var localVarReturnValue *CountriesList
	localVarBody, localVarHTTPResponse, err := a.rtrListCountriesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseCountriesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListCountriesRequest) SparseExecute(field CountryFieldValue, fields ...CountryFieldValue) (*SparseCountriesList, *http.Response, error) {
	r.rtrFields = append([]CountryFieldValue{field}, fields...)
	return r.api.rtrListCountriesSparseExecute(r)
}

func (a *ContactsAPIService) rtrListCountriesSparseExecute(r ListCountriesRequest) (*SparseCountriesList, *http.Response, error) {
	var localVarReturnValue *SparseCountriesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListCountries: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListCountriesRequest(r)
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

// Count answers how many records ListCountries matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListCountriesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListCountries: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListCountries: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListCountriesRequest) Pages() iter.Seq2[*CountriesList, error] {
	return func(yield func(*CountriesList, error) bool) {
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

// Entities iterates every Country of ListCountries, page by page as Pages reads
// them, and stops at the first error.
func (r ListCountriesRequest) Entities() iter.Seq2[Country, error] {
	return func(yield func(Country, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Country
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

// Export reads every record ListCountries matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListCountriesRequest) Export(field CountryFieldValue, fields ...CountryFieldValue) iter.Seq2[SparseCountry, error] {
	r.rtrFields = append([]CountryFieldValue{field}, fields...)
	return func(yield func(SparseCountry, error) bool) {
		var none SparseCountry
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListCountries: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListCountriesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseCountry
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListCountries matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListCountriesRequest) ExportTo(sink io.Writer, fields ...CountryFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListCountriesExport(r)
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

// rtrListCountriesExport sends the export and hands back the answer, its body unread.
func (a *ContactsAPIService) rtrListCountriesExport(r ListCountriesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListCountriesTarget(r)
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

// ExecuteCached answers ListCountries from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListCountriesRequest) ExecuteCached() (*CountriesList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListCountries", rtrFilterKey(r.filter), rtrOrderKey(r.order), r.offset, r.limit, r.q, r.total)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached CountriesList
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

// ListValidationCategoriesRequest is a ListValidationCategories call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListValidationCategoriesRequest struct {
	ctx       context.Context
	api       *ContactsAPIService
	filter    []ValidationCategoryCondition
	order     []Order[rtrValidationCategoryCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []ValidationCategoryFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListValidationCategories's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListValidationCategoriesRequest) Filter(conditions ...ValidationCategoryCondition) ListValidationCategoriesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListValidationCategories's documentation names.
func (r ListValidationCategoriesRequest) Order(order ...ValidationCategoryOrderValue) ListValidationCategoriesRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListValidationCategoriesRequest) Offset(value int32) ListValidationCategoriesRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListValidationCategoriesRequest) Limit(value int32) ListValidationCategoriesRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListValidationCategoriesRequest) Q(value string) ListValidationCategoriesRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListValidationCategoriesRequest) Total(value bool) ListValidationCategoriesRequest {
	r.total = &value
	return r
}

// Execute sends ListValidationCategories and answers the decoded ValidationCategoriesList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListValidationCategoriesRequest) Execute() (*ValidationCategoriesList, *http.Response, error) {
	return r.api.rtrListValidationCategoriesExecute(r)
}

// ListValidationCategories returns the request "List validation categories": set what it takes, then send it with Execute.
//
// Used to list and search validation categories.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name | Type   | Sortable |
//	| ---- | ------ | -------- |
//	| name | String | ✓        |
//
// Filter takes the conditions built by the field handles of ValidationCategoryFilter, this listing's typed
// filter, and Order the values of ValidationCategoryOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/contacts/listValidationCategories/
func (a *ContactsAPIService) ListValidationCategories(ctx context.Context) ListValidationCategoriesRequest {
	return ListValidationCategoriesRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListValidationCategoriesTarget is where ListValidationCategories goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrListValidationCategoriesTarget(r ListValidationCategoriesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/validation/categories"
	if err := rtrCheckPath("/validation/categories", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListValidationCategoriesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes ValidationCategoriesList, SparseExecute
// SparseValidationCategoriesList.
func (a *ContactsAPIService) rtrListValidationCategoriesRequest(r ListValidationCategoriesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListValidationCategoriesTarget(r)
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

func (a *ContactsAPIService) rtrListValidationCategoriesExecute(r ListValidationCategoriesRequest) (*ValidationCategoriesList, *http.Response, error) {
	var localVarReturnValue *ValidationCategoriesList
	localVarBody, localVarHTTPResponse, err := a.rtrListValidationCategoriesRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseValidationCategoriesList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListValidationCategoriesRequest) SparseExecute(field ValidationCategoryFieldValue, fields ...ValidationCategoryFieldValue) (*SparseValidationCategoriesList, *http.Response, error) {
	r.rtrFields = append([]ValidationCategoryFieldValue{field}, fields...)
	return r.api.rtrListValidationCategoriesSparseExecute(r)
}

func (a *ContactsAPIService) rtrListValidationCategoriesSparseExecute(r ListValidationCategoriesRequest) (*SparseValidationCategoriesList, *http.Response, error) {
	var localVarReturnValue *SparseValidationCategoriesList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListValidationCategories: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListValidationCategoriesRequest(r)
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

// Count answers how many records ListValidationCategories matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListValidationCategoriesRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListValidationCategories: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListValidationCategories: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListValidationCategoriesRequest) Pages() iter.Seq2[*ValidationCategoriesList, error] {
	return func(yield func(*ValidationCategoriesList, error) bool) {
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

// Entities iterates every ValidationCategory of ListValidationCategories, page by page as Pages reads
// them, and stops at the first error.
func (r ListValidationCategoriesRequest) Entities() iter.Seq2[ValidationCategory, error] {
	return func(yield func(ValidationCategory, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none ValidationCategory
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

// Export reads every record ListValidationCategories matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListValidationCategoriesRequest) Export(field ValidationCategoryFieldValue, fields ...ValidationCategoryFieldValue) iter.Seq2[SparseValidationCategory, error] {
	r.rtrFields = append([]ValidationCategoryFieldValue{field}, fields...)
	return func(yield func(SparseValidationCategory, error) bool) {
		var none SparseValidationCategory
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListValidationCategories: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListValidationCategoriesExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseValidationCategory
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListValidationCategories matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListValidationCategoriesRequest) ExportTo(sink io.Writer, fields ...ValidationCategoryFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListValidationCategoriesExport(r)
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

// rtrListValidationCategoriesExport sends the export and hands back the answer, its body unread.
func (a *ContactsAPIService) rtrListValidationCategoriesExport(r ListValidationCategoriesRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListValidationCategoriesTarget(r)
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

// ExecuteCached answers ListValidationCategories from the client's cache while the answer is younger
// than 86400 seconds, and from the api otherwise, storing the answer. Plain Execute never
// touches the cache. The cache holds the serialized answer, so changing a returned model
// does not change what the next call answers. See WithCache and CacheProvider.
func (r ListValidationCategoriesRequest) ExecuteCached() (*ValidationCategoriesList, error) {
	a := r.api
	provider := a.client.cache
	if provider == nil {
		result, _, err := r.Execute()
		return result, err
	}
	key := rtrCacheKey(a.client.cfg.serverURL, a.client.customer, "ListValidationCategories", rtrFilterKey(r.filter), rtrOrderKey(r.order), r.offset, r.limit, r.q, r.total)
	hit, found, err := provider.Get(r.ctx, key)
	if err != nil {
		return nil, err
	}
	if found {
		var cached ValidationCategoriesList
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

// SplitContactRequest is a SplitContact call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type SplitContactRequest struct {
	ctx     context.Context
	api     *ContactsAPIService
	handle  string
	command *SplitContactCommand
}

// Execute sends SplitContact, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r SplitContactRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrSplitContactExecute(r)
}

// SplitContact returns the request "Split Contact"; send it with Execute.
//
// Used to split a contact in two separate contacts. Main purpose is to enable updates to a contact when a registry
// does not allow a specific update without having to update all domains using the contact. In this case the "split"
// can be used to separate the prohibiting registries to a new contact, enabling the existing contact to be updated.
//
// The new contact will have the same contact details and validations are copied. Additional properties will be moved
// to the new contact for the selected registries, others will stay at the old contact.
//
// All domains from the selected registries, using the old contact, will be updated to use the new contact. No actual
// change is made at the registry.
//
// This method can also be used to duplicate a contact while retaining its validations.
//
// API reference: https://realtimeregister.com/docs/api/contacts/splitContact/
func (a *ContactsAPIService) SplitContact(ctx context.Context, handle string, command *SplitContactCommand) SplitContactRequest {
	return SplitContactRequest{
		api:     a,
		ctx:     ctx,
		handle:  handle,
		command: command,
	}
}

// rtrSplitContactTarget is where SplitContact goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrSplitContactTarget(r SplitContactRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}/split"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}/split", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("SplitContact: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrSplitContactRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrSplitContactRequest(r SplitContactRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrSplitContactTarget(r)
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

func (a *ContactsAPIService) rtrSplitContactExecute(r SplitContactRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrSplitContactRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateContactRequest is a UpdateContact call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateContactRequest struct {
	ctx     context.Context
	api     *ContactsAPIService
	handle  string
	command *UpdateContactCommand
}

// Execute sends UpdateContact, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateContactRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateContactExecute(r)
}

// UpdateContact returns the request "Update Contact"; send it with Execute.
//
// Used to update a contact. Only specified fields are updated, to remove an optional field specify it as empty.
//
// API reference: https://realtimeregister.com/docs/api/contacts/updateContact/
func (a *ContactsAPIService) UpdateContact(ctx context.Context, handle string, command *UpdateContactCommand) UpdateContactRequest {
	return UpdateContactRequest{
		api:     a,
		ctx:     ctx,
		handle:  handle,
		command: command,
	}
}

// rtrUpdateContactTarget is where UpdateContact goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrUpdateContactTarget(r UpdateContactRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("UpdateContact: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateContactRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrUpdateContactRequest(r UpdateContactRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateContactTarget(r)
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

func (a *ContactsAPIService) rtrUpdateContactExecute(r UpdateContactRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateContactRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// UpdateContactRegistryPropertiesRequest is a UpdateContactRegistryProperties call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type UpdateContactRegistryPropertiesRequest struct {
	ctx      context.Context
	api      *ContactsAPIService
	handle   string
	registry string
	command  *UpdateContactRegistryPropertiesCommand
}

// Execute sends UpdateContactRegistryProperties, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r UpdateContactRegistryPropertiesRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrUpdateContactRegistryPropertiesExecute(r)
}

// UpdateContactRegistryProperties returns the request "Update contact registry properties"; send it with Execute.
//
// Used to update contact registry properties, available properties can be dynamically listed using the
// [tld info](/docs/api/providers/infoTld/) call. Also an overview is provided on the
// [properties overview](https://dm.realtimeregister.com/app/support/metadata#tab-contactProperties) page.
//
// API reference: https://realtimeregister.com/docs/api/contacts/updateContactRegistryProperties/
func (a *ContactsAPIService) UpdateContactRegistryProperties(ctx context.Context, handle string, registry string, command *UpdateContactRegistryPropertiesCommand) UpdateContactRegistryPropertiesRequest {
	return UpdateContactRegistryPropertiesRequest{
		api:      a,
		ctx:      ctx,
		handle:   handle,
		registry: registry,
		command:  command,
	}
}

// rtrUpdateContactRegistryPropertiesTarget is where UpdateContactRegistryProperties goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrUpdateContactRegistryPropertiesTarget(r UpdateContactRegistryPropertiesRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}/{registry}/update"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	localVarPath = strings.Replace(localVarPath, "{"+"registry"+"}", rtrPathSegment(parameterValueToString(r.registry, "registry")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}/{registry}/update", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("UpdateContactRegistryProperties: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrUpdateContactRegistryPropertiesRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrUpdateContactRegistryPropertiesRequest(r UpdateContactRegistryPropertiesRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrUpdateContactRegistryPropertiesTarget(r)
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

func (a *ContactsAPIService) rtrUpdateContactRegistryPropertiesExecute(r UpdateContactRegistryPropertiesRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrUpdateContactRegistryPropertiesRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}

// ValidateContactRequest is a ValidateContact call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ValidateContactRequest struct {
	ctx     context.Context
	api     *ContactsAPIService
	handle  string
	command *ValidateContactCommand
}

// Execute sends ValidateContact, a command that starts a process, and answers a
// ProcessResponse. ProcessID is the X-Process-Id that ties the notifications and
// GetProcess to this call; Async is true when the api answered 202: it accepted the
// command and a notification follows.
// The command answers without a body, so Result is always nil.
// The *http.Response is the raw answer, unchanged.
func (r ValidateContactRequest) Execute() (*ProcessResponse[struct{}], *http.Response, error) {
	return r.api.rtrValidateContactExecute(r)
}

// ValidateContact returns the request "Validate contact"; send it with Execute.
//
// Used to start preemptive validation of a contact or send a reminder for an active contact validation.
//
// API reference: https://realtimeregister.com/docs/api/contacts/validateContact/
func (a *ContactsAPIService) ValidateContact(ctx context.Context, handle string, command *ValidateContactCommand) ValidateContactRequest {
	return ValidateContactRequest{
		api:     a,
		ctx:     ctx,
		handle:  handle,
		command: command,
	}
}

// rtrValidateContactTarget is where ValidateContact goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *ContactsAPIService) rtrValidateContactTarget(r ValidateContactRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/contacts/{handle}/validate"
	localVarPath = strings.Replace(localVarPath, "{"+"handle"+"}", rtrPathSegment(parameterValueToString(r.handle, "handle")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/contacts/{handle}/validate", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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
		return "", nil, reportError("ValidateContact: command is required, and nil")
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrValidateContactRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *ContactsAPIService) rtrValidateContactRequest(r ValidateContactRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrValidateContactTarget(r)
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

func (a *ContactsAPIService) rtrValidateContactExecute(r ValidateContactRequest) (*ProcessResponse[struct{}], *http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrValidateContactRequest(r)
	if err != nil {
		return nil, localVarHTTPResponse, err
	}
	localVarReturnValue := &ProcessResponse[struct{}]{
		ProcessID: rtrProcessID(localVarHTTPResponse.Header),
		Async:     localVarHTTPResponse.StatusCode == http.StatusAccepted,
	}
	return localVarReturnValue, localVarHTTPResponse, nil
}
