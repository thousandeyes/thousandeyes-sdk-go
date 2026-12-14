# ApiCatalogProviderResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Providers** | Pointer to [**[]ApiCatalogProvider**](ApiCatalogProvider.md) | List of catalog providers. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiCatalogProviderResponse

`func NewApiCatalogProviderResponse() *ApiCatalogProviderResponse`

NewApiCatalogProviderResponse instantiates a new ApiCatalogProviderResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiCatalogProviderResponseWithDefaults

`func NewApiCatalogProviderResponseWithDefaults() *ApiCatalogProviderResponse`

NewApiCatalogProviderResponseWithDefaults instantiates a new ApiCatalogProviderResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProviders

`func (o *ApiCatalogProviderResponse) GetProviders() []ApiCatalogProvider`

GetProviders returns the Providers field if non-nil, zero value otherwise.

### GetProvidersOk

`func (o *ApiCatalogProviderResponse) GetProvidersOk() ([]ApiCatalogProvider, bool)`

GetProvidersOk returns a tuple with the Providers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProviders

`func (o *ApiCatalogProviderResponse) SetProviders(v []ApiCatalogProvider)`

SetProviders sets Providers field to given value.

### HasProviders

`func (o *ApiCatalogProviderResponse) HasProviders() bool`

HasProviders returns a boolean if a field has been set.


### GetLinks

`func (o *ApiCatalogProviderResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiCatalogProviderResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiCatalogProviderResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiCatalogProviderResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


