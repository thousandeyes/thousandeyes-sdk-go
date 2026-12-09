# ApiDataSourceFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**FilterId** | **string** | Data source property to filter by. | 
**Values** | **[]string** | Values to filter by based on the specified &#x60;filterId&#x60;. | 
**MetricIds** | **[]string** | Dashboard metric associated with the filter property. | 

## Methods

### NewApiDataSourceFilter

`func NewApiDataSourceFilter(filterId string, values []string, metricIds []string) *ApiDataSourceFilter`

NewApiDataSourceFilter instantiates a new ApiDataSourceFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDataSourceFilterWithDefaults

`func NewApiDataSourceFilterWithDefaults() *ApiDataSourceFilter`

NewApiDataSourceFilterWithDefaults instantiates a new ApiDataSourceFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilterId

`func (o *ApiDataSourceFilter) GetFilterId() string`

GetFilterId returns the FilterId field if non-nil, zero value otherwise.

### GetFilterIdOk

`func (o *ApiDataSourceFilter) GetFilterIdOk() (*string, bool)`

GetFilterIdOk returns a tuple with the FilterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilterId

`func (o *ApiDataSourceFilter) SetFilterId(v string)`

SetFilterId sets FilterId field to given value.


### GetValues

`func (o *ApiDataSourceFilter) GetValues() []string`

GetValues returns the Values field if non-nil, zero value otherwise.

### GetValuesOk

`func (o *ApiDataSourceFilter) GetValuesOk() ([]string, bool)`

GetValuesOk returns a tuple with the Values field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValues

`func (o *ApiDataSourceFilter) SetValues(v []string)`

SetValues sets Values field to given value.


### GetMetricIds

`func (o *ApiDataSourceFilter) GetMetricIds() []string`

GetMetricIds returns the MetricIds field if non-nil, zero value otherwise.

### GetMetricIdsOk

`func (o *ApiDataSourceFilter) GetMetricIdsOk() ([]string, bool)`

GetMetricIdsOk returns a tuple with the MetricIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricIds

`func (o *ApiDataSourceFilter) SetMetricIds(v []string)`

SetMetricIds sets MetricIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


