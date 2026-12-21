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

// NotificationsAPIService holds the operations of NotificationsAPI: each method returns a request,
// which Execute sends.
type NotificationsAPIService service

// AckNotificationRequest is a AckNotification call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type AckNotificationRequest struct {
	ctx context.Context
	api *NotificationsAPIService
	iD  int64
}

// Execute sends AckNotification. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r AckNotificationRequest) Execute() (*http.Response, error) {
	return r.api.rtrAckNotificationExecute(r)
}

// AckNotification returns the request "Acknowledge notification"; send it with Execute.
//
// Used to ack a single notification.
//
// API reference: https://realtimeregister.com/docs/api/notifications/ackNotification/
func (a *NotificationsAPIService) AckNotification(ctx context.Context, iD int64) AckNotificationRequest {
	return AckNotificationRequest{
		api: a,
		ctx: ctx,
		iD:  iD,
	}
}

// rtrAckNotificationTarget is where AckNotification goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *NotificationsAPIService) rtrAckNotificationTarget(r AckNotificationRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/notifications/{id}/ack"
	localVarPath = strings.Replace(localVarPath, "{"+"id"+"}", rtrPathSegment(parameterValueToString(r.iD, "iD")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/notifications/{id}/ack", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrAckNotificationRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes .
func (a *NotificationsAPIService) rtrAckNotificationRequest(r AckNotificationRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrAckNotificationTarget(r)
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

func (a *NotificationsAPIService) rtrAckNotificationExecute(r AckNotificationRequest) (*http.Response, error) {
	_, localVarHTTPResponse, err := a.rtrAckNotificationRequest(r)
	if err != nil {
		return localVarHTTPResponse, err
	}
	return localVarHTTPResponse, nil
}

// GetNotificationRequest is a GetNotification call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type GetNotificationRequest struct {
	ctx       context.Context
	api       *NotificationsAPIService
	iD        int64
	rtrFields []NotificationFieldValue
}

// Execute sends GetNotification and answers the decoded Notification. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r GetNotificationRequest) Execute() (*Notification, *http.Response, error) {
	return r.api.rtrGetNotificationExecute(r)
}

// GetNotification returns the request "Get notification"; send it with Execute.
//
// Used to retrieve a single notification.
//
// API reference: https://realtimeregister.com/docs/api/notifications/getNotification/
func (a *NotificationsAPIService) GetNotification(ctx context.Context, iD int64) GetNotificationRequest {
	return GetNotificationRequest{
		api: a,
		ctx: ctx,
		iD:  iD,
	}
}

// rtrGetNotificationTarget is where GetNotification goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *NotificationsAPIService) rtrGetNotificationTarget(r GetNotificationRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/notifications/{id}"
	localVarPath = strings.Replace(localVarPath, "{"+"id"+"}", rtrPathSegment(parameterValueToString(r.iD, "iD")), -1)
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/notifications/{id}", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	if names := rtrFieldsText(r.rtrFields); names != "" {
		localVarQueryParams.Add("fields", names)
	}
	return localVarPath, localVarQueryParams, nil
}

// rtrGetNotificationRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes Notification, SparseExecute
// SparseNotification.
func (a *NotificationsAPIService) rtrGetNotificationRequest(r GetNotificationRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrGetNotificationTarget(r)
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

func (a *NotificationsAPIService) rtrGetNotificationExecute(r GetNotificationRequest) (*Notification, *http.Response, error) {
	var localVarReturnValue *Notification
	localVarBody, localVarHTTPResponse, err := a.rtrGetNotificationRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseNotification: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r GetNotificationRequest) SparseExecute(field NotificationFieldValue, fields ...NotificationFieldValue) (*SparseNotification, *http.Response, error) {
	r.rtrFields = append([]NotificationFieldValue{field}, fields...)
	return r.api.rtrGetNotificationSparseExecute(r)
}

func (a *NotificationsAPIService) rtrGetNotificationSparseExecute(r GetNotificationRequest) (*SparseNotification, *http.Response, error) {
	var localVarReturnValue *SparseNotification
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("GetNotification: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrGetNotificationRequest(r)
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

// ListNotificationsRequest is a ListNotifications call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type ListNotificationsRequest struct {
	ctx       context.Context
	api       *NotificationsAPIService
	filter    []NotificationCondition
	order     []Order[rtrNotificationCondition]
	offset    *int32
	limit     *int32
	q         *string
	total     *bool
	rtrFields []NotificationFieldValue
}

// Filter adds conditions to the listing's filter, after any added before. Each
// is sent as its own query parameter, and conditions on the same field may repeat: the api
// ANDs them. Build them with the field handles of the listing's typed filter, which
// ListNotifications's documentation names. A condition refused
// when it was built (see Filter.Err) makes the terminal return its error without sending
// anything.
func (r ListNotificationsRequest) Filter(conditions ...NotificationCondition) ListNotificationsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.filter = append(r.filter[:len(r.filter):len(r.filter)], conditions...)
	return r
}

// Order adds to how the listing sorts, after any added before: by the first, then the
// next. Take the values from the listing's typed order, which ListNotifications's documentation names.
func (r ListNotificationsRequest) Order(order ...NotificationOrderValue) ListNotificationsRequest {
	// a fresh backing array: a builder is a value, and one derived from it must not see this
	r.order = append(r.order[:len(r.order):len(r.order)], order...)
	return r
}

// Offset sets offset: The offset to start at
func (r ListNotificationsRequest) Offset(value int32) ListNotificationsRequest {
	r.offset = &value
	return r
}

// Limit sets limit: The number of entities to request, defaults to 10. A count only query can be done with a limit of 0.
func (r ListNotificationsRequest) Limit(value int32) ListNotificationsRequest {
	r.limit = &value
	return r
}

// Q sets q: Generic search over all fields
func (r ListNotificationsRequest) Q(value string) ListNotificationsRequest {
	r.q = &value
	return r
}

// Total sets total: The default is to return a total count of all matched entities in the result, if this is not necessary it can be omitted with this flag. This will result in a speed improvement
func (r ListNotificationsRequest) Total(value bool) ListNotificationsRequest {
	r.total = &value
	return r
}

// Execute sends ListNotifications and answers the decoded NotificationsList, one page of it. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r ListNotificationsRequest) Execute() (*NotificationsList, *http.Response, error) {
	return r.api.rtrListNotificationsExecute(r)
}

