# AgentExplainabilityFailure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ReasonCode** | **string** | Failure reason reported by the agent. New reason codes may be introduced over time. | 

## Methods

### NewAgentExplainabilityFailure

`func NewAgentExplainabilityFailure(reasonCode string) *AgentExplainabilityFailure`

NewAgentExplainabilityFailure instantiates a new AgentExplainabilityFailure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentExplainabilityFailureWithDefaults

`func NewAgentExplainabilityFailureWithDefaults() *AgentExplainabilityFailure`

NewAgentExplainabilityFailureWithDefaults instantiates a new AgentExplainabilityFailure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReasonCode

`func (o *AgentExplainabilityFailure) GetReasonCode() string`

GetReasonCode returns the ReasonCode field if non-nil, zero value otherwise.

### GetReasonCodeOk

`func (o *AgentExplainabilityFailure) GetReasonCodeOk() (*string, bool)`

GetReasonCodeOk returns a tuple with the ReasonCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReasonCode

`func (o *AgentExplainabilityFailure) SetReasonCode(v string)`

SetReasonCode sets ReasonCode field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


