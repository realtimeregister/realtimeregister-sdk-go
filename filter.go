// Code generated from the Realtime Register API description. DO NOT EDIT.

package realtimeregister

import (
	"errors"
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Filter is one condition of a listing's filter: a field, an operator and a value, sent
// as one query parameter - `field=value` for eq, `field:operator=value` otherwise. L is the
// listing it was built for, so a condition fits that listing's request builder and no other
// (each listing names its own, DomainCondition for ListDomains). A builder takes any number
// of them, and conditions on the same field may repeat: the api ANDs them, so
//
//	api.DomainsAPI.ListDomains(ctx).Filter(
//		DomainFilter.DomainName.NotLike("a%"),
//		DomainFilter.DomainName.NotLike("b%"),
//	)
//
// asks for the domains whose name starts with neither. Build one with a field handle of the
// listing's typed filter (DomainFilter for ListDomains): one per field it documents, and
// Field for a name only known as text. A Filter is immutable.
//
// A condition the api could not carry - an empty IsIn list, an IsIn value with a comma, a
// field name Field cannot send - is refused when it is built: Err says why, and a
// listing given it returns that error from its terminal (Execute, Pages, ExportTo, ...)
// without sending anything.
type Filter[L any] struct {
	key   string
	value string
	err   error
}

// Err is why the condition was refused when it was built, nil for one the api can carry.
func (f Filter[L]) Err() error {
	if f.err == nil && f.key == "" {
		return errors.New("an empty Filter: build a condition with a field handle, such as DomainFilter.DomainName.Eq or DomainFilter.Field")
	}
	return f.err
}

// rtrAddFilter puts each condition on the query as its own parameter, in the order given;
// a condition refused when it was built stops the request before anything is sent.
func rtrAddFilter[L any](query url.Values, conditions []Filter[L]) error {
	for _, condition := range conditions {
		if err := condition.Err(); err != nil {
			return err
		}
		query.Add(condition.key, condition.value)
	}
	return nil
}

// rtrFilterKey spells conditions for a cache key: each one as its query pair, in order.
func rtrFilterKey[L any](conditions []Filter[L]) string {
	pairs := make([]string, 0, len(conditions))
	for _, condition := range conditions {
		pairs = append(pairs, url.QueryEscape(condition.key)+"="+url.QueryEscape(condition.value))
	}
	return strings.Join(pairs, "&")
}

func rtrCondition[L any](field string, err error, operator string, value string) Filter[L] {
	if err != nil {
		return Filter[L]{err: err}
	}
	key := field
	if operator != "eq" {
		key += ":" + operator
	}
	return Filter[L]{key: key, value: value}
}

// rtrListCondition is in and not_in: the values joined with commas into one value, which is
// how the api splits it - so it refuses no values at all, and a value with a comma in it.
func rtrListCondition[L any, T any](field string, err error, operator string, values []T, format func(T) string) Filter[L] {
	if err != nil {
		return Filter[L]{err: err}
	}
	if len(values) == 0 {
		return Filter[L]{err: fmt.Errorf("filter %s:%s: an empty list of values; give at least one", field, operator)}
	}
	formatted := make([]string, len(values))
	for index, value := range values {
		formatted[index] = format(value)
		if strings.Contains(formatted[index], ",") {
			return Filter[L]{err: fmt.Errorf("filter %s:%s: the value %q contains a comma, and the api splits the list on commas", field, operator, formatted[index])}
		}
	}
	return rtrCondition[L](field, nil, operator, strings.Join(formatted, ","))
}

func rtrNullCondition[L any](field string, err error, operator string) Filter[L] {
	// the api ignores the value of null and not_null; true keeps the key from going out bare
	return rtrCondition[L](field, err, operator, "true")
}

var rtrFilterFieldName = regexp.MustCompile(`^[a-zA-Z]+$`)

// rtrFilterField is a listing's Field: a TextField over strings, so a number, a boolean or a
// timestamp goes in as the text the api expects (`12`, `true`, `2026-01-02T03:04:05Z`). The
// api takes a field name of ASCII letters only; any other name is refused, and so is every
// condition built from it (see Filter.Err).
func rtrFilterField[L any](name string) TextField[L] {
	if !rtrFilterFieldName.MatchString(name) {
		return TextField[L]{field: name, err: fmt.Errorf("filter field %q: a field name is ASCII letters only (^[a-zA-Z]+$)", name)}
	}
	return TextField[L]{field: name}
}

// TextField is the field handle of a text field: every operator, over strings.
type TextField[L any] struct {
	field string
	err   error
}

func (f TextField[L]) Eq(value string) Filter[L] { return rtrCondition[L](f.field, f.err, "eq", value) }
func (f TextField[L]) Ne(value string) Filter[L] { return rtrCondition[L](f.field, f.err, "ne", value) }
func (f TextField[L]) Like(pattern string) Filter[L] {
	return rtrCondition[L](f.field, f.err, "like", pattern)
}
func (f TextField[L]) NotLike(pattern string) Filter[L] {
	return rtrCondition[L](f.field, f.err, "not_like", pattern)
}
func (f TextField[L]) Gt(value string) Filter[L] { return rtrCondition[L](f.field, f.err, "gt", value) }
func (f TextField[L]) Lt(value string) Filter[L] { return rtrCondition[L](f.field, f.err, "lt", value) }
func (f TextField[L]) Gte(value string) Filter[L] {
	return rtrCondition[L](f.field, f.err, "gte", value)
}
func (f TextField[L]) Lte(value string) Filter[L] {
	return rtrCondition[L](f.field, f.err, "lte", value)
}
func (f TextField[L]) IsIn(values ...string) Filter[L] {
	return rtrListCondition[L](f.field, f.err, "in", values, rtrText)
}
func (f TextField[L]) NotIn(values ...string) Filter[L] {
	return rtrListCondition[L](f.field, f.err, "not_in", values, rtrText)
}
func (f TextField[L]) IsNull() Filter[L]  { return rtrNullCondition[L](f.field, f.err, "null") }
func (f TextField[L]) NotNull() Filter[L] { return rtrNullCondition[L](f.field, f.err, "not_null") }

func rtrText(value string) string { return value }

// FilterNumber is what a NumberField compares: any integer or floating point type.
type FilterNumber interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// NumberField is the field handle of a number field, over the field's go type: sent as its
// decimal text.
type NumberField[T FilterNumber, L any] struct {
	field string
}

func (f NumberField[T, L]) Eq(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "eq", rtrNumber(value))
}
func (f NumberField[T, L]) Ne(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "ne", rtrNumber(value))
}
func (f NumberField[T, L]) Gt(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "gt", rtrNumber(value))
}
func (f NumberField[T, L]) Lt(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "lt", rtrNumber(value))
}
func (f NumberField[T, L]) Gte(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "gte", rtrNumber(value))
}
func (f NumberField[T, L]) Lte(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "lte", rtrNumber(value))
}
func (f NumberField[T, L]) IsIn(values ...T) Filter[L] {
	return rtrListCondition[L](f.field, nil, "in", values, rtrNumber[T])
}
func (f NumberField[T, L]) NotIn(values ...T) Filter[L] {
	return rtrListCondition[L](f.field, nil, "not_in", values, rtrNumber[T])
}
func (f NumberField[T, L]) IsNull() Filter[L]  { return rtrNullCondition[L](f.field, nil, "null") }
func (f NumberField[T, L]) NotNull() Filter[L] { return rtrNullCondition[L](f.field, nil, "not_null") }

