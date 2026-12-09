# TestAgentWithSourceIpRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | **string** | The agent ID. Get &#x60;agentId&#x60; from &#x60;/agents&#x60; endpoint. | 
**SourceIpAddress** | Pointer to **string** | The Enterprise Agent interface IP address to use as the source for the test. The address must be listed in the agent&#39;s &#x60;ipAddresses&#x60; field, available from the &#x60;/agents&#x60; endpoint. It is not supported for Cloud Agents or Enterprise Agent clusters. | [optional] 

## Methods

### NewTestAgentWithSourceIpRequest

`func NewTestAgentWithSourceIpRequest(agentId string) *TestAgentWithSourceIpRequest`

NewTestAgentWithSourceIpRequest instantiates a new TestAgentWithSourceIpRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestAgentWithSourceIpRequestWithDefaults

`func NewTestAgentWithSourceIpRequestWithDefaults() *TestAgentWithSourceIpRequest`

NewTestAgentWithSourceIpRequestWithDefaults instantiates a new TestAgentWithSourceIpRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *TestAgentWithSourceIpRequest) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *TestAgentWithSourceIpRequest) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *TestAgentWithSourceIpRequest) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.


### GetSourceIpAddress

`func (o *TestAgentWithSourceIpRequest) GetSourceIpAddress() string`

GetSourceIpAddress returns the SourceIpAddress field if non-nil, zero value otherwise.

### GetSourceIpAddressOk

`func (o *TestAgentWithSourceIpRequest) GetSourceIpAddressOk() (*string, bool)`

GetSourceIpAddressOk returns a tuple with the SourceIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIpAddress

`func (o *TestAgentWithSourceIpRequest) SetSourceIpAddress(v string)`

SetSourceIpAddress sets SourceIpAddress field to given value.

### HasSourceIpAddress

`func (o *TestAgentWithSourceIpRequest) HasSourceIpAddress() bool`

HasSourceIpAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


