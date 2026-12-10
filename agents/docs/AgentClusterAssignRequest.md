# AgentClusterAssignRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Agents** | Pointer to **[]string** | Contains list of agent IDs (get &#x60;agentId&#x60; from &#x60;/agents&#x60; operation) | [optional] 

## Methods

### NewAgentClusterAssignRequest

`func NewAgentClusterAssignRequest() *AgentClusterAssignRequest`

NewAgentClusterAssignRequest instantiates a new AgentClusterAssignRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentClusterAssignRequestWithDefaults

`func NewAgentClusterAssignRequestWithDefaults() *AgentClusterAssignRequest`

NewAgentClusterAssignRequestWithDefaults instantiates a new AgentClusterAssignRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgents

`func (o *AgentClusterAssignRequest) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *AgentClusterAssignRequest) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *AgentClusterAssignRequest) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *AgentClusterAssignRequest) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