func rtrNumber[T FilterNumber](value T) string {
	number := reflect.ValueOf(value)
	switch number.Kind() {
	case reflect.Float32:
		return strconv.FormatFloat(number.Float(), 'f', -1, 32)
	case reflect.Float64:
		return strconv.FormatFloat(number.Float(), 'f', -1, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(number.Uint(), 10)
	default:
		return strconv.FormatInt(number.Int(), 10)
	}
}

// TimeField is the field handle of a timestamp field: sent in UTC with a Z, to the second,
// with milliseconds only when there are any (2026-01-02T03:04:05Z, 2025-01-02T00:00:00.123Z).
// A time in another zone is converted; digits below the millisecond are dropped.
type TimeField[L any] struct {
	field string
}

func (f TimeField[L]) Eq(value time.Time) Filter[L] {
	return rtrCondition[L](f.field, nil, "eq", rtrTime(value))
}
func (f TimeField[L]) Gt(value time.Time) Filter[L] {
	return rtrCondition[L](f.field, nil, "gt", rtrTime(value))
}
func (f TimeField[L]) Lt(value time.Time) Filter[L] {
	return rtrCondition[L](f.field, nil, "lt", rtrTime(value))
}
func (f TimeField[L]) Gte(value time.Time) Filter[L] {
	return rtrCondition[L](f.field, nil, "gte", rtrTime(value))
}
func (f TimeField[L]) Lte(value time.Time) Filter[L] {
	return rtrCondition[L](f.field, nil, "lte", rtrTime(value))
}
func (f TimeField[L]) IsNull() Filter[L]  { return rtrNullCondition[L](f.field, nil, "null") }
func (f TimeField[L]) NotNull() Filter[L] { return rtrNullCondition[L](f.field, nil, "not_null") }

func rtrTime(value time.Time) string {
	value = value.UTC().Truncate(time.Millisecond)
	if value.Nanosecond() == 0 {
		return value.Format("2006-01-02T15:04:05Z")
	}
	return value.Format("2006-01-02T15:04:05.000Z")
}

// BooleanField is the field handle of a boolean field: sent as true or false.
type BooleanField[L any] struct {
	field string
}

func (f BooleanField[L]) Eq(value bool) Filter[L] {
	return rtrCondition[L](f.field, nil, "eq", strconv.FormatBool(value))
}
func (f BooleanField[L]) Ne(value bool) Filter[L] {
	return rtrCondition[L](f.field, nil, "ne", strconv.FormatBool(value))
}
func (f BooleanField[L]) IsNull() Filter[L]  { return rtrNullCondition[L](f.field, nil, "null") }
func (f BooleanField[L]) NotNull() Filter[L] { return rtrNullCondition[L](f.field, nil, "not_null") }

// EnumField is the field handle of an enum field, over the field's enum type (string for
// the few fields whose values have no type of their own): sent as the enum's wire value.
// Like and NotLike take a pattern rather than a value.
type EnumField[T ~string, L any] struct {
	field string
}

func (f EnumField[T, L]) Eq(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "eq", string(value))
}
func (f EnumField[T, L]) Ne(value T) Filter[L] {
	return rtrCondition[L](f.field, nil, "ne", string(value))
}
func (f EnumField[T, L]) Like(pattern string) Filter[L] {
	return rtrCondition[L](f.field, nil, "like", pattern)
}
func (f EnumField[T, L]) NotLike(pattern string) Filter[L] {
	return rtrCondition[L](f.field, nil, "not_like", pattern)
}
func (f EnumField[T, L]) IsIn(values ...T) Filter[L] {
	return rtrListCondition[L](f.field, nil, "in", values, rtrEnum[T])
}
func (f EnumField[T, L]) NotIn(values ...T) Filter[L] {
	return rtrListCondition[L](f.field, nil, "not_in", values, rtrEnum[T])
}
func (f EnumField[T, L]) IsNull() Filter[L]  { return rtrNullCondition[L](f.field, nil, "null") }
func (f EnumField[T, L]) NotNull() Filter[L] { return rtrNullCondition[L](f.field, nil, "not_null") }

