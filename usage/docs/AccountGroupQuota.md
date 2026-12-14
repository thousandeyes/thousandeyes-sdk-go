# AccountGroupQuota

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Value** | Pointer to **int64** | Value of the quota for the given Account Group. | [optional] 
**Aid** | Pointer to **string** | Unique ID of the account group. | [optional] 

## Methods

### NewAccountGroupQuota

`func NewAccountGroupQuota() *AccountGroupQuota`

NewAccountGroupQuota instantiates a new AccountGroupQuota object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAccountGroupQuotaWithDefaults

`func NewAccountGroupQuotaWithDefaults() *AccountGroupQuota`

NewAccountGroupQuotaWithDefaults instantiates a new AccountGroupQuota object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValue

`func (o *AccountGroupQuota) GetValue() int64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *AccountGroupQuota) GetValueOk() (*int64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *AccountGroupQuota) SetValue(v int64)`

SetValue sets Value field to given value.

### HasValue

`func (o *AccountGroupQuota) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetAid

`func (o *AccountGroupQuota) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *AccountGroupQuota) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *AccountGroupQuota) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *AccountGroupQuota) HasAid() bool`

HasAid returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


