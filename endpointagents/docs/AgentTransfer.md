# AgentTransfer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**FromAid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**ToAid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 

## Methods

### NewAgentTransfer

`func NewAgentTransfer() *AgentTransfer`

NewAgentTransfer instantiates a new AgentTransfer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentTransferWithDefaults

`func NewAgentTransferWithDefaults() *AgentTransfer`

NewAgentTransferWithDefaults instantiates a new AgentTransfer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *AgentTransfer) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *AgentTransfer) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *AgentTransfer) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *AgentTransfer) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetFromAid

`func (o *AgentTransfer) GetFromAid() string`

GetFromAid returns the FromAid field if non-nil, zero value otherwise.

### GetFromAidOk

`func (o *AgentTransfer) GetFromAidOk() (*string, bool)`

GetFromAidOk returns a tuple with the FromAid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFromAid

`func (o *AgentTransfer) SetFromAid(v string)`

SetFromAid sets FromAid field to given value.

### HasFromAid

`func (o *AgentTransfer) HasFromAid() bool`

HasFromAid returns a boolean if a field has been set.


### GetToAid

`func (o *AgentTransfer) GetToAid() string`

GetToAid returns the ToAid field if non-nil, zero value otherwise.

### GetToAidOk

`func (o *AgentTransfer) GetToAidOk() (*string, bool)`

GetToAidOk returns a tuple with the ToAid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToAid

`func (o *AgentTransfer) SetToAid(v string)`

SetToAid sets ToAid field to given value.

### HasToAid

`func (o *AgentTransfer) HasToAid() bool`

HasToAid returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


