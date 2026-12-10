# OrganizationQuota

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Value** | **int64** | Value of the quota for the given Organization. | 
**OrgId** | Pointer to **string** | Unique ID of the organization. | [optional] 

## Methods

### NewOrganizationQuota

`func NewOrganizationQuota(value int64) *OrganizationQuota`

NewOrganizationQuota instantiates a new OrganizationQuota object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationQuotaWithDefaults

`func NewOrganizationQuotaWithDefaults() *OrganizationQuota`

NewOrganizationQuotaWithDefaults instantiates a new OrganizationQuota object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValue

`func (o *OrganizationQuota) GetValue() int64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *OrganizationQuota) GetValueOk() (*int64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *OrganizationQuota) SetValue(v int64)`

SetValue sets Value field to given value.


### GetOrgId

`func (o *OrganizationQuota) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *OrganizationQuota) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *OrganizationQuota) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *OrganizationQuota) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


