# AgentThresholdFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** |  | [optional] 
**Value** | Pointer to **float64** | The threshold value. | [optional] 
**Operator** | Pointer to [**ThresholdFilterOperator**](ThresholdFilterOperator.md) |  | [optional] 

## Methods

### NewAgentThresholdFilter

`func NewAgentThresholdFilter() *AgentThresholdFilter`

NewAgentThresholdFilter instantiates a new AgentThresholdFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentThresholdFilterWithDefaults

`func NewAgentThresholdFilterWithDefaults() *AgentThresholdFilter`

NewAgentThresholdFilterWithDefaults instantiates a new AgentThresholdFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *AgentThresholdFilter) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AgentThresholdFilter) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AgentThresholdFilter) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AgentThresholdFilter) HasName() bool`

HasName returns a boolean if a field has been set.


### GetValue

`func (o *AgentThresholdFilter) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *AgentThresholdFilter) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *AgentThresholdFilter) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *AgentThresholdFilter) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetOperator

`func (o *AgentThresholdFilter) GetOperator() ThresholdFilterOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *AgentThresholdFilter) GetOperatorOk() (*ThresholdFilterOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *AgentThresholdFilter) SetOperator(v ThresholdFilterOperator)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *AgentThresholdFilter) HasOperator() bool`

HasOperator returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


