# QuotasAssignRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Organizations** | Pointer to [**[]OrganizationQuota**](OrganizationQuota.md) |  | [optional] 

## Methods

### NewQuotasAssignRequest

`func NewQuotasAssignRequest() *QuotasAssignRequest`

NewQuotasAssignRequest instantiates a new QuotasAssignRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuotasAssignRequestWithDefaults

`func NewQuotasAssignRequestWithDefaults() *QuotasAssignRequest`

NewQuotasAssignRequestWithDefaults instantiates a new QuotasAssignRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrganizations

`func (o *QuotasAssignRequest) GetOrganizations() []OrganizationQuota`

GetOrganizations returns the Organizations field if non-nil, zero value otherwise.

### GetOrganizationsOk

`func (o *QuotasAssignRequest) GetOrganizationsOk() ([]OrganizationQuota, bool)`

GetOrganizationsOk returns a tuple with the Organizations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizations

`func (o *QuotasAssignRequest) SetOrganizations(v []OrganizationQuota)`

SetOrganizations sets Organizations field to given value.

### HasOrganizations

`func (o *QuotasAssignRequest) HasOrganizations() bool`

HasOrganizations returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


