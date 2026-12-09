# AgentTestsAssignRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestIds** | Pointer to **[]string** | List of test IDs to assign.   You can retrieve available &#x60;testIds&#x60; using the &#x60;/agents&#x60; endpoint with the &#x60;expand&#x3D;testIds&#x60; query parameter.  | [optional] 

## Methods

### NewAgentTestsAssignRequest

`func NewAgentTestsAssignRequest() *AgentTestsAssignRequest`

NewAgentTestsAssignRequest instantiates a new AgentTestsAssignRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentTestsAssignRequestWithDefaults

`func NewAgentTestsAssignRequestWithDefaults() *AgentTestsAssignRequest`

NewAgentTestsAssignRequestWithDefaults instantiates a new AgentTestsAssignRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestIds

`func (o *AgentTestsAssignRequest) GetTestIds() []string`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *AgentTestsAssignRequest) GetTestIdsOk() ([]string, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *AgentTestsAssignRequest) SetTestIds(v []string)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *AgentTestsAssignRequest) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


