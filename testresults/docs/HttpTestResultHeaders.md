# HttpTestResultHeaders

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequestHeaders** | Pointer to **string** | Crlf-delimited list of request headers in header: value format | [optional] 
**ResponseHeaders** | Pointer to **string** | crlf-delimited list of response headers in header: value format | [optional] 

## Methods

### NewHttpTestResultHeaders

`func NewHttpTestResultHeaders() *HttpTestResultHeaders`

NewHttpTestResultHeaders instantiates a new HttpTestResultHeaders object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpTestResultHeadersWithDefaults

`func NewHttpTestResultHeadersWithDefaults() *HttpTestResultHeaders`

NewHttpTestResultHeadersWithDefaults instantiates a new HttpTestResultHeaders object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequestHeaders

`func (o *HttpTestResultHeaders) GetRequestHeaders() string`

GetRequestHeaders returns the RequestHeaders field if non-nil, zero value otherwise.

### GetRequestHeadersOk

`func (o *HttpTestResultHeaders) GetRequestHeadersOk() (*string, bool)`

GetRequestHeadersOk returns a tuple with the RequestHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestHeaders

`func (o *HttpTestResultHeaders) SetRequestHeaders(v string)`

SetRequestHeaders sets RequestHeaders field to given value.

### HasRequestHeaders

`func (o *HttpTestResultHeaders) HasRequestHeaders() bool`

HasRequestHeaders returns a boolean if a field has been set.


### GetResponseHeaders

`func (o *HttpTestResultHeaders) GetResponseHeaders() string`

GetResponseHeaders returns the ResponseHeaders field if non-nil, zero value otherwise.

### GetResponseHeadersOk

`func (o *HttpTestResultHeaders) GetResponseHeadersOk() (*string, bool)`

GetResponseHeadersOk returns a tuple with the ResponseHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseHeaders

`func (o *HttpTestResultHeaders) SetResponseHeaders(v string)`

SetResponseHeaders sets ResponseHeaders field to given value.

### HasResponseHeaders

`func (o *HttpTestResultHeaders) HasResponseHeaders() bool`

HasResponseHeaders returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


