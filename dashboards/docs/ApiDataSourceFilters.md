# ApiDataSourceFilters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DataSourceId** | **string** | Types of data source. | 
**Filters** | [**[]ApiDataSourceFilter**](ApiDataSourceFilter.md) | List of different filter properties. | 

## Methods

### NewApiDataSourceFilters

`func NewApiDataSourceFilters(dataSourceId string, filters []ApiDataSourceFilter) *ApiDataSourceFilters`

NewApiDataSourceFilters instantiates a new ApiDataSourceFilters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDataSourceFiltersWithDefaults

`func NewApiDataSourceFiltersWithDefaults() *ApiDataSourceFilters`

NewApiDataSourceFiltersWithDefaults instantiates a new ApiDataSourceFilters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDataSourceId

`func (o *ApiDataSourceFilters) GetDataSourceId() string`

GetDataSourceId returns the DataSourceId field if non-nil, zero value otherwise.

### GetDataSourceIdOk

`func (o *ApiDataSourceFilters) GetDataSourceIdOk() (*string, bool)`

GetDataSourceIdOk returns a tuple with the DataSourceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSourceId

`func (o *ApiDataSourceFilters) SetDataSourceId(v string)`

SetDataSourceId sets DataSourceId field to given value.


### GetFilters

`func (o *ApiDataSourceFilters) GetFilters() []ApiDataSourceFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiDataSourceFilters) GetFiltersOk() ([]ApiDataSourceFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiDataSourceFilters) SetFilters(v []ApiDataSourceFilter)`

SetFilters sets Filters field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


