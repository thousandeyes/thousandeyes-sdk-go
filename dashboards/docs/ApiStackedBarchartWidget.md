# ApiStackedBarchartWidget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Identifier of the widget. | [optional] [readonly] 
**Title** | Pointer to **string** | Title of the widget | [optional] 
**VisualMode** | Pointer to [**VisualMode**](VisualMode.md) |  | [optional] [default to "Full"]
**EmbedUrl** | Pointer to **string** | When &#x60;isEmbedded&#x60; is set to &#x60;true&#x60;, an &#x60;embedUrl&#x60; is provided. | [optional] [readonly] 
**IsEmbedded** | Pointer to **bool** | Set to &#x60;true&#x60; if widget is marked as embedded; otherwise, set to &#x60;false&#x60;. | [optional] 
**MetricGroup** | Pointer to [**MetricGroup**](MetricGroup.md) |  | [optional] 
**Direction** | Pointer to [**DashboardMetricDirection**](DashboardMetricDirection.md) |  | [optional] 
**Metric** | Pointer to [**DashboardMetric**](DashboardMetric.md) |  | [optional] 
**Filters** | Pointer to **map[string][]interface{}** | (Optional) Specifies the filters applied to the widget. When present, the &#x60;filters&#x60; property displays. Each filter object has two properties: &#x60;filterProperty&#x60; and &#x60;filterValue&#x60;. The &#x60;filterProperty&#x60; can be values like &#x60;AGENT&#x60;, &#x60;ENDPOINT_MACHINE_ID&#x60;, &#x60;TEST&#x60;, &#x60;MONITOR&#x60;, etc.  The &#x60;filterValue&#x60; represents an identifier array of the selected property. | [optional] 
**Measure** | Pointer to [**ApiWidgetMeasure**](ApiWidgetMeasure.md) |  | [optional] 
**FixedTimespan** | Pointer to [**ApiDuration**](ApiDuration.md) |  | [optional] 
**ApiLink** | Pointer to **string** |  | [optional] [readonly] 
**ShouldExcludeAlertSuppressionWindows** | Pointer to **bool** | Excludes alert suppression window data if set to &#x60;true&#x60;. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 
**Type** | **string** | Bar Chart: Stacked widget type. | 
**AxisGroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**SortBy** | Pointer to [**LegacyWidgetSortProperty**](LegacyWidgetSortProperty.md) |  | [optional] 
**SortDirection** | Pointer to [**LegacyWidgetSortDirection**](LegacyWidgetSortDirection.md) |  | [optional] 
**Limit** | Pointer to **int32** | Limit configured in the widget. | [optional] 
**ShowLabels** | Pointer to **bool** |  | [optional] 
**IsHorizontalBarChart** | Pointer to **bool** | Set to &#x60;true&#x60; to display bars horizontally in the widget. | [optional] 
**DataSource** | Pointer to [**StackedBarChartDatasource**](StackedBarChartDatasource.md) |  | [optional] 

## Methods

### NewApiStackedBarchartWidget

`func NewApiStackedBarchartWidget(type_ string) *ApiStackedBarchartWidget`

NewApiStackedBarchartWidget instantiates a new ApiStackedBarchartWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiStackedBarchartWidgetWithDefaults

`func NewApiStackedBarchartWidgetWithDefaults() *ApiStackedBarchartWidget`

NewApiStackedBarchartWidgetWithDefaults instantiates a new ApiStackedBarchartWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiStackedBarchartWidget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiStackedBarchartWidget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiStackedBarchartWidget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiStackedBarchartWidget) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiStackedBarchartWidget) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiStackedBarchartWidget) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiStackedBarchartWidget) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiStackedBarchartWidget) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetVisualMode

`func (o *ApiStackedBarchartWidget) GetVisualMode() VisualMode`

GetVisualMode returns the VisualMode field if non-nil, zero value otherwise.

### GetVisualModeOk

`func (o *ApiStackedBarchartWidget) GetVisualModeOk() (*VisualMode, bool)`

GetVisualModeOk returns a tuple with the VisualMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualMode

`func (o *ApiStackedBarchartWidget) SetVisualMode(v VisualMode)`

SetVisualMode sets VisualMode field to given value.

### HasVisualMode

`func (o *ApiStackedBarchartWidget) HasVisualMode() bool`

HasVisualMode returns a boolean if a field has been set.


### GetEmbedUrl

`func (o *ApiStackedBarchartWidget) GetEmbedUrl() string`

GetEmbedUrl returns the EmbedUrl field if non-nil, zero value otherwise.

### GetEmbedUrlOk

`func (o *ApiStackedBarchartWidget) GetEmbedUrlOk() (*string, bool)`

GetEmbedUrlOk returns a tuple with the EmbedUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedUrl

`func (o *ApiStackedBarchartWidget) SetEmbedUrl(v string)`

SetEmbedUrl sets EmbedUrl field to given value.

### HasEmbedUrl

`func (o *ApiStackedBarchartWidget) HasEmbedUrl() bool`

HasEmbedUrl returns a boolean if a field has been set.


### GetIsEmbedded

`func (o *ApiStackedBarchartWidget) GetIsEmbedded() bool`

GetIsEmbedded returns the IsEmbedded field if non-nil, zero value otherwise.

### GetIsEmbeddedOk

`func (o *ApiStackedBarchartWidget) GetIsEmbeddedOk() (*bool, bool)`

GetIsEmbeddedOk returns a tuple with the IsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEmbedded

`func (o *ApiStackedBarchartWidget) SetIsEmbedded(v bool)`

SetIsEmbedded sets IsEmbedded field to given value.

### HasIsEmbedded

`func (o *ApiStackedBarchartWidget) HasIsEmbedded() bool`

