# EndpointProxy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProxyId** | Pointer to **string** | Unique ID of the proxy setting. | [optional] [readonly] 
**Name** | Pointer to **string** | Proxy setting name. | [optional] [readonly] 
**Type** | Pointer to [**EndpointProxyType**](EndpointProxyType.md) |  | [optional] 
**Host** | Pointer to **NullableString** | Static proxy host name or IP address. | [optional] [readonly] 
**Port** | Pointer to **NullableInt32** | Static proxy port. | [optional] [readonly] 
**Pac** | Pointer to **NullableString** | PAC URL or PAC script location. | [optional] [readonly] 
**UserName** | Pointer to **NullableString** | Proxy authentication user name. | [optional] [readonly] 
**BypassList** | Pointer to **NullableString** | Comma-separated proxy bypass list. | [optional] [readonly] 
**AuthType** | Pointer to [**EndpointProxyAuthType**](EndpointProxyAuthType.md) |  | [optional] 
**AgentIds** | Pointer to **[]string** | Endpoint Agent IDs assigned to the proxy setting. | [optional] 
**TestIds** | Pointer to **[]string** | Endpoint scheduled test IDs assigned to the proxy setting. | [optional] 

## Methods

### NewEndpointProxy

`func NewEndpointProxy() *EndpointProxy`

NewEndpointProxy instantiates a new EndpointProxy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointProxyWithDefaults

`func NewEndpointProxyWithDefaults() *EndpointProxy`

NewEndpointProxyWithDefaults instantiates a new EndpointProxy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProxyId

`func (o *EndpointProxy) GetProxyId() string`

GetProxyId returns the ProxyId field if non-nil, zero value otherwise.

### GetProxyIdOk

`func (o *EndpointProxy) GetProxyIdOk() (*string, bool)`

GetProxyIdOk returns a tuple with the ProxyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyId

`func (o *EndpointProxy) SetProxyId(v string)`

SetProxyId sets ProxyId field to given value.

### HasProxyId

`func (o *EndpointProxy) HasProxyId() bool`

HasProxyId returns a boolean if a field has been set.


### GetName

`func (o *EndpointProxy) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EndpointProxy) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EndpointProxy) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EndpointProxy) HasName() bool`

HasName returns a boolean if a field has been set.


### GetType

`func (o *EndpointProxy) GetType() EndpointProxyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointProxy) GetTypeOk() (*EndpointProxyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointProxy) SetType(v EndpointProxyType)`

SetType sets Type field to given value.

### HasType

`func (o *EndpointProxy) HasType() bool`

HasType returns a boolean if a field has been set.


### GetHost

`func (o *EndpointProxy) GetHost() string`

GetHost returns the Host field if non-nil, zero value otherwise.

### GetHostOk

`func (o *EndpointProxy) GetHostOk() (*string, bool)`

GetHostOk returns a tuple with the Host field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHost

`func (o *EndpointProxy) SetHost(v string)`

SetHost sets Host field to given value.

### HasHost

`func (o *EndpointProxy) HasHost() bool`

HasHost returns a boolean if a field has been set.

### SetHostNil

`func (o *EndpointProxy) SetHostNil()`

SetHostNil sets the value for Host to be an explicit nil

### UnsetHost

`func (o *EndpointProxy) UnsetHost()`

UnsetHost ensures that no value is present for Host, not even an explicit nil

### GetPort

`func (o *EndpointProxy) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *EndpointProxy) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *EndpointProxy) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *EndpointProxy) HasPort() bool`

HasPort returns a boolean if a field has been set.

### SetPortNil

`func (o *EndpointProxy) SetPortNil()`

SetPortNil sets the value for Port to be an explicit nil

### UnsetPort

`func (o *EndpointProxy) UnsetPort()`

UnsetPort ensures that no value is present for Port, not even an explicit nil

### GetPac

`func (o *EndpointProxy) GetPac() string`

GetPac returns the Pac field if non-nil, zero value otherwise.

### GetPacOk

`func (o *EndpointProxy) GetPacOk() (*string, bool)`

GetPacOk returns a tuple with the Pac field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPac

`func (o *EndpointProxy) SetPac(v string)`

SetPac sets Pac field to given value.

### HasPac

`func (o *EndpointProxy) HasPac() bool`

HasPac returns a boolean if a field has been set.

### SetPacNil

`func (o *EndpointProxy) SetPacNil()`

SetPacNil sets the value for Pac to be an explicit nil

### UnsetPac

`func (o *EndpointProxy) UnsetPac()`

UnsetPac ensures that no value is present for Pac, not even an explicit nil

### GetUserName

`func (o *EndpointProxy) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *EndpointProxy) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *EndpointProxy) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *EndpointProxy) HasUserName() bool`

HasUserName returns a boolean if a field has been set.

### SetUserNameNil

`func (o *EndpointProxy) SetUserNameNil()`

SetUserNameNil sets the value for UserName to be an explicit nil

### UnsetUserName

`func (o *EndpointProxy) UnsetUserName()`

UnsetUserName ensures that no value is present for UserName, not even an explicit nil

### GetBypassList

`func (o *EndpointProxy) GetBypassList() string`

GetBypassList returns the BypassList field if non-nil, zero value otherwise.

### GetBypassListOk

`func (o *EndpointProxy) GetBypassListOk() (*string, bool)`

GetBypassListOk returns a tuple with the BypassList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBypassList

`func (o *EndpointProxy) SetBypassList(v string)`

SetBypassList sets BypassList field to given value.

### HasBypassList

`func (o *EndpointProxy) HasBypassList() bool`

HasBypassList returns a boolean if a field has been set.

### SetBypassListNil

`func (o *EndpointProxy) SetBypassListNil()`

SetBypassListNil sets the value for BypassList to be an explicit nil

### UnsetBypassList

`func (o *EndpointProxy) UnsetBypassList()`

UnsetBypassList ensures that no value is present for BypassList, not even an explicit nil

### GetAuthType

`func (o *EndpointProxy) GetAuthType() EndpointProxyAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *EndpointProxy) GetAuthTypeOk() (*EndpointProxyAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *EndpointProxy) SetAuthType(v EndpointProxyAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *EndpointProxy) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetAgentIds

`func (o *EndpointProxy) GetAgentIds() []string`

GetAgentIds returns the AgentIds field if non-nil, zero value otherwise.

### GetAgentIdsOk

`func (o *EndpointProxy) GetAgentIdsOk() ([]string, bool)`

GetAgentIdsOk returns a tuple with the AgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentIds

`func (o *EndpointProxy) SetAgentIds(v []string)`

SetAgentIds sets AgentIds field to given value.

### HasAgentIds

`func (o *EndpointProxy) HasAgentIds() bool`

HasAgentIds returns a boolean if a field has been set.


### GetTestIds

`func (o *EndpointProxy) GetTestIds() []string`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *EndpointProxy) GetTestIdsOk() ([]string, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *EndpointProxy) SetTestIds(v []string)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *EndpointProxy) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


