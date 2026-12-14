# ApiMultiMetricColumn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**DataSource** | Pointer to [**MultiMetricsTableDatasource**](MultiMetricsTableDatasource.md) |  | [optional] 
**MetricGroup** | Pointer to [**MetricGroup**](MetricGroup.md) |  | [optional] 
**Direction** | Pointer to [**DashboardMetricDirection**](DashboardMetricDirection.md) |  | [optional] 
**Metric** | Pointer to [**DashboardMetric**](DashboardMetric.md) |  | [optional] 
**Filters** | Pointer to **map[string][]interface{}** | (Optional) Specifies the filters applied to the widget. When present, the &#x60;filters&#x60; property displays. Each filter object has two properties: &#x60;filterProperty&#x60; and &#x60;filterValue&#x60;. The &#x60;filterProperty&#x60; can be values like &#x60;AGENT&#x60;, &#x60;ENDPOINT_MACHINE_ID&#x60;, &#x60;TEST&#x60;, &#x60;MONITOR&#x60;, etc.  The &#x60;filterValue&#x60; represents an identifier array of the selected property. | [optional] 
**Measure** | Pointer to [**ApiWidgetMeasure**](ApiWidgetMeasure.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiMultiMetricColumn

`func NewApiMultiMetricColumn() *ApiMultiMetricColumn`

NewApiMultiMetricColumn instantiates a new ApiMultiMetricColumn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiMultiMetricColumnWithDefaults

`func NewApiMultiMetricColumnWithDefaults() *ApiMultiMetricColumn`

NewApiMultiMetricColumnWithDefaults instantiates a new ApiMultiMetricColumn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiMultiMetricColumn) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiMultiMetricColumn) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiMultiMetricColumn) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiMultiMetricColumn) HasId() bool`

HasId returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiMultiMetricColumn) GetDataSource() MultiMetricsTableDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiMultiMetricColumn) GetDataSourceOk() (*MultiMetricsTableDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiMultiMetricColumn) SetDataSource(v MultiMetricsTableDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiMultiMetricColumn) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiMultiMetricColumn) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiMultiMetricColumn) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiMultiMetricColumn) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiMultiMetricColumn) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiMultiMetricColumn) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiMultiMetricColumn) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiMultiMetricColumn) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiMultiMetricColumn) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiMultiMetricColumn) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiMultiMetricColumn) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiMultiMetricColumn) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiMultiMetricColumn) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiMultiMetricColumn) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiMultiMetricColumn) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiMultiMetricColumn) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiMultiMetricColumn) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiMultiMetricColumn) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiMultiMetricColumn) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiMultiMetricColumn) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiMultiMetricColumn) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetLinks

`func (o *ApiMultiMetricColumn) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiMultiMetricColumn) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiMultiMetricColumn) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiMultiMetricColumn) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


