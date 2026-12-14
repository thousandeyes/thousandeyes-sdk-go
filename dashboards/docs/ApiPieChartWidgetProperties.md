# ApiPieChartWidgetProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Pie Chart widget type | 
**GroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**DataSource** | Pointer to [**PieChartDatasource**](PieChartDatasource.md) |  | [optional] 
**ShowSubmetrics** | Pointer to **NullableBool** | Controls how metrics with submetric components are displayed. If &#x60;true&#x60; (default), the widget displays one chart per group. If &#x60;false&#x60;, the widget displays all submetrics in a single chart. For metrics without submetric components, this field is ignored and returned as &#x60;null&#x60;. | [optional] [default to true]

## Methods

### NewApiPieChartWidgetProperties

`func NewApiPieChartWidgetProperties(type_ string) *ApiPieChartWidgetProperties`

NewApiPieChartWidgetProperties instantiates a new ApiPieChartWidgetProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiPieChartWidgetPropertiesWithDefaults

`func NewApiPieChartWidgetPropertiesWithDefaults() *ApiPieChartWidgetProperties`

NewApiPieChartWidgetPropertiesWithDefaults instantiates a new ApiPieChartWidgetProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ApiPieChartWidgetProperties) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiPieChartWidgetProperties) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiPieChartWidgetProperties) SetType(v string)`

SetType sets Type field to given value.


### GetGroupBy

`func (o *ApiPieChartWidgetProperties) GetGroupBy() ApiAggregateProperty`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ApiPieChartWidgetProperties) GetGroupByOk() (*ApiAggregateProperty, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ApiPieChartWidgetProperties) SetGroupBy(v ApiAggregateProperty)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ApiPieChartWidgetProperties) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiPieChartWidgetProperties) GetDataSource() PieChartDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiPieChartWidgetProperties) GetDataSourceOk() (*PieChartDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiPieChartWidgetProperties) SetDataSource(v PieChartDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiPieChartWidgetProperties) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.


### GetShowSubmetrics

`func (o *ApiPieChartWidgetProperties) GetShowSubmetrics() bool`

GetShowSubmetrics returns the ShowSubmetrics field if non-nil, zero value otherwise.

### GetShowSubmetricsOk

`func (o *ApiPieChartWidgetProperties) GetShowSubmetricsOk() (*bool, bool)`

GetShowSubmetricsOk returns a tuple with the ShowSubmetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowSubmetrics

`func (o *ApiPieChartWidgetProperties) SetShowSubmetrics(v bool)`

SetShowSubmetrics sets ShowSubmetrics field to given value.

### HasShowSubmetrics

`func (o *ApiPieChartWidgetProperties) HasShowSubmetrics() bool`

HasShowSubmetrics returns a boolean if a field has been set.

### SetShowSubmetricsNil

`func (o *ApiPieChartWidgetProperties) SetShowSubmetricsNil()`

SetShowSubmetricsNil sets the value for ShowSubmetrics to be an explicit nil

### UnsetShowSubmetrics

`func (o *ApiPieChartWidgetProperties) UnsetShowSubmetrics()`

UnsetShowSubmetrics ensures that no value is present for ShowSubmetrics, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


