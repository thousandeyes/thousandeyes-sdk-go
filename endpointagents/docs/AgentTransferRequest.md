# AgentTransferRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ToAid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 

## Methods

### NewAgentTransferRequest

`func NewAgentTransferRequest() *AgentTransferRequest`

NewAgentTransferRequest instantiates a new AgentTransferRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentTransferRequestWithDefaults

`func NewAgentTransferRequestWithDefaults() *AgentTransferRequest`

NewAgentTransferRequestWithDefaults instantiates a new AgentTransferRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToAid

`func (o *AgentTransferRequest) GetToAid() string`

GetToAid returns the ToAid field if non-nil, zero value otherwise.

### GetToAidOk

`func (o *AgentTransferRequest) GetToAidOk() (*string, bool)`

GetToAidOk returns a tuple with the ToAid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToAid

`func (o *AgentTransferRequest) SetToAid(v string)`

SetToAid sets ToAid field to given value.

### HasToAid

`func (o *AgentTransferRequest) HasToAid() bool`

HasToAid returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


