# ApiGroupedBarchartWidget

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
**Type** | **string** | Bar Chart: Grouped widget type. | 
**GroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**AxisGroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**SortBy** | Pointer to [**LegacyWidgetSortProperty**](LegacyWidgetSortProperty.md) |  | [optional] 
**SortDirection** | Pointer to [**LegacyWidgetSortDirection**](LegacyWidgetSortDirection.md) |  | [optional] 
**Limit** | Pointer to **int32** | Limit configured in the widget. | [optional] 
**ShowLabels** | Pointer to **bool** | Displays labels on each bar when set to &#x60;true&#x60;. | [optional] 
**IsHorizontalBarChart** | Pointer to **bool** |  | [optional] 
**DataSource** | Pointer to [**GroupedBarChartDatasource**](GroupedBarChartDatasource.md) |  | [optional] 

## Methods

### NewApiGroupedBarchartWidget

`func NewApiGroupedBarchartWidget(type_ string) *ApiGroupedBarchartWidget`

NewApiGroupedBarchartWidget instantiates a new ApiGroupedBarchartWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiGroupedBarchartWidgetWithDefaults

`func NewApiGroupedBarchartWidgetWithDefaults() *ApiGroupedBarchartWidget`

NewApiGroupedBarchartWidgetWithDefaults instantiates a new ApiGroupedBarchartWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiGroupedBarchartWidget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiGroupedBarchartWidget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiGroupedBarchartWidget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiGroupedBarchartWidget) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiGroupedBarchartWidget) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiGroupedBarchartWidget) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiGroupedBarchartWidget) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiGroupedBarchartWidget) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetVisualMode

`func (o *ApiGroupedBarchartWidget) GetVisualMode() VisualMode`

GetVisualMode returns the VisualMode field if non-nil, zero value otherwise.

### GetVisualModeOk

`func (o *ApiGroupedBarchartWidget) GetVisualModeOk() (*VisualMode, bool)`

GetVisualModeOk returns a tuple with the VisualMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualMode

`func (o *ApiGroupedBarchartWidget) SetVisualMode(v VisualMode)`

SetVisualMode sets VisualMode field to given value.

### HasVisualMode

`func (o *ApiGroupedBarchartWidget) HasVisualMode() bool`

HasVisualMode returns a boolean if a field has been set.


### GetEmbedUrl

`func (o *ApiGroupedBarchartWidget) GetEmbedUrl() string`

GetEmbedUrl returns the EmbedUrl field if non-nil, zero value otherwise.

### GetEmbedUrlOk

`func (o *ApiGroupedBarchartWidget) GetEmbedUrlOk() (*string, bool)`

GetEmbedUrlOk returns a tuple with the EmbedUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedUrl

`func (o *ApiGroupedBarchartWidget) SetEmbedUrl(v string)`

SetEmbedUrl sets EmbedUrl field to given value.

### HasEmbedUrl

`func (o *ApiGroupedBarchartWidget) HasEmbedUrl() bool`

HasEmbedUrl returns a boolean if a field has been set.


### GetIsEmbedded

`func (o *ApiGroupedBarchartWidget) GetIsEmbedded() bool`

GetIsEmbedded returns the IsEmbedded field if non-nil, zero value otherwise.

### GetIsEmbeddedOk

`func (o *ApiGroupedBarchartWidget) GetIsEmbeddedOk() (*bool, bool)`

GetIsEmbeddedOk returns a tuple with the IsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEmbedded

`func (o *ApiGroupedBarchartWidget) SetIsEmbedded(v bool)`

SetIsEmbedded sets IsEmbedded field to given value.

### HasIsEmbedded

`func (o *ApiGroupedBarchartWidget) HasIsEmbedded() bool`

