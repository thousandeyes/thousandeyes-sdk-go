# ApiCatalogProviderFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProviderName** | Pointer to **string** | The name of the catalog provider. | [optional] 
**ProviderType** | Pointer to **string** | The type of catalog provider. | [optional] 
**Region** | Pointer to **string** | The catalog provider region. | [optional] 
**Location** | Pointer to **string** | Location of the catalog provider. | [optional] 
**Asn** | Pointer to **string** | Name of the ASN (Autonomous Systems Number) covered by providers. | [optional] 
**Included** | Pointer to **bool** | Indicates whether the catalog provider is included in the licensed packages. true returns providers covered by licensed packages, false returns providers not covered by licensed packages. | [optional] 

## Methods

### NewApiCatalogProviderFilter

`func NewApiCatalogProviderFilter() *ApiCatalogProviderFilter`

NewApiCatalogProviderFilter instantiates a new ApiCatalogProviderFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiCatalogProviderFilterWithDefaults

`func NewApiCatalogProviderFilterWithDefaults() *ApiCatalogProviderFilter`

NewApiCatalogProviderFilterWithDefaults instantiates a new ApiCatalogProviderFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProviderName

`func (o *ApiCatalogProviderFilter) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiCatalogProviderFilter) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiCatalogProviderFilter) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiCatalogProviderFilter) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetProviderType

`func (o *ApiCatalogProviderFilter) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ApiCatalogProviderFilter) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ApiCatalogProviderFilter) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ApiCatalogProviderFilter) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.


### GetRegion

`func (o *ApiCatalogProviderFilter) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ApiCatalogProviderFilter) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ApiCatalogProviderFilter) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ApiCatalogProviderFilter) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


### GetLocation

`func (o *ApiCatalogProviderFilter) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ApiCatalogProviderFilter) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ApiCatalogProviderFilter) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ApiCatalogProviderFilter) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetAsn

`func (o *ApiCatalogProviderFilter) GetAsn() string`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *ApiCatalogProviderFilter) GetAsnOk() (*string, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *ApiCatalogProviderFilter) SetAsn(v string)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *ApiCatalogProviderFilter) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetIncluded

`func (o *ApiCatalogProviderFilter) GetIncluded() bool`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ApiCatalogProviderFilter) GetIncludedOk() (*bool, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ApiCatalogProviderFilter) SetIncluded(v bool)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ApiCatalogProviderFilter) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


