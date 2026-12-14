# NetworkProxyProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Method** | Pointer to **string** | Proxy profile method. | [optional] [readonly] 
**Proxies** | Pointer to [**[]NetworkProxy**](NetworkProxy.md) |  | [optional] 

## Methods

### NewNetworkProxyProfile

`func NewNetworkProxyProfile() *NetworkProxyProfile`

NewNetworkProxyProfile instantiates a new NetworkProxyProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkProxyProfileWithDefaults

`func NewNetworkProxyProfileWithDefaults() *NetworkProxyProfile`

NewNetworkProxyProfileWithDefaults instantiates a new NetworkProxyProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMethod

`func (o *NetworkProxyProfile) GetMethod() string`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *NetworkProxyProfile) GetMethodOk() (*string, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *NetworkProxyProfile) SetMethod(v string)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *NetworkProxyProfile) HasMethod() bool`

HasMethod returns a boolean if a field has been set.


### GetProxies

`func (o *NetworkProxyProfile) GetProxies() []NetworkProxy`

GetProxies returns the Proxies field if non-nil, zero value otherwise.

### GetProxiesOk

`func (o *NetworkProxyProfile) GetProxiesOk() ([]NetworkProxy, bool)`

GetProxiesOk returns a tuple with the Proxies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxies

`func (o *NetworkProxyProfile) SetProxies(v []NetworkProxy)`

SetProxies sets Proxies field to given value.

### HasProxies

`func (o *NetworkProxyProfile) HasProxies() bool`

HasProxies returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


