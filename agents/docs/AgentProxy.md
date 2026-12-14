# AgentProxy

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | Account id that this proxy configuration belongs to | [optional] 
**AuthType** | Pointer to [**ProxyAuthType**](ProxyAuthType.md) |  | [optional] 
**BypassList** | Pointer to **[]string** | A list of hostnames, network prefixes, or wildcards used to determine which test targets should not be proxied. If all tests should be proxied, leave empty. | [optional] 
**LastModified** | Pointer to **time.Time** | Last modification timestamp of the proxy. Expressed in UTC (ISO date-time format). | [optional] 
**Location** | Pointer to **string** | The location of the proxy. If proxyType is &#x60;static&#x60; use the format &#x60;hostname:port&#x60;. If location is &#x60;pac&#x60;, then specify the URL where the PAC file can be obtained. | [optional] 
**IsLocalConfigured** | Pointer to **bool** | Set to &#x60;true&#x60; if this proxy configuration comes from the agent’s config file. Specify &#x60;false&#x60; if the proxy configuration was created in the ThousandEyes application. | [optional] 
**Name** | Pointer to **string** | Expression of agent notification rule. | [optional] 
**Password** | Pointer to **string** | Password for proxy authentication | [optional] 
**ProxyId** | Pointer to **string** | Agent proxy&#39;s unique ID. | [optional] 
**Type** | Pointer to [**ProxyType**](ProxyType.md) |  | [optional] 
**User** | Pointer to **string** | Username for proxy authentication. | [optional] 

## Methods

### NewAgentProxy

`func NewAgentProxy() *AgentProxy`

NewAgentProxy instantiates a new AgentProxy object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentProxyWithDefaults

`func NewAgentProxyWithDefaults() *AgentProxy`

NewAgentProxyWithDefaults instantiates a new AgentProxy object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *AgentProxy) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *AgentProxy) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *AgentProxy) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *AgentProxy) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetAuthType

`func (o *AgentProxy) GetAuthType() ProxyAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *AgentProxy) GetAuthTypeOk() (*ProxyAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *AgentProxy) SetAuthType(v ProxyAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *AgentProxy) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetBypassList

`func (o *AgentProxy) GetBypassList() []string`

GetBypassList returns the BypassList field if non-nil, zero value otherwise.

### GetBypassListOk

`func (o *AgentProxy) GetBypassListOk() ([]string, bool)`

GetBypassListOk returns a tuple with the BypassList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBypassList

`func (o *AgentProxy) SetBypassList(v []string)`

SetBypassList sets BypassList field to given value.

### HasBypassList

`func (o *AgentProxy) HasBypassList() bool`

HasBypassList returns a boolean if a field has been set.


### GetLastModified

`func (o *AgentProxy) GetLastModified() time.Time`

GetLastModified returns the LastModified field if non-nil, zero value otherwise.

### GetLastModifiedOk

`func (o *AgentProxy) GetLastModifiedOk() (*time.Time, bool)`

GetLastModifiedOk returns a tuple with the LastModified field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModified

`func (o *AgentProxy) SetLastModified(v time.Time)`

SetLastModified sets LastModified field to given value.

### HasLastModified

`func (o *AgentProxy) HasLastModified() bool`

HasLastModified returns a boolean if a field has been set.


### GetLocation

`func (o *AgentProxy) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *AgentProxy) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *AgentProxy) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *AgentProxy) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetIsLocalConfigured

`func (o *AgentProxy) GetIsLocalConfigured() bool`

GetIsLocalConfigured returns the IsLocalConfigured field if non-nil, zero value otherwise.

### GetIsLocalConfiguredOk

`func (o *AgentProxy) GetIsLocalConfiguredOk() (*bool, bool)`

GetIsLocalConfiguredOk returns a tuple with the IsLocalConfigured field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsLocalConfigured

`func (o *AgentProxy) SetIsLocalConfigured(v bool)`

SetIsLocalConfigured sets IsLocalConfigured field to given value.

### HasIsLocalConfigured

`func (o *AgentProxy) HasIsLocalConfigured() bool`

HasIsLocalConfigured returns a boolean if a field has been set.


### GetName

`func (o *AgentProxy) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AgentProxy) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AgentProxy) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AgentProxy) HasName() bool`

HasName returns a boolean if a field has been set.


### GetPassword

`func (o *AgentProxy) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *AgentProxy) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *AgentProxy) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *AgentProxy) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetProxyId

`func (o *AgentProxy) GetProxyId() string`

GetProxyId returns the ProxyId field if non-nil, zero value otherwise.

### GetProxyIdOk

`func (o *AgentProxy) GetProxyIdOk() (*string, bool)`

GetProxyIdOk returns a tuple with the ProxyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyId

`func (o *AgentProxy) SetProxyId(v string)`

SetProxyId sets ProxyId field to given value.

### HasProxyId

`func (o *AgentProxy) HasProxyId() bool`

HasProxyId returns a boolean if a field has been set.


### GetType

`func (o *AgentProxy) GetType() ProxyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AgentProxy) GetTypeOk() (*ProxyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AgentProxy) SetType(v ProxyType)`

SetType sets Type field to given value.

### HasType

`func (o *AgentProxy) HasType() bool`

HasType returns a boolean if a field has been set.


### GetUser

`func (o *AgentProxy) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *AgentProxy) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *AgentProxy) SetUser(v string)`

SetUser sets User field to given value.

### HasUser

`func (o *AgentProxy) HasUser() bool`

HasUser returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


