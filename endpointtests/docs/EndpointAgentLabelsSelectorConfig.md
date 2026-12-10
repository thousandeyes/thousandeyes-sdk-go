# EndpointAgentLabelsSelectorConfig

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentSelectorType** | **string** |  | 
**MaxMachines** | Pointer to **int32** | Maximum number of agents which can execute the test. | [optional] [default to 25]
**EndpointAgentLabels** | Pointer to **[]string** | Deprecated. Use &#x60;tagIds&#x60; instead.  List of endpoint agent label IDs (obtained from &#x60;/endpoint/labels&#x60; endpoint), required when &#x60;agentSelectorType&#x60; is set to &#x60;agent-labels&#x60;.  | [optional] 
**TagIds** | Pointer to **[]string** | List of tag IDs (obtained from &#x60;/tags&#x60; endpoint). | [optional] 

## Methods

### NewEndpointAgentLabelsSelectorConfig

`func NewEndpointAgentLabelsSelectorConfig(agentSelectorType string) *EndpointAgentLabelsSelectorConfig`

NewEndpointAgentLabelsSelectorConfig instantiates a new EndpointAgentLabelsSelectorConfig object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentLabelsSelectorConfigWithDefaults

`func NewEndpointAgentLabelsSelectorConfigWithDefaults() *EndpointAgentLabelsSelectorConfig`

NewEndpointAgentLabelsSelectorConfigWithDefaults instantiates a new EndpointAgentLabelsSelectorConfig object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointAgentLabelsSelectorConfig) GetAgentSelectorType() string`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointAgentLabelsSelectorConfig) GetAgentSelectorTypeOk() (*string, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointAgentLabelsSelectorConfig) SetAgentSelectorType(v string)`

SetAgentSelectorType sets AgentSelectorType field to given value.


### GetMaxMachines

`func (o *EndpointAgentLabelsSelectorConfig) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointAgentLabelsSelectorConfig) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointAgentLabelsSelectorConfig) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointAgentLabelsSelectorConfig) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetEndpointAgentLabels

`func (o *EndpointAgentLabelsSelectorConfig) GetEndpointAgentLabels() []string`

GetEndpointAgentLabels returns the EndpointAgentLabels field if non-nil, zero value otherwise.

### GetEndpointAgentLabelsOk

`func (o *EndpointAgentLabelsSelectorConfig) GetEndpointAgentLabelsOk() ([]string, bool)`

GetEndpointAgentLabelsOk returns a tuple with the EndpointAgentLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentLabels

`func (o *EndpointAgentLabelsSelectorConfig) SetEndpointAgentLabels(v []string)`

SetEndpointAgentLabels sets EndpointAgentLabels field to given value.

### HasEndpointAgentLabels

`func (o *EndpointAgentLabelsSelectorConfig) HasEndpointAgentLabels() bool`

HasEndpointAgentLabels returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointAgentLabelsSelectorConfig) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointAgentLabelsSelectorConfig) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointAgentLabelsSelectorConfig) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointAgentLabelsSelectorConfig) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


