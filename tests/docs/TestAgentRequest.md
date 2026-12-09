# TestAgentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | **string** | The agent ID. Get &#x60;agentId&#x60; from &#x60;/agents&#x60; endpoint. | 

## Methods

### NewTestAgentRequest

`func NewTestAgentRequest(agentId string) *TestAgentRequest`

NewTestAgentRequest instantiates a new TestAgentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestAgentRequestWithDefaults

`func NewTestAgentRequestWithDefaults() *TestAgentRequest`

NewTestAgentRequestWithDefaults instantiates a new TestAgentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *TestAgentRequest) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *TestAgentRequest) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *TestAgentRequest) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


