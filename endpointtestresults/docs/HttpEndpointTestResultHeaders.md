# HttpEndpointTestResultHeaders

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RequestHeaders** | Pointer to **string** | CRLF-delimited list of request headers in &#x60;header: value&#x60; format. | [optional] [readonly] 
**ResponseHeaders** | Pointer to **string** | CRLF-delimited list of response headers in &#x60;header: value&#x60; format. | [optional] [readonly] 

## Methods

### NewHttpEndpointTestResultHeaders

`func NewHttpEndpointTestResultHeaders() *HttpEndpointTestResultHeaders`

NewHttpEndpointTestResultHeaders instantiates a new HttpEndpointTestResultHeaders object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpEndpointTestResultHeadersWithDefaults

`func NewHttpEndpointTestResultHeadersWithDefaults() *HttpEndpointTestResultHeaders`

NewHttpEndpointTestResultHeadersWithDefaults instantiates a new HttpEndpointTestResultHeaders object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRequestHeaders

`func (o *HttpEndpointTestResultHeaders) GetRequestHeaders() string`

GetRequestHeaders returns the RequestHeaders field if non-nil, zero value otherwise.

### GetRequestHeadersOk

`func (o *HttpEndpointTestResultHeaders) GetRequestHeadersOk() (*string, bool)`

GetRequestHeadersOk returns a tuple with the RequestHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestHeaders

`func (o *HttpEndpointTestResultHeaders) SetRequestHeaders(v string)`

SetRequestHeaders sets RequestHeaders field to given value.

### HasRequestHeaders

`func (o *HttpEndpointTestResultHeaders) HasRequestHeaders() bool`

HasRequestHeaders returns a boolean if a field has been set.


### GetResponseHeaders

`func (o *HttpEndpointTestResultHeaders) GetResponseHeaders() string`

GetResponseHeaders returns the ResponseHeaders field if non-nil, zero value otherwise.

### GetResponseHeadersOk

`func (o *HttpEndpointTestResultHeaders) GetResponseHeadersOk() (*string, bool)`

GetResponseHeadersOk returns a tuple with the ResponseHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseHeaders

`func (o *HttpEndpointTestResultHeaders) SetResponseHeaders(v string)`

SetResponseHeaders sets ResponseHeaders field to given value.

### HasResponseHeaders

`func (o *HttpEndpointTestResultHeaders) HasResponseHeaders() bool`

HasResponseHeaders returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


