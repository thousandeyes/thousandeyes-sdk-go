# ApiCatalogProvider

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The catalog provider ID. | [optional] 
**ProviderName** | Pointer to **string** | The name of the catalog provider. | [optional] 
**ProviderType** | Pointer to **string** | The type of catalog provider. | [optional] 
**Region** | Pointer to **string** | The catalog provider region. | [optional] 
**DataType** | Pointer to **string** | The type of data produced by the provider. | [optional] 
**AsnsCount** | Pointer to **int32** | The number of ASN&#39;s covered by the provider. | [optional] 
**CountriesCount** | Pointer to **int32** | The number of countries covered by the provider. | [optional] 
**LocationsCount** | Pointer to **int32** | The number of locations covered by the provider. | [optional] 
**InterfacesCount** | Pointer to **int32** | The number of interfaces covered by the provider. | [optional] 
**Included** | Pointer to **bool** | Indicates whether the catalog provider is included in the licensed packages. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiCatalogProvider

`func NewApiCatalogProvider() *ApiCatalogProvider`

NewApiCatalogProvider instantiates a new ApiCatalogProvider object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiCatalogProviderWithDefaults

`func NewApiCatalogProviderWithDefaults() *ApiCatalogProvider`

NewApiCatalogProviderWithDefaults instantiates a new ApiCatalogProvider object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiCatalogProvider) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiCatalogProvider) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiCatalogProvider) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiCatalogProvider) HasId() bool`

HasId returns a boolean if a field has been set.


### GetProviderName

`func (o *ApiCatalogProvider) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiCatalogProvider) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiCatalogProvider) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiCatalogProvider) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetProviderType

`func (o *ApiCatalogProvider) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ApiCatalogProvider) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ApiCatalogProvider) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ApiCatalogProvider) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.


### GetRegion

`func (o *ApiCatalogProvider) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ApiCatalogProvider) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ApiCatalogProvider) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ApiCatalogProvider) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


### GetDataType

`func (o *ApiCatalogProvider) GetDataType() string`

GetDataType returns the DataType field if non-nil, zero value otherwise.

### GetDataTypeOk

`func (o *ApiCatalogProvider) GetDataTypeOk() (*string, bool)`

GetDataTypeOk returns a tuple with the DataType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataType

`func (o *ApiCatalogProvider) SetDataType(v string)`

SetDataType sets DataType field to given value.

### HasDataType

`func (o *ApiCatalogProvider) HasDataType() bool`

HasDataType returns a boolean if a field has been set.


### GetAsnsCount

`func (o *ApiCatalogProvider) GetAsnsCount() int32`

GetAsnsCount returns the AsnsCount field if non-nil, zero value otherwise.

### GetAsnsCountOk

`func (o *ApiCatalogProvider) GetAsnsCountOk() (*int32, bool)`

GetAsnsCountOk returns a tuple with the AsnsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsnsCount

`func (o *ApiCatalogProvider) SetAsnsCount(v int32)`

SetAsnsCount sets AsnsCount field to given value.

### HasAsnsCount

`func (o *ApiCatalogProvider) HasAsnsCount() bool`

HasAsnsCount returns a boolean if a field has been set.


### GetCountriesCount

`func (o *ApiCatalogProvider) GetCountriesCount() int32`

GetCountriesCount returns the CountriesCount field if non-nil, zero value otherwise.

### GetCountriesCountOk

`func (o *ApiCatalogProvider) GetCountriesCountOk() (*int32, bool)`

GetCountriesCountOk returns a tuple with the CountriesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountriesCount

`func (o *ApiCatalogProvider) SetCountriesCount(v int32)`

SetCountriesCount sets CountriesCount field to given value.

### HasCountriesCount

`func (o *ApiCatalogProvider) HasCountriesCount() bool`

HasCountriesCount returns a boolean if a field has been set.


### GetLocationsCount

`func (o *ApiCatalogProvider) GetLocationsCount() int32`

GetLocationsCount returns the LocationsCount field if non-nil, zero value otherwise.

### GetLocationsCountOk

`func (o *ApiCatalogProvider) GetLocationsCountOk() (*int32, bool)`

GetLocationsCountOk returns a tuple with the LocationsCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationsCount

`func (o *ApiCatalogProvider) SetLocationsCount(v int32)`

SetLocationsCount sets LocationsCount field to given value.

### HasLocationsCount

`func (o *ApiCatalogProvider) HasLocationsCount() bool`

HasLocationsCount returns a boolean if a field has been set.


### GetInterfacesCount

`func (o *ApiCatalogProvider) GetInterfacesCount() int32`

GetInterfacesCount returns the InterfacesCount field if non-nil, zero value otherwise.

### GetInterfacesCountOk

`func (o *ApiCatalogProvider) GetInterfacesCountOk() (*int32, bool)`

GetInterfacesCountOk returns a tuple with the InterfacesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfacesCount

`func (o *ApiCatalogProvider) SetInterfacesCount(v int32)`

SetInterfacesCount sets InterfacesCount field to given value.

### HasInterfacesCount

`func (o *ApiCatalogProvider) HasInterfacesCount() bool`

HasInterfacesCount returns a boolean if a field has been set.


### GetIncluded

`func (o *ApiCatalogProvider) GetIncluded() bool`

GetIncluded returns the Included field if non-nil, zero value otherwise.

### GetIncludedOk

`func (o *ApiCatalogProvider) GetIncludedOk() (*bool, bool)`

GetIncludedOk returns a tuple with the Included field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncluded

`func (o *ApiCatalogProvider) SetIncluded(v bool)`

SetIncluded sets Included field to given value.

### HasIncluded

`func (o *ApiCatalogProvider) HasIncluded() bool`

HasIncluded returns a boolean if a field has been set.


### GetLinks

`func (o *ApiCatalogProvider) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiCatalogProvider) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiCatalogProvider) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiCatalogProvider) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


