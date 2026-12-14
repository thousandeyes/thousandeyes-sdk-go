# EndpointTestSelectorUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentSelectorType** | Pointer to [**EndpointTestPatchAgentSelectorType**](EndpointTestPatchAgentSelectorType.md) |  | [optional] 
**Agents** | Pointer to **[]string** | Replacement agent UUIDs. Only valid for specific-agents. | [optional] 
**TagIds** | Pointer to **[]string** | Replacement tag IDs, resolved in the caller&#39;s account group. Only valid for agent-tags, or an existing tag selector when the type is omitted. | [optional] 
**MaxMachines** | Pointer to **NullableInt32** | Maximum number of agents executing the test, subject to the account&#39;s scheduled or dynamic test limit. | [optional] 

## Methods

### NewEndpointTestSelectorUpdate

`func NewEndpointTestSelectorUpdate() *EndpointTestSelectorUpdate`

NewEndpointTestSelectorUpdate instantiates a new EndpointTestSelectorUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointTestSelectorUpdateWithDefaults

`func NewEndpointTestSelectorUpdateWithDefaults() *EndpointTestSelectorUpdate`

NewEndpointTestSelectorUpdateWithDefaults instantiates a new EndpointTestSelectorUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointTestSelectorUpdate) GetAgentSelectorType() EndpointTestPatchAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointTestSelectorUpdate) GetAgentSelectorTypeOk() (*EndpointTestPatchAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointTestSelectorUpdate) SetAgentSelectorType(v EndpointTestPatchAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointTestSelectorUpdate) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointTestSelectorUpdate) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointTestSelectorUpdate) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointTestSelectorUpdate) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointTestSelectorUpdate) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointTestSelectorUpdate) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointTestSelectorUpdate) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointTestSelectorUpdate) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointTestSelectorUpdate) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointTestSelectorUpdate) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointTestSelectorUpdate) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointTestSelectorUpdate) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointTestSelectorUpdate) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.

### SetMaxMachinesNil

`func (o *EndpointTestSelectorUpdate) SetMaxMachinesNil()`

SetMaxMachinesNil sets the value for MaxMachines to be an explicit nil

### UnsetMaxMachines

`func (o *EndpointTestSelectorUpdate) UnsetMaxMachines()`

UnsetMaxMachines ensures that no value is present for MaxMachines, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