func rtrEnum[T ~string](value T) string { return string(value) }

// Order is one value a listing sorts on: a field, ascending or descending. L is the listing,
// as for Filter. The listing's typed order holds the values it documents (DomainOrder for
// ListDomains), and its FromText a value only known as text. A request builder takes any number:
// the api sorts by the first, then the next.
type Order[L any] struct {
	value string
}

func rtrOrderText[L any](text string) Order[L] { return Order[L]{value: text} }

// rtrAddOrder puts the values on the query, comma separated, the form the api documents.
func rtrAddOrder[L any](query url.Values, order []Order[L]) error {
	if len(order) == 0 {
		return nil
	}
	values := make([]string, len(order))
	for index, sort := range order {
		if sort.value == "" {
			return errors.New("an empty Order: take one from the listing's typed order, such as DomainOrder.DomainName")
		}
		values[index] = sort.value
	}
	query.Set("order", strings.Join(values, ","))
	return nil
}

// rtrOrderKey spells an order for a cache key.
func rtrOrderKey[L any](order []Order[L]) string {
	values := make([]string, len(order))
	for index, sort := range order {
		values[index] = sort.value
	}
	return strings.Join(values, ",")
}

// Field is one name of a `fields` selection. L is what can be selected from: an entity's typed
// fields hold the names it documents (DomainFields for a domain, FromText for one only known as
// text), so another's does not compile.
type Field[L any] struct {
	value string
}

func rtrFieldText[L any](text string) Field[L] { return Field[L]{value: text} }

// rtrFieldsText spells a selection for the query: comma separated, the empty values dropped, and
// empty when there is nothing to select.
func rtrFieldsText[L any](fields []Field[L]) string {
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		if field.value != "" {
			names = append(names, field.value)
		}
	}
	return strings.Join(names, ",")
}
