# EndpointProxiesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Proxies** | [**[]EndpointProxy**](EndpointProxy.md) | Proxy settings configured for endpoint agents. | 

## Methods

### NewEndpointProxiesResponse

`func NewEndpointProxiesResponse(proxies []EndpointProxy) *EndpointProxiesResponse`

NewEndpointProxiesResponse instantiates a new EndpointProxiesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointProxiesResponseWithDefaults

`func NewEndpointProxiesResponseWithDefaults() *EndpointProxiesResponse`

NewEndpointProxiesResponseWithDefaults instantiates a new EndpointProxiesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProxies

`func (o *EndpointProxiesResponse) GetProxies() []EndpointProxy`

GetProxies returns the Proxies field if non-nil, zero value otherwise.

### GetProxiesOk

`func (o *EndpointProxiesResponse) GetProxiesOk() ([]EndpointProxy, bool)`

GetProxiesOk returns a tuple with the Proxies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxies

`func (o *EndpointProxiesResponse) SetProxies(v []EndpointProxy)`

SetProxies sets Proxies field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


