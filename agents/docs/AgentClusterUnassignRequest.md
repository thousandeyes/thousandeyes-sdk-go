# AgentClusterUnassignRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Members** | Pointer to **[]string** | Contains list of member IDs. (get &#x60;memberId&#x60; from &#x60;/agents/{agentId}&#x60; operation) | [optional] 

## Methods

### NewAgentClusterUnassignRequest

`func NewAgentClusterUnassignRequest() *AgentClusterUnassignRequest`

NewAgentClusterUnassignRequest instantiates a new AgentClusterUnassignRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentClusterUnassignRequestWithDefaults

`func NewAgentClusterUnassignRequestWithDefaults() *AgentClusterUnassignRequest`

NewAgentClusterUnassignRequestWithDefaults instantiates a new AgentClusterUnassignRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMembers

`func (o *AgentClusterUnassignRequest) GetMembers() []string`

GetMembers returns the Members field if non-nil, zero value otherwise.

### GetMembersOk

`func (o *AgentClusterUnassignRequest) GetMembersOk() ([]string, bool)`

GetMembersOk returns a tuple with the Members field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMembers

`func (o *AgentClusterUnassignRequest) SetMembers(v []string)`

SetMembers sets Members field to given value.

### HasMembers

`func (o *AgentClusterUnassignRequest) HasMembers() bool`

HasMembers returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


