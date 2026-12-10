# NetworkProxy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Bypass** | Pointer to **string** | Proxy bypass expression. | [optional] [readonly] 
**Proxy** | Pointer to **string** | Proxy mode. | [optional] [readonly] 

## Methods

### NewNetworkProxy

`func NewNetworkProxy() *NetworkProxy`

NewNetworkProxy instantiates a new NetworkProxy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkProxyWithDefaults

`func NewNetworkProxyWithDefaults() *NetworkProxy`

NewNetworkProxyWithDefaults instantiates a new NetworkProxy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBypass

`func (o *NetworkProxy) GetBypass() string`

GetBypass returns the Bypass field if non-nil, zero value otherwise.

### GetBypassOk

`func (o *NetworkProxy) GetBypassOk() (*string, bool)`

GetBypassOk returns a tuple with the Bypass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBypass

`func (o *NetworkProxy) SetBypass(v string)`

SetBypass sets Bypass field to given value.

### HasBypass

`func (o *NetworkProxy) HasBypass() bool`

HasBypass returns a boolean if a field has been set.


### GetProxy

`func (o *NetworkProxy) GetProxy() string`

GetProxy returns the Proxy field if non-nil, zero value otherwise.

### GetProxyOk

`func (o *NetworkProxy) GetProxyOk() (*string, bool)`

GetProxyOk returns a tuple with the Proxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxy

`func (o *NetworkProxy) SetProxy(v string)`

SetProxy sets Proxy field to given value.

### HasProxy

`func (o *NetworkProxy) HasProxy() bool`

HasProxy returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


