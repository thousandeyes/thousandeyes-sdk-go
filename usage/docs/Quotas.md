# Quotas

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Quotas** | Pointer to [**[]Quota**](Quota.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewQuotas

`func NewQuotas() *Quotas`

NewQuotas instantiates a new Quotas object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuotasWithDefaults

`func NewQuotasWithDefaults() *Quotas`

NewQuotasWithDefaults instantiates a new Quotas object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuotas

`func (o *Quotas) GetQuotas() []Quota`

GetQuotas returns the Quotas field if non-nil, zero value otherwise.

### GetQuotasOk

`func (o *Quotas) GetQuotasOk() ([]Quota, bool)`

GetQuotasOk returns a tuple with the Quotas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuotas

`func (o *Quotas) SetQuotas(v []Quota)`

SetQuotas sets Quotas field to given value.

### HasQuotas

`func (o *Quotas) HasQuotas() bool`

HasQuotas returns a boolean if a field has been set.


### GetLinks

`func (o *Quotas) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Quotas) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Quotas) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Quotas) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


