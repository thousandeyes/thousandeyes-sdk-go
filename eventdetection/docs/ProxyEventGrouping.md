# ProxyEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Proxy** | Pointer to **string** | Proxy name or IP (for proxy events). | [optional] [readonly] 

## Methods

### NewProxyEventGrouping

`func NewProxyEventGrouping() *ProxyEventGrouping`

NewProxyEventGrouping instantiates a new ProxyEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProxyEventGroupingWithDefaults

`func NewProxyEventGroupingWithDefaults() *ProxyEventGrouping`

NewProxyEventGroupingWithDefaults instantiates a new ProxyEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProxy

`func (o *ProxyEventGrouping) GetProxy() string`

GetProxy returns the Proxy field if non-nil, zero value otherwise.

### GetProxyOk

`func (o *ProxyEventGrouping) GetProxyOk() (*string, bool)`

GetProxyOk returns a tuple with the Proxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxy

`func (o *ProxyEventGrouping) SetProxy(v string)`

SetProxy sets Proxy field to given value.

### HasProxy

`func (o *ProxyEventGrouping) HasProxy() bool`

HasProxy returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