HasIsEmbedded returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiGroupedBarchartWidget) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiGroupedBarchartWidget) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiGroupedBarchartWidget) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiGroupedBarchartWidget) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiGroupedBarchartWidget) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiGroupedBarchartWidget) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiGroupedBarchartWidget) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiGroupedBarchartWidget) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiGroupedBarchartWidget) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiGroupedBarchartWidget) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiGroupedBarchartWidget) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiGroupedBarchartWidget) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiGroupedBarchartWidget) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiGroupedBarchartWidget) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiGroupedBarchartWidget) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiGroupedBarchartWidget) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiGroupedBarchartWidget) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiGroupedBarchartWidget) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiGroupedBarchartWidget) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiGroupedBarchartWidget) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiGroupedBarchartWidget) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiGroupedBarchartWidget) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiGroupedBarchartWidget) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiGroupedBarchartWidget) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiGroupedBarchartWidget) GetApiLink() string`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiGroupedBarchartWidget) GetApiLinkOk() (*string, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiGroupedBarchartWidget) SetApiLink(v string)`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiGroupedBarchartWidget) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiGroupedBarchartWidget) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiGroupedBarchartWidget) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiGroupedBarchartWidget) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiGroupedBarchartWidget) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiGroupedBarchartWidget) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiGroupedBarchartWidget) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiGroupedBarchartWidget) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiGroupedBarchartWidget) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *ApiGroupedBarchartWidget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiGroupedBarchartWidget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiGroupedBarchartWidget) SetType(v string)`

SetType sets Type field to given value.


### GetGroupBy

`func (o *ApiGroupedBarchartWidget) GetGroupBy() ApiAggregateProperty`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ApiGroupedBarchartWidget) GetGroupByOk() (*ApiAggregateProperty, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ApiGroupedBarchartWidget) SetGroupBy(v ApiAggregateProperty)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ApiGroupedBarchartWidget) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


### GetAxisGroupBy

`func (o *ApiGroupedBarchartWidget) GetAxisGroupBy() ApiAggregateProperty`

GetAxisGroupBy returns the AxisGroupBy field if non-nil, zero value otherwise.

### GetAxisGroupByOk

`func (o *ApiGroupedBarchartWidget) GetAxisGroupByOk() (*ApiAggregateProperty, bool)`

GetAxisGroupByOk returns a tuple with the AxisGroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAxisGroupBy

`func (o *ApiGroupedBarchartWidget) SetAxisGroupBy(v ApiAggregateProperty)`

SetAxisGroupBy sets AxisGroupBy field to given value.

### HasAxisGroupBy

`func (o *ApiGroupedBarchartWidget) HasAxisGroupBy() bool`

HasAxisGroupBy returns a boolean if a field has been set.


### GetSortBy

`func (o *ApiGroupedBarchartWidget) GetSortBy() LegacyWidgetSortProperty`

GetSortBy returns the SortBy field if non-nil, zero value otherwise.

### GetSortByOk

`func (o *ApiGroupedBarchartWidget) GetSortByOk() (*LegacyWidgetSortProperty, bool)`

GetSortByOk returns a tuple with the SortBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortBy

`func (o *ApiGroupedBarchartWidget) SetSortBy(v LegacyWidgetSortProperty)`

SetSortBy sets SortBy field to given value.

### HasSortBy

`func (o *ApiGroupedBarchartWidget) HasSortBy() bool`

HasSortBy returns a boolean if a field has been set.


### GetSortDirection

`func (o *ApiGroupedBarchartWidget) GetSortDirection() LegacyWidgetSortDirection`

GetSortDirection returns the SortDirection field if non-nil, zero value otherwise.

### GetSortDirectionOk

`func (o *ApiGroupedBarchartWidget) GetSortDirectionOk() (*LegacyWidgetSortDirection, bool)`

GetSortDirectionOk returns a tuple with the SortDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortDirection

`func (o *ApiGroupedBarchartWidget) SetSortDirection(v LegacyWidgetSortDirection)`

SetSortDirection sets SortDirection field to given value.

### HasSortDirection

`func (o *ApiGroupedBarchartWidget) HasSortDirection() bool`

HasSortDirection returns a boolean if a field has been set.


### GetLimit

`func (o *ApiGroupedBarchartWidget) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ApiGroupedBarchartWidget) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ApiGroupedBarchartWidget) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *ApiGroupedBarchartWidget) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


### GetShowLabels

`func (o *ApiGroupedBarchartWidget) GetShowLabels() bool`

GetShowLabels returns the ShowLabels field if non-nil, zero value otherwise.

### GetShowLabelsOk

`func (o *ApiGroupedBarchartWidget) GetShowLabelsOk() (*bool, bool)`

GetShowLabelsOk returns a tuple with the ShowLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowLabels

`func (o *ApiGroupedBarchartWidget) SetShowLabels(v bool)`

SetShowLabels sets ShowLabels field to given value.

### HasShowLabels

`func (o *ApiGroupedBarchartWidget) HasShowLabels() bool`

HasShowLabels returns a boolean if a field has been set.


### GetIsHorizontalBarChart

`func (o *ApiGroupedBarchartWidget) GetIsHorizontalBarChart() bool`

GetIsHorizontalBarChart returns the IsHorizontalBarChart field if non-nil, zero value otherwise.

### GetIsHorizontalBarChartOk

`func (o *ApiGroupedBarchartWidget) GetIsHorizontalBarChartOk() (*bool, bool)`

GetIsHorizontalBarChartOk returns a tuple with the IsHorizontalBarChart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsHorizontalBarChart

`func (o *ApiGroupedBarchartWidget) SetIsHorizontalBarChart(v bool)`

SetIsHorizontalBarChart sets IsHorizontalBarChart field to given value.

### HasIsHorizontalBarChart

`func (o *ApiGroupedBarchartWidget) HasIsHorizontalBarChart() bool`

HasIsHorizontalBarChart returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiGroupedBarchartWidget) GetDataSource() GroupedBarChartDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiGroupedBarchartWidget) GetDataSourceOk() (*GroupedBarChartDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiGroupedBarchartWidget) SetDataSource(v GroupedBarChartDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiGroupedBarchartWidget) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


