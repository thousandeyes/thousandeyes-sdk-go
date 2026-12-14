# EndpointNetworkTestUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**IsEnabled** | Pointer to **bool** | Indicates if test is enabled. | [optional] [default to true]
**TcpProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**AgentSelectorType** | Pointer to [**EndpointTestPatchAgentSelectorType**](EndpointTestPatchAgentSelectorType.md) |  | [optional] 
**Agents** | Pointer to **[]string** | Replacement agent UUIDs. Only valid for specific-agents. | [optional] 
**TagIds** | Pointer to **[]string** | Replacement tag IDs, resolved in the caller&#39;s account group. Only valid for agent-tags, or an existing tag selector when the type is omitted. | [optional] 
**MaxMachines** | Pointer to **NullableInt32** | Maximum number of agents executing the test, subject to the account&#39;s scheduled or dynamic test limit. | [optional] 
**Port** | Pointer to **int32** | Target port. | [optional] [default to 49153]
**Server** | Pointer to **string** | Target domain name or IP address. | [optional] 

## Methods

### NewEndpointNetworkTestUpdate

`func NewEndpointNetworkTestUpdate() *EndpointNetworkTestUpdate`

NewEndpointNetworkTestUpdate instantiates a new EndpointNetworkTestUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointNetworkTestUpdateWithDefaults

`func NewEndpointNetworkTestUpdateWithDefaults() *EndpointNetworkTestUpdate`

NewEndpointNetworkTestUpdateWithDefaults instantiates a new EndpointNetworkTestUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *EndpointNetworkTestUpdate) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointNetworkTestUpdate) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointNetworkTestUpdate) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointNetworkTestUpdate) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointNetworkTestUpdate) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointNetworkTestUpdate) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointNetworkTestUpdate) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *EndpointNetworkTestUpdate) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointNetworkTestUpdate) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointNetworkTestUpdate) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointNetworkTestUpdate) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointNetworkTestUpdate) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIsEnabled

`func (o *EndpointNetworkTestUpdate) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *EndpointNetworkTestUpdate) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *EndpointNetworkTestUpdate) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *EndpointNetworkTestUpdate) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *EndpointNetworkTestUpdate) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointNetworkTestUpdate) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointNetworkTestUpdate) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointNetworkTestUpdate) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetAgentSelectorType

`func (o *EndpointNetworkTestUpdate) GetAgentSelectorType() EndpointTestPatchAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointNetworkTestUpdate) GetAgentSelectorTypeOk() (*EndpointTestPatchAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointNetworkTestUpdate) SetAgentSelectorType(v EndpointTestPatchAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointNetworkTestUpdate) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointNetworkTestUpdate) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointNetworkTestUpdate) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointNetworkTestUpdate) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointNetworkTestUpdate) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointNetworkTestUpdate) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointNetworkTestUpdate) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointNetworkTestUpdate) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointNetworkTestUpdate) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointNetworkTestUpdate) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointNetworkTestUpdate) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointNetworkTestUpdate) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointNetworkTestUpdate) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.

### SetMaxMachinesNil

`func (o *EndpointNetworkTestUpdate) SetMaxMachinesNil()`

SetMaxMachinesNil sets the value for MaxMachines to be an explicit nil

### UnsetMaxMachines

`func (o *EndpointNetworkTestUpdate) UnsetMaxMachines()`

UnsetMaxMachines ensures that no value is present for MaxMachines, not even an explicit nil

### GetPort

`func (o *EndpointNetworkTestUpdate) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *EndpointNetworkTestUpdate) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *EndpointNetworkTestUpdate) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *EndpointNetworkTestUpdate) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetServer

`func (o *EndpointNetworkTestUpdate) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *EndpointNetworkTestUpdate) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *EndpointNetworkTestUpdate) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *EndpointNetworkTestUpdate) HasServer() bool`

HasServer returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


