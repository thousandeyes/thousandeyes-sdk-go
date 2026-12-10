# AccountGroups

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountGroups** | Pointer to [**[]AccountGroupInfo**](AccountGroupInfo.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAccountGroups

`func NewAccountGroups() *AccountGroups`

NewAccountGroups instantiates a new AccountGroups object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountGroupsWithDefaults

`func NewAccountGroupsWithDefaults() *AccountGroups`

NewAccountGroupsWithDefaults instantiates a new AccountGroups object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountGroups

`func (o *AccountGroups) GetAccountGroups() []AccountGroupInfo`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *AccountGroups) GetAccountGroupsOk() ([]AccountGroupInfo, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *AccountGroups) SetAccountGroups(v []AccountGroupInfo)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *AccountGroups) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.


### GetLinks

`func (o *AccountGroups) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AccountGroups) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AccountGroups) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AccountGroups) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


