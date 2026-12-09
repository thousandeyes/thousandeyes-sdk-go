# OrganizationQuotaUnassignment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrgId** | Pointer to **string** | Unique identifier of the organization. | [optional] 
**AccountGroups** | Pointer to **[]string** | List of account group IDs. | [optional] 

## Methods

### NewOrganizationQuotaUnassignment

`func NewOrganizationQuotaUnassignment() *OrganizationQuotaUnassignment`

NewOrganizationQuotaUnassignment instantiates a new OrganizationQuotaUnassignment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOrganizationQuotaUnassignmentWithDefaults

`func NewOrganizationQuotaUnassignmentWithDefaults() *OrganizationQuotaUnassignment`

NewOrganizationQuotaUnassignmentWithDefaults instantiates a new OrganizationQuotaUnassignment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrgId

`func (o *OrganizationQuotaUnassignment) GetOrgId() string`

GetOrgId returns the OrgId field if non-nil, zero value otherwise.

### GetOrgIdOk

`func (o *OrganizationQuotaUnassignment) GetOrgIdOk() (*string, bool)`

GetOrgIdOk returns a tuple with the OrgId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrgId

`func (o *OrganizationQuotaUnassignment) SetOrgId(v string)`

SetOrgId sets OrgId field to given value.

### HasOrgId

`func (o *OrganizationQuotaUnassignment) HasOrgId() bool`

HasOrgId returns a boolean if a field has been set.


### GetAccountGroups

`func (o *OrganizationQuotaUnassignment) GetAccountGroups() []string`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *OrganizationQuotaUnassignment) GetAccountGroupsOk() ([]string, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *OrganizationQuotaUnassignment) SetAccountGroups(v []string)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *OrganizationQuotaUnassignment) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


