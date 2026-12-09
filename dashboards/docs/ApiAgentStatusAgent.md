# ApiAgentStatusAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | Identifier of the agent. | [optional] 
**Status** | Pointer to [**EnterpriseAgentState**](EnterpriseAgentState.md) |  | [optional] 
**IpInfo** | Pointer to [**ApiAgentStatusIpInfo**](ApiAgentStatusIpInfo.md) |  | [optional] 
**AgentName** | Pointer to **string** | Name of the agent | [optional] 
**Location** | Pointer to [**ApiAgentLocation**](ApiAgentLocation.md) |  | [optional] 

## Methods

### NewApiAgentStatusAgent

`func NewApiAgentStatusAgent() *ApiAgentStatusAgent`

NewApiAgentStatusAgent instantiates a new ApiAgentStatusAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiAgentStatusAgentWithDefaults

`func NewApiAgentStatusAgentWithDefaults() *ApiAgentStatusAgent`

NewApiAgentStatusAgentWithDefaults instantiates a new ApiAgentStatusAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *ApiAgentStatusAgent) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *ApiAgentStatusAgent) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *ApiAgentStatusAgent) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *ApiAgentStatusAgent) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetStatus

`func (o *ApiAgentStatusAgent) GetStatus() EnterpriseAgentState`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ApiAgentStatusAgent) GetStatusOk() (*EnterpriseAgentState, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ApiAgentStatusAgent) SetStatus(v EnterpriseAgentState)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ApiAgentStatusAgent) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetIpInfo

`func (o *ApiAgentStatusAgent) GetIpInfo() ApiAgentStatusIpInfo`

GetIpInfo returns the IpInfo field if non-nil, zero value otherwise.

### GetIpInfoOk

`func (o *ApiAgentStatusAgent) GetIpInfoOk() (*ApiAgentStatusIpInfo, bool)`

GetIpInfoOk returns a tuple with the IpInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpInfo

`func (o *ApiAgentStatusAgent) SetIpInfo(v ApiAgentStatusIpInfo)`

SetIpInfo sets IpInfo field to given value.

### HasIpInfo

`func (o *ApiAgentStatusAgent) HasIpInfo() bool`

HasIpInfo returns a boolean if a field has been set.


### GetAgentName

`func (o *ApiAgentStatusAgent) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *ApiAgentStatusAgent) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *ApiAgentStatusAgent) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *ApiAgentStatusAgent) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetLocation

`func (o *ApiAgentStatusAgent) GetLocation() ApiAgentLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ApiAgentStatusAgent) GetLocationOk() (*ApiAgentLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ApiAgentStatusAgent) SetLocation(v ApiAgentLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ApiAgentStatusAgent) HasLocation() bool`

HasLocation returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


