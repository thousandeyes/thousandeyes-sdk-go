# EndpointSpecificAgentsSelectorConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentSelectorType** | **string** |  | 
**MaxMachines** | Pointer to **int32** | Maximum number of agents which can execute the test. | [optional] [default to 25]
**Agents** | Pointer to **[]string** | List of endpoint agent IDs (obtained from &#x60;/endpoint/agents&#x60; endpoint). Required when &#x60;agentSelectorType&#x60; is set to &#x60;specific-agent&#x60;. | [optional] 

## Methods

### NewEndpointSpecificAgentsSelectorConfig

`func NewEndpointSpecificAgentsSelectorConfig(agentSelectorType string) *EndpointSpecificAgentsSelectorConfig`

NewEndpointSpecificAgentsSelectorConfig instantiates a new EndpointSpecificAgentsSelectorConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointSpecificAgentsSelectorConfigWithDefaults

`func NewEndpointSpecificAgentsSelectorConfigWithDefaults() *EndpointSpecificAgentsSelectorConfig`

NewEndpointSpecificAgentsSelectorConfigWithDefaults instantiates a new EndpointSpecificAgentsSelectorConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointSpecificAgentsSelectorConfig) GetAgentSelectorType() string`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointSpecificAgentsSelectorConfig) GetAgentSelectorTypeOk() (*string, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointSpecificAgentsSelectorConfig) SetAgentSelectorType(v string)`

SetAgentSelectorType sets AgentSelectorType field to given value.


### GetMaxMachines

`func (o *EndpointSpecificAgentsSelectorConfig) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointSpecificAgentsSelectorConfig) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointSpecificAgentsSelectorConfig) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointSpecificAgentsSelectorConfig) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointSpecificAgentsSelectorConfig) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointSpecificAgentsSelectorConfig) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointSpecificAgentsSelectorConfig) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointSpecificAgentsSelectorConfig) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