HasIsEmbedded returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiStackedBarchartWidget) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiStackedBarchartWidget) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiStackedBarchartWidget) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiStackedBarchartWidget) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiStackedBarchartWidget) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiStackedBarchartWidget) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiStackedBarchartWidget) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiStackedBarchartWidget) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiStackedBarchartWidget) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiStackedBarchartWidget) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiStackedBarchartWidget) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiStackedBarchartWidget) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiStackedBarchartWidget) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiStackedBarchartWidget) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiStackedBarchartWidget) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiStackedBarchartWidget) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiStackedBarchartWidget) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiStackedBarchartWidget) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiStackedBarchartWidget) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiStackedBarchartWidget) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiStackedBarchartWidget) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiStackedBarchartWidget) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiStackedBarchartWidget) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiStackedBarchartWidget) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiStackedBarchartWidget) GetApiLink() string`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiStackedBarchartWidget) GetApiLinkOk() (*string, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiStackedBarchartWidget) SetApiLink(v string)`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiStackedBarchartWidget) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiStackedBarchartWidget) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiStackedBarchartWidget) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiStackedBarchartWidget) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiStackedBarchartWidget) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiStackedBarchartWidget) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiStackedBarchartWidget) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiStackedBarchartWidget) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiStackedBarchartWidget) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *ApiStackedBarchartWidget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiStackedBarchartWidget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiStackedBarchartWidget) SetType(v string)`

SetType sets Type field to given value.


### GetAxisGroupBy

`func (o *ApiStackedBarchartWidget) GetAxisGroupBy() ApiAggregateProperty`

GetAxisGroupBy returns the AxisGroupBy field if non-nil, zero value otherwise.

### GetAxisGroupByOk

`func (o *ApiStackedBarchartWidget) GetAxisGroupByOk() (*ApiAggregateProperty, bool)`

GetAxisGroupByOk returns a tuple with the AxisGroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAxisGroupBy

`func (o *ApiStackedBarchartWidget) SetAxisGroupBy(v ApiAggregateProperty)`

SetAxisGroupBy sets AxisGroupBy field to given value.

### HasAxisGroupBy

`func (o *ApiStackedBarchartWidget) HasAxisGroupBy() bool`

HasAxisGroupBy returns a boolean if a field has been set.


### GetSortBy

`func (o *ApiStackedBarchartWidget) GetSortBy() LegacyWidgetSortProperty`

GetSortBy returns the SortBy field if non-nil, zero value otherwise.

### GetSortByOk

`func (o *ApiStackedBarchartWidget) GetSortByOk() (*LegacyWidgetSortProperty, bool)`

GetSortByOk returns a tuple with the SortBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortBy

`func (o *ApiStackedBarchartWidget) SetSortBy(v LegacyWidgetSortProperty)`

SetSortBy sets SortBy field to given value.

### HasSortBy

`func (o *ApiStackedBarchartWidget) HasSortBy() bool`

HasSortBy returns a boolean if a field has been set.


### GetSortDirection

`func (o *ApiStackedBarchartWidget) GetSortDirection() LegacyWidgetSortDirection`

GetSortDirection returns the SortDirection field if non-nil, zero value otherwise.

### GetSortDirectionOk

`func (o *ApiStackedBarchartWidget) GetSortDirectionOk() (*LegacyWidgetSortDirection, bool)`

GetSortDirectionOk returns a tuple with the SortDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortDirection

`func (o *ApiStackedBarchartWidget) SetSortDirection(v LegacyWidgetSortDirection)`

SetSortDirection sets SortDirection field to given value.

### HasSortDirection

`func (o *ApiStackedBarchartWidget) HasSortDirection() bool`

HasSortDirection returns a boolean if a field has been set.


### GetLimit

`func (o *ApiStackedBarchartWidget) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ApiStackedBarchartWidget) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ApiStackedBarchartWidget) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *ApiStackedBarchartWidget) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


### GetShowLabels

`func (o *ApiStackedBarchartWidget) GetShowLabels() bool`

GetShowLabels returns the ShowLabels field if non-nil, zero value otherwise.

### GetShowLabelsOk

`func (o *ApiStackedBarchartWidget) GetShowLabelsOk() (*bool, bool)`

GetShowLabelsOk returns a tuple with the ShowLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowLabels

`func (o *ApiStackedBarchartWidget) SetShowLabels(v bool)`

SetShowLabels sets ShowLabels field to given value.

### HasShowLabels

`func (o *ApiStackedBarchartWidget) HasShowLabels() bool`

HasShowLabels returns a boolean if a field has been set.


### GetIsHorizontalBarChart

`func (o *ApiStackedBarchartWidget) GetIsHorizontalBarChart() bool`

GetIsHorizontalBarChart returns the IsHorizontalBarChart field if non-nil, zero value otherwise.

### GetIsHorizontalBarChartOk

`func (o *ApiStackedBarchartWidget) GetIsHorizontalBarChartOk() (*bool, bool)`

GetIsHorizontalBarChartOk returns a tuple with the IsHorizontalBarChart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsHorizontalBarChart

`func (o *ApiStackedBarchartWidget) SetIsHorizontalBarChart(v bool)`

SetIsHorizontalBarChart sets IsHorizontalBarChart field to given value.

### HasIsHorizontalBarChart

`func (o *ApiStackedBarchartWidget) HasIsHorizontalBarChart() bool`

HasIsHorizontalBarChart returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiStackedBarchartWidget) GetDataSource() StackedBarChartDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiStackedBarchartWidget) GetDataSourceOk() (*StackedBarChartDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiStackedBarchartWidget) SetDataSource(v StackedBarChartDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiStackedBarchartWidget) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


