# EndpointDynamicTestUpdate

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
**Application** | Pointer to **string** | Which supported application to monitor, can be one of &#x60;webex&#x60;, &#x60;zoom&#x60;, &#x60;microsoft-teams&#x60;. | [optional] 

## Methods

### NewEndpointDynamicTestUpdate

`func NewEndpointDynamicTestUpdate() *EndpointDynamicTestUpdate`

NewEndpointDynamicTestUpdate instantiates a new EndpointDynamicTestUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointDynamicTestUpdateWithDefaults

`func NewEndpointDynamicTestUpdateWithDefaults() *EndpointDynamicTestUpdate`

NewEndpointDynamicTestUpdateWithDefaults instantiates a new EndpointDynamicTestUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *EndpointDynamicTestUpdate) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointDynamicTestUpdate) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointDynamicTestUpdate) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointDynamicTestUpdate) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointDynamicTestUpdate) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointDynamicTestUpdate) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointDynamicTestUpdate) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *EndpointDynamicTestUpdate) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointDynamicTestUpdate) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointDynamicTestUpdate) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointDynamicTestUpdate) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointDynamicTestUpdate) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIsEnabled

`func (o *EndpointDynamicTestUpdate) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *EndpointDynamicTestUpdate) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *EndpointDynamicTestUpdate) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *EndpointDynamicTestUpdate) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *EndpointDynamicTestUpdate) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointDynamicTestUpdate) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointDynamicTestUpdate) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointDynamicTestUpdate) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetAgentSelectorType

`func (o *EndpointDynamicTestUpdate) GetAgentSelectorType() EndpointTestPatchAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointDynamicTestUpdate) GetAgentSelectorTypeOk() (*EndpointTestPatchAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointDynamicTestUpdate) SetAgentSelectorType(v EndpointTestPatchAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointDynamicTestUpdate) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointDynamicTestUpdate) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointDynamicTestUpdate) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointDynamicTestUpdate) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointDynamicTestUpdate) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointDynamicTestUpdate) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointDynamicTestUpdate) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointDynamicTestUpdate) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointDynamicTestUpdate) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointDynamicTestUpdate) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointDynamicTestUpdate) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointDynamicTestUpdate) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointDynamicTestUpdate) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.

### SetMaxMachinesNil

`func (o *EndpointDynamicTestUpdate) SetMaxMachinesNil()`

SetMaxMachinesNil sets the value for MaxMachines to be an explicit nil

### UnsetMaxMachines

`func (o *EndpointDynamicTestUpdate) UnsetMaxMachines()`

UnsetMaxMachines ensures that no value is present for MaxMachines, not even an explicit nil

### GetApplication

`func (o *EndpointDynamicTestUpdate) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *EndpointDynamicTestUpdate) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *EndpointDynamicTestUpdate) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *EndpointDynamicTestUpdate) HasApplication() bool`

HasApplication returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


