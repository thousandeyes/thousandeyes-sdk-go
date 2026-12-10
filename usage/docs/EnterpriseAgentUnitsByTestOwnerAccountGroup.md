# EnterpriseAgentUnitsByTestOwnerAccountGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | Unique identifier of the account group where some tests are incurring the enterprise agent units. | [optional] 
**AccountGroupName** | Pointer to **string** | Name of the account group which owns the tests that are incurring enterprise agent units. | [optional] 
**AgentId** | Pointer to **string** | Unique identifier of the enterprise agent generating usage. This field may be omitted when not available. | [optional] 
**AgentName** | Pointer to **string** | Name of the enterprise agent generating usage. | [optional] 
**EnterpriseUnitsUsed** | Pointer to **int64** | Number of enterprise agent units owned by the specific account group in the usage period. | [optional] 
**EnterpriseUnitsProjected** | Pointer to **int64** | Number of enterprise units projected in the current usage period, based on units consumed to date and configuration of enabled tests. This value is updated hourly. Returns non-zero value only for organizations with metered billing. | [optional] 

## Methods

### NewEnterpriseAgentUnitsByTestOwnerAccountGroup

`func NewEnterpriseAgentUnitsByTestOwnerAccountGroup() *EnterpriseAgentUnitsByTestOwnerAccountGroup`

NewEnterpriseAgentUnitsByTestOwnerAccountGroup instantiates a new EnterpriseAgentUnitsByTestOwnerAccountGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentUnitsByTestOwnerAccountGroupWithDefaults

`func NewEnterpriseAgentUnitsByTestOwnerAccountGroupWithDefaults() *EnterpriseAgentUnitsByTestOwnerAccountGroup`

NewEnterpriseAgentUnitsByTestOwnerAccountGroupWithDefaults instantiates a new EnterpriseAgentUnitsByTestOwnerAccountGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetAccountGroupName

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAccountGroupName() string`

GetAccountGroupName returns the AccountGroupName field if non-nil, zero value otherwise.

### GetAccountGroupNameOk

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAccountGroupNameOk() (*string, bool)`

GetAccountGroupNameOk returns a tuple with the AccountGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroupName

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) SetAccountGroupName(v string)`

SetAccountGroupName sets AccountGroupName field to given value.

### HasAccountGroupName

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) HasAccountGroupName() bool`

HasAccountGroupName returns a boolean if a field has been set.


### GetAgentId

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetAgentName

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetEnterpriseUnitsUsed

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetEnterpriseUnitsUsed() int64`

GetEnterpriseUnitsUsed returns the EnterpriseUnitsUsed field if non-nil, zero value otherwise.

### GetEnterpriseUnitsUsedOk

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetEnterpriseUnitsUsedOk() (*int64, bool)`

GetEnterpriseUnitsUsedOk returns a tuple with the EnterpriseUnitsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseUnitsUsed

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) SetEnterpriseUnitsUsed(v int64)`

SetEnterpriseUnitsUsed sets EnterpriseUnitsUsed field to given value.

### HasEnterpriseUnitsUsed

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) HasEnterpriseUnitsUsed() bool`

HasEnterpriseUnitsUsed returns a boolean if a field has been set.


### GetEnterpriseUnitsProjected

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetEnterpriseUnitsProjected() int64`

GetEnterpriseUnitsProjected returns the EnterpriseUnitsProjected field if non-nil, zero value otherwise.

### GetEnterpriseUnitsProjectedOk

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) GetEnterpriseUnitsProjectedOk() (*int64, bool)`

GetEnterpriseUnitsProjectedOk returns a tuple with the EnterpriseUnitsProjected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseUnitsProjected

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) SetEnterpriseUnitsProjected(v int64)`

SetEnterpriseUnitsProjected sets EnterpriseUnitsProjected field to given value.

### HasEnterpriseUnitsProjected

`func (o *EnterpriseAgentUnitsByTestOwnerAccountGroup) HasEnterpriseUnitsProjected() bool`

HasEnterpriseUnitsProjected returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


