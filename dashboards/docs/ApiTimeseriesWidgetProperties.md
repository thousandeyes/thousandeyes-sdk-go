# ApiTimeseriesWidgetProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** | Time Series: Line widget type. | 
**ShowTimeseriesOverallBaseline** | Pointer to **bool** | Displays the overall baseline when set to &#x60;true&#x60;. | [optional] [default to false]
**GroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**IsTimeseriesOneChartPerLine** | Pointer to **bool** | Displays a separate chart for each line when set to &#x60;true&#x60;. | [optional] [default to false]
**ShowZoomSlider** | Pointer to **bool** | Displays the zoom slider on the time axis when set to &#x60;true&#x60;. | [optional] [default to false]
**DataSource** | Pointer to [**TimeseriesDatasource**](TimeseriesDatasource.md) |  | [optional] 

## Methods

### NewApiTimeseriesWidgetProperties

`func NewApiTimeseriesWidgetProperties(type_ string) *ApiTimeseriesWidgetProperties`

NewApiTimeseriesWidgetProperties instantiates a new ApiTimeseriesWidgetProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiTimeseriesWidgetPropertiesWithDefaults

`func NewApiTimeseriesWidgetPropertiesWithDefaults() *ApiTimeseriesWidgetProperties`

NewApiTimeseriesWidgetPropertiesWithDefaults instantiates a new ApiTimeseriesWidgetProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ApiTimeseriesWidgetProperties) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiTimeseriesWidgetProperties) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiTimeseriesWidgetProperties) SetType(v string)`

SetType sets Type field to given value.


### GetShowTimeseriesOverallBaseline

`func (o *ApiTimeseriesWidgetProperties) GetShowTimeseriesOverallBaseline() bool`

GetShowTimeseriesOverallBaseline returns the ShowTimeseriesOverallBaseline field if non-nil, zero value otherwise.

### GetShowTimeseriesOverallBaselineOk

`func (o *ApiTimeseriesWidgetProperties) GetShowTimeseriesOverallBaselineOk() (*bool, bool)`

GetShowTimeseriesOverallBaselineOk returns a tuple with the ShowTimeseriesOverallBaseline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowTimeseriesOverallBaseline

`func (o *ApiTimeseriesWidgetProperties) SetShowTimeseriesOverallBaseline(v bool)`

SetShowTimeseriesOverallBaseline sets ShowTimeseriesOverallBaseline field to given value.

### HasShowTimeseriesOverallBaseline

`func (o *ApiTimeseriesWidgetProperties) HasShowTimeseriesOverallBaseline() bool`

HasShowTimeseriesOverallBaseline returns a boolean if a field has been set.


### GetGroupBy

`func (o *ApiTimeseriesWidgetProperties) GetGroupBy() ApiAggregateProperty`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ApiTimeseriesWidgetProperties) GetGroupByOk() (*ApiAggregateProperty, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ApiTimeseriesWidgetProperties) SetGroupBy(v ApiAggregateProperty)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ApiTimeseriesWidgetProperties) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


### GetIsTimeseriesOneChartPerLine

`func (o *ApiTimeseriesWidgetProperties) GetIsTimeseriesOneChartPerLine() bool`

GetIsTimeseriesOneChartPerLine returns the IsTimeseriesOneChartPerLine field if non-nil, zero value otherwise.

### GetIsTimeseriesOneChartPerLineOk

`func (o *ApiTimeseriesWidgetProperties) GetIsTimeseriesOneChartPerLineOk() (*bool, bool)`

GetIsTimeseriesOneChartPerLineOk returns a tuple with the IsTimeseriesOneChartPerLine field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsTimeseriesOneChartPerLine

`func (o *ApiTimeseriesWidgetProperties) SetIsTimeseriesOneChartPerLine(v bool)`

SetIsTimeseriesOneChartPerLine sets IsTimeseriesOneChartPerLine field to given value.

### HasIsTimeseriesOneChartPerLine

`func (o *ApiTimeseriesWidgetProperties) HasIsTimeseriesOneChartPerLine() bool`

HasIsTimeseriesOneChartPerLine returns a boolean if a field has been set.


### GetShowZoomSlider

`func (o *ApiTimeseriesWidgetProperties) GetShowZoomSlider() bool`

GetShowZoomSlider returns the ShowZoomSlider field if non-nil, zero value otherwise.

### GetShowZoomSliderOk

`func (o *ApiTimeseriesWidgetProperties) GetShowZoomSliderOk() (*bool, bool)`

GetShowZoomSliderOk returns a tuple with the ShowZoomSlider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowZoomSlider

`func (o *ApiTimeseriesWidgetProperties) SetShowZoomSlider(v bool)`

SetShowZoomSlider sets ShowZoomSlider field to given value.

### HasShowZoomSlider

`func (o *ApiTimeseriesWidgetProperties) HasShowZoomSlider() bool`

HasShowZoomSlider returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiTimeseriesWidgetProperties) GetDataSource() TimeseriesDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiTimeseriesWidgetProperties) GetDataSourceOk() (*TimeseriesDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiTimeseriesWidgetProperties) SetDataSource(v TimeseriesDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiTimeseriesWidgetProperties) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


