# AgentThresholdFilters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | Pointer to [**[]AgentThresholdFilter**](AgentThresholdFilter.md) |  | [optional] 
**ConditionalOperator** | Pointer to [**ConditionalOperator**](ConditionalOperator.md) |  | [optional] 

## Methods

### NewAgentThresholdFilters

`func NewAgentThresholdFilters() *AgentThresholdFilters`

NewAgentThresholdFilters instantiates a new AgentThresholdFilters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentThresholdFiltersWithDefaults

`func NewAgentThresholdFiltersWithDefaults() *AgentThresholdFilters`

NewAgentThresholdFiltersWithDefaults instantiates a new AgentThresholdFilters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *AgentThresholdFilters) GetFilters() []AgentThresholdFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *AgentThresholdFilters) GetFiltersOk() ([]AgentThresholdFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *AgentThresholdFilters) SetFilters(v []AgentThresholdFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *AgentThresholdFilters) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetConditionalOperator

`func (o *AgentThresholdFilters) GetConditionalOperator() ConditionalOperator`

GetConditionalOperator returns the ConditionalOperator field if non-nil, zero value otherwise.

### GetConditionalOperatorOk

`func (o *AgentThresholdFilters) GetConditionalOperatorOk() (*ConditionalOperator, bool)`

GetConditionalOperatorOk returns a tuple with the ConditionalOperator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditionalOperator

`func (o *AgentThresholdFilters) SetConditionalOperator(v ConditionalOperator)`

SetConditionalOperator sets ConditionalOperator field to given value.

### HasConditionalOperator

`func (o *AgentThresholdFilters) HasConditionalOperator() bool`

HasConditionalOperator returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


