# ApiRequestHeader

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Key** | Pointer to **string** | Request header key. | [optional] 
**Value** | Pointer to **string** | Request header value. Supports variables &#x60;{{variableName}}&#x60;. | [optional] 

## Methods

### NewApiRequestHeader

`func NewApiRequestHeader() *ApiRequestHeader`

NewApiRequestHeader instantiates a new ApiRequestHeader object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiRequestHeaderWithDefaults

`func NewApiRequestHeaderWithDefaults() *ApiRequestHeader`

NewApiRequestHeaderWithDefaults instantiates a new ApiRequestHeader object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetKey

`func (o *ApiRequestHeader) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *ApiRequestHeader) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *ApiRequestHeader) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *ApiRequestHeader) HasKey() bool`

HasKey returns a boolean if a field has been set.


### GetValue

`func (o *ApiRequestHeader) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApiRequestHeader) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApiRequestHeader) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApiRequestHeader) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


