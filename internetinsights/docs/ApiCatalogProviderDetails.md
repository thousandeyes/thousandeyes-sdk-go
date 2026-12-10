# ApiCatalogProviderDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The catalog provider ID. | [optional] 
**ProviderName** | Pointer to **string** | The name of the catalog provider. | [optional] 
**ProviderType** | Pointer to **string** | The type of catalog provider. | [optional] 
**Region** | Pointer to **string** | The catalog provider region. | [optional] 
**DataType** | Pointer to **string** | The type of data produced by the provider. | [optional] 
**Asns** | Pointer to [**[]ApiAsn**](ApiAsn.md) | List of ASN&#39;s covered by the Provider. | [optional] 
**Locations** | Pointer to [**[]ProviderLocation**](ProviderLocation.md) | List of locations covered by the Provider. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiCatalogProviderDetails

`func NewApiCatalogProviderDetails() *ApiCatalogProviderDetails`

NewApiCatalogProviderDetails instantiates a new ApiCatalogProviderDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiCatalogProviderDetailsWithDefaults

`func NewApiCatalogProviderDetailsWithDefaults() *ApiCatalogProviderDetails`

NewApiCatalogProviderDetailsWithDefaults instantiates a new ApiCatalogProviderDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiCatalogProviderDetails) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiCatalogProviderDetails) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiCatalogProviderDetails) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiCatalogProviderDetails) HasId() bool`

HasId returns a boolean if a field has been set.


### GetProviderName

`func (o *ApiCatalogProviderDetails) GetProviderName() string`

GetProviderName returns the ProviderName field if non-nil, zero value otherwise.

### GetProviderNameOk

`func (o *ApiCatalogProviderDetails) GetProviderNameOk() (*string, bool)`

GetProviderNameOk returns a tuple with the ProviderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderName

`func (o *ApiCatalogProviderDetails) SetProviderName(v string)`

SetProviderName sets ProviderName field to given value.

### HasProviderName

`func (o *ApiCatalogProviderDetails) HasProviderName() bool`

HasProviderName returns a boolean if a field has been set.


### GetProviderType

`func (o *ApiCatalogProviderDetails) GetProviderType() string`

GetProviderType returns the ProviderType field if non-nil, zero value otherwise.

### GetProviderTypeOk

`func (o *ApiCatalogProviderDetails) GetProviderTypeOk() (*string, bool)`

GetProviderTypeOk returns a tuple with the ProviderType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviderType

`func (o *ApiCatalogProviderDetails) SetProviderType(v string)`

SetProviderType sets ProviderType field to given value.

### HasProviderType

`func (o *ApiCatalogProviderDetails) HasProviderType() bool`

HasProviderType returns a boolean if a field has been set.


### GetRegion

`func (o *ApiCatalogProviderDetails) GetRegion() string`

GetRegion returns the Region field if non-nil, zero value otherwise.

### GetRegionOk

`func (o *ApiCatalogProviderDetails) GetRegionOk() (*string, bool)`

GetRegionOk returns a tuple with the Region field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegion

`func (o *ApiCatalogProviderDetails) SetRegion(v string)`

SetRegion sets Region field to given value.

### HasRegion

`func (o *ApiCatalogProviderDetails) HasRegion() bool`

HasRegion returns a boolean if a field has been set.


### GetDataType

`func (o *ApiCatalogProviderDetails) GetDataType() string`

GetDataType returns the DataType field if non-nil, zero value otherwise.

### GetDataTypeOk

`func (o *ApiCatalogProviderDetails) GetDataTypeOk() (*string, bool)`

GetDataTypeOk returns a tuple with the DataType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataType

`func (o *ApiCatalogProviderDetails) SetDataType(v string)`

SetDataType sets DataType field to given value.

### HasDataType

`func (o *ApiCatalogProviderDetails) HasDataType() bool`

HasDataType returns a boolean if a field has been set.


### GetAsns

`func (o *ApiCatalogProviderDetails) GetAsns() []ApiAsn`

GetAsns returns the Asns field if non-nil, zero value otherwise.

### GetAsnsOk

`func (o *ApiCatalogProviderDetails) GetAsnsOk() ([]ApiAsn, bool)`

GetAsnsOk returns a tuple with the Asns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsns

`func (o *ApiCatalogProviderDetails) SetAsns(v []ApiAsn)`

SetAsns sets Asns field to given value.

### HasAsns

`func (o *ApiCatalogProviderDetails) HasAsns() bool`

HasAsns returns a boolean if a field has been set.


### GetLocations

`func (o *ApiCatalogProviderDetails) GetLocations() []ProviderLocation`

GetLocations returns the Locations field if non-nil, zero value otherwise.

### GetLocationsOk

`func (o *ApiCatalogProviderDetails) GetLocationsOk() ([]ProviderLocation, bool)`

GetLocationsOk returns a tuple with the Locations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocations

`func (o *ApiCatalogProviderDetails) SetLocations(v []ProviderLocation)`

SetLocations sets Locations field to given value.

### HasLocations

`func (o *ApiCatalogProviderDetails) HasLocations() bool`

HasLocations returns a boolean if a field has been set.


### GetLinks

`func (o *ApiCatalogProviderDetails) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiCatalogProviderDetails) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiCatalogProviderDetails) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiCatalogProviderDetails) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


