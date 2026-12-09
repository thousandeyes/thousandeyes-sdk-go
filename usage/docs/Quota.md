# Quota

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**OrganizationQuota** | Pointer to [**OrganizationQuota**](OrganizationQuota.md) |  | [optional] 
**AccountGroupQuotas** | Pointer to [**[]AccountGroupQuota**](AccountGroupQuota.md) |  | [optional] 

## Methods

### NewQuota

`func NewQuota() *Quota`

NewQuota instantiates a new Quota object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuotaWithDefaults

`func NewQuotaWithDefaults() *Quota`

NewQuotaWithDefaults instantiates a new Quota object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetOrganizationQuota

`func (o *Quota) GetOrganizationQuota() OrganizationQuota`

GetOrganizationQuota returns the OrganizationQuota field if non-nil, zero value otherwise.

### GetOrganizationQuotaOk

`func (o *Quota) GetOrganizationQuotaOk() (*OrganizationQuota, bool)`

GetOrganizationQuotaOk returns a tuple with the OrganizationQuota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrganizationQuota

`func (o *Quota) SetOrganizationQuota(v OrganizationQuota)`

SetOrganizationQuota sets OrganizationQuota field to given value.

### HasOrganizationQuota

`func (o *Quota) HasOrganizationQuota() bool`

HasOrganizationQuota returns a boolean if a field has been set.


### GetAccountGroupQuotas

`func (o *Quota) GetAccountGroupQuotas() []AccountGroupQuota`

GetAccountGroupQuotas returns the AccountGroupQuotas field if non-nil, zero value otherwise.

### GetAccountGroupQuotasOk

`func (o *Quota) GetAccountGroupQuotasOk() ([]AccountGroupQuota, bool)`

GetAccountGroupQuotasOk returns a tuple with the AccountGroupQuotas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroupQuotas

`func (o *Quota) SetAccountGroupQuotas(v []AccountGroupQuota)`

SetAccountGroupQuotas sets AccountGroupQuotas field to given value.

### HasAccountGroupQuotas

`func (o *Quota) HasAccountGroupQuotas() bool`

HasAccountGroupQuotas returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