// ListNotifications returns the request "List notifications": set what it takes, then send it with Execute.
//
// Used to list and search notifications.
//
// The request parameters are expected in the generic listing request format, available filter and order fields are
// listed below.
//
//	| Name             | Type      | Sortable |
//	| ---------------- | --------- | -------- |
//	| eventType        | String    | ✓        |
//	| notificationType | String    | ✓        |
//	| id               | Integer   | ✓        |
//	| process          | Integer   | ✓        |
//	| fireDate         | Timestamp | ✓        |
//	| readDate         | Timestamp | ✓        |
//	| acknowledgeDate  | Timestamp | ✓        |
//	| message          | String    | ✓        |
//	| reason           | String    | ✓        |
//	| isAsync          | Boolean   | ✓        |
//
// Filter takes the conditions built by the field handles of NotificationFilter, this listing's typed
// filter, and Order the values of NotificationOrder.
//
// Pages and Entities read every page, Export and ExportTo every record in one answer, and
// Count only how many there are.
//
// API reference: https://realtimeregister.com/docs/api/notifications/listNotifications/
func (a *NotificationsAPIService) ListNotifications(ctx context.Context) ListNotificationsRequest {
	return ListNotificationsRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrListNotificationsTarget is where ListNotifications goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *NotificationsAPIService) rtrListNotificationsTarget(r ListNotificationsRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/notifications"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/notifications", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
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

// rtrListNotificationsRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes NotificationsList, SparseExecute
// SparseNotificationsList.
func (a *NotificationsAPIService) rtrListNotificationsRequest(r ListNotificationsRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrListNotificationsTarget(r)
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

func (a *NotificationsAPIService) rtrListNotificationsExecute(r ListNotificationsRequest) (*NotificationsList, *http.Response, error) {
	var localVarReturnValue *NotificationsList
	localVarBody, localVarHTTPResponse, err := a.rtrListNotificationsRequest(r)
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

// SparseExecute reads only the fields named, and answers SparseNotificationsList: the
// same model with every property optional, because a selection is exactly the request
// that makes the unselected ones absent. The api adds the identifying fields.
func (r ListNotificationsRequest) SparseExecute(field NotificationFieldValue, fields ...NotificationFieldValue) (*SparseNotificationsList, *http.Response, error) {
	r.rtrFields = append([]NotificationFieldValue{field}, fields...)
	return r.api.rtrListNotificationsSparseExecute(r)
}

func (a *NotificationsAPIService) rtrListNotificationsSparseExecute(r ListNotificationsRequest) (*SparseNotificationsList, *http.Response, error) {
	var localVarReturnValue *SparseNotificationsList
	if rtrFieldsText(r.rtrFields) == "" {
		return localVarReturnValue, nil, reportError("ListNotifications: a sparse read requires a fields selection: name at least one field")
	}
	localVarBody, localVarHTTPResponse, err := a.rtrListNotificationsRequest(r)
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

// Count answers how many records ListNotifications matches, without reading any: the filter
// and the free-text query select them as they do on the listing, and the rest of the request
// is ignored. It asks with limit=0, which the api answers with the count alone.
func (r ListNotificationsRequest) Count() (int64, error) {
	limit := int32(0)
	r.limit = &limit
	r.order, r.offset, r.total, r.rtrFields = nil, nil, nil, nil
	listing, _, err := r.Execute()
	if err != nil {
		return 0, err
	}
	total := listing.GetPagination().Total
	if total == nil {
		return 0, &APIError{error: "ListNotifications: the api's answer to a count holds no total", statusCode: 200}
	}
	return *total, nil
}

// Pages iterates every page of ListNotifications: the listing model is the page. The request's
// offset is the starting point, its limit the page size. Only the first page asks for the
// count, which the iteration stops at; every later one goes out with total=false. It also
// stops on an empty page, a short one (measured against the limit the answer echoes), or an
// answer that carries no page size.
//
// The pages are independent requests, so records created, deleted or re-ordered meanwhile
// can come twice or not at all: when the result has to be complete, take Export.
func (r ListNotificationsRequest) Pages() iter.Seq2[*NotificationsList, error] {
	return func(yield func(*NotificationsList, error) bool) {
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

// Entities iterates every Notification of ListNotifications, page by page as Pages reads
// them, and stops at the first error.
func (r ListNotificationsRequest) Entities() iter.Seq2[Notification, error] {
	return func(yield func(Notification, error) bool) {
		for page, err := range r.Pages() {
			if err != nil {
				var none Notification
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

// Export reads every record ListNotifications matches in one answer, the fields named and the
// identifying ones, and iterates them as they arrive: the answer is never held whole. The
// filter, the order and the free-text query select them as they do on the listing; the
// offset, the limit and the count do not apply. One request, so nothing shifts between
// pages while it is read.
func (r ListNotificationsRequest) Export(field NotificationFieldValue, fields ...NotificationFieldValue) iter.Seq2[SparseNotification, error] {
	r.rtrFields = append([]NotificationFieldValue{field}, fields...)
	return func(yield func(SparseNotification, error) bool) {
		var none SparseNotification
		if rtrFieldsText(r.rtrFields) == "" {
			yield(none, reportError("ListNotifications: an export requires a fields selection: name at least one field"))
			return
		}
		resp, err := r.api.rtrListNotificationsExport(r)
		if err != nil {
			yield(none, err)
			return
		}
		defer resp.Body.Close()
		for element, err := range rtrEntities(resp.Body) {
			var entity SparseNotification
			if err == nil {
				err = rtrUnmarshal(element, &entity)
			}
			if !yield(entity, err) || err != nil {
				return
			}
		}
	}
}

// ExportTo copies every record ListNotifications matches into sink, as the api sends them: the
// same one request as Export, the answer unparsed, for putting an export on disk or through
// a pipe. Without fields the api sends the identifying ones. It returns the number of bytes
// written.
func (r ListNotificationsRequest) ExportTo(sink io.Writer, fields ...NotificationFieldValue) (int64, error) {
	r.rtrFields = fields
	resp, err := r.api.rtrListNotificationsExport(r)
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

// rtrListNotificationsExport sends the export and hands back the answer, its body unread.
func (a *NotificationsAPIService) rtrListNotificationsExport(r ListNotificationsRequest) (*http.Response, error) {
	// an export is every record in one answer: the page and the count do not apply
	r.offset, r.limit, r.total = nil, nil, nil
	localVarPath, localVarQueryParams, err := a.rtrListNotificationsTarget(r)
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

// PollNotificationRequest is a PollNotification call: its optional parameters are set with its
// methods, each returning a copy, and Execute sends it.
type PollNotificationRequest struct {
	ctx context.Context
	api *NotificationsAPIService
}

// Execute sends PollNotification and answers the decoded NotificationPoll. The *http.Response is the raw
// answer, its status and headers. An answer that is a failure is the error, an *APIError.
func (r PollNotificationRequest) Execute() (*NotificationPoll, *http.Response, error) {
	return r.api.rtrPollNotificationExecute(r)
}

// PollNotification returns the request "Poll notifications"; send it with Execute.
//
// Used to poll for notifications.
//
// API reference: https://realtimeregister.com/docs/api/notifications/pollNotification/
func (a *NotificationsAPIService) PollNotification(ctx context.Context) PollNotificationRequest {
	return PollNotificationRequest{
		api: a,
		ctx: ctx,
	}
}

// rtrPollNotificationTarget is where PollNotification goes: its path, filled in and checked, and its
// query, from what the request was given.
func (a *NotificationsAPIService) rtrPollNotificationTarget(r PollNotificationRequest) (string, url.Values, error) {
	localBasePath := a.client.cfg.serverURL

	localVarPath := localBasePath + "/customers/{customer}/notifications/poll"
	// the customer is client-level configuration, not an argument: the parameter was
	// lifted out of the request builder and the {customer} segment is filled in here
	if rtrCustomer, rtrErr := a.client.requireCustomer(); rtrErr != nil {
		return "", nil, rtrErr
	} else {
		localVarPath = strings.Replace(localVarPath, "{"+"customer"+"}", rtrPathSegment(rtrCustomer), -1)
	}
	if err := rtrCheckPath("/customers/{customer}/notifications/poll", strings.TrimPrefix(localVarPath, localBasePath)); err != nil {
		return "", nil, err
	}

	localVarQueryParams := url.Values{}
	return localVarPath, localVarQueryParams, nil
}

// rtrPollNotificationRequest performs the request and hands back the answer's bytes. It is
// everything the terminals share, so that what those bytes are decoded *into* stays the
// caller's choice: Execute decodes NotificationPoll.
func (a *NotificationsAPIService) rtrPollNotificationRequest(r PollNotificationRequest) ([]byte, *http.Response, error) {
	var localVarPostBody interface{}
	localVarPath, localVarQueryParams, err := a.rtrPollNotificationTarget(r)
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

func (a *NotificationsAPIService) rtrPollNotificationExecute(r PollNotificationRequest) (*NotificationPoll, *http.Response, error) {
	var localVarReturnValue *NotificationPoll
	localVarBody, localVarHTTPResponse, err := a.rtrPollNotificationRequest(r)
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
