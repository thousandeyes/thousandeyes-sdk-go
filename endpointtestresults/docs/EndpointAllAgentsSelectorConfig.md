# EndpointAllAgentsSelectorConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentSelectorType** | **string** |  | 
**MaxMachines** | Pointer to **int32** | Maximum number of agents which can execute the test. | [optional] [default to 25]

## Methods

### NewEndpointAllAgentsSelectorConfig

`func NewEndpointAllAgentsSelectorConfig(agentSelectorType string) *EndpointAllAgentsSelectorConfig`

NewEndpointAllAgentsSelectorConfig instantiates a new EndpointAllAgentsSelectorConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAllAgentsSelectorConfigWithDefaults

`func NewEndpointAllAgentsSelectorConfigWithDefaults() *EndpointAllAgentsSelectorConfig`

NewEndpointAllAgentsSelectorConfigWithDefaults instantiates a new EndpointAllAgentsSelectorConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointAllAgentsSelectorConfig) GetAgentSelectorType() string`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointAllAgentsSelectorConfig) GetAgentSelectorTypeOk() (*string, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointAllAgentsSelectorConfig) SetAgentSelectorType(v string)`

SetAgentSelectorType sets AgentSelectorType field to given value.


### GetMaxMachines

`func (o *EndpointAllAgentsSelectorConfig) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointAllAgentsSelectorConfig) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointAllAgentsSelectorConfig) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointAllAgentsSelectorConfig) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


