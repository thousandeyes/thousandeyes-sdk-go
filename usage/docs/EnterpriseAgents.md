# EnterpriseAgents

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier that specifies the account group that owns the enterprise agents. | [optional] 
**AccountGroupName** | Pointer to **string** | Name of the account group which owns the enterprise agents. | [optional] 
**EnterpriseAgentsUsed** | Pointer to **int64** | Number of enterprise agents owned by the specific account group in the usage period. | [optional] 

## Methods

### NewEnterpriseAgents

`func NewEnterpriseAgents() *EnterpriseAgents`

NewEnterpriseAgents instantiates a new EnterpriseAgents object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentsWithDefaults

`func NewEnterpriseAgentsWithDefaults() *EnterpriseAgents`

NewEnterpriseAgentsWithDefaults instantiates a new EnterpriseAgents object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EnterpriseAgents) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EnterpriseAgents) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EnterpriseAgents) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EnterpriseAgents) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetAccountGroupName

`func (o *EnterpriseAgents) GetAccountGroupName() string`

GetAccountGroupName returns the AccountGroupName field if non-nil, zero value otherwise.

### GetAccountGroupNameOk

`func (o *EnterpriseAgents) GetAccountGroupNameOk() (*string, bool)`

GetAccountGroupNameOk returns a tuple with the AccountGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroupName

`func (o *EnterpriseAgents) SetAccountGroupName(v string)`

SetAccountGroupName sets AccountGroupName field to given value.

### HasAccountGroupName

`func (o *EnterpriseAgents) HasAccountGroupName() bool`

HasAccountGroupName returns a boolean if a field has been set.


### GetEnterpriseAgentsUsed

`func (o *EnterpriseAgents) GetEnterpriseAgentsUsed() int64`

GetEnterpriseAgentsUsed returns the EnterpriseAgentsUsed field if non-nil, zero value otherwise.

### GetEnterpriseAgentsUsedOk

`func (o *EnterpriseAgents) GetEnterpriseAgentsUsedOk() (*int64, bool)`

GetEnterpriseAgentsUsedOk returns a tuple with the EnterpriseAgentsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseAgentsUsed

`func (o *EnterpriseAgents) SetEnterpriseAgentsUsed(v int64)`

SetEnterpriseAgentsUsed sets EnterpriseAgentsUsed field to given value.

### HasEnterpriseAgentsUsed

`func (o *EnterpriseAgents) HasEnterpriseAgentsUsed() bool`

HasEnterpriseAgentsUsed returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


