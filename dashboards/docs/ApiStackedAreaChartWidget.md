# ApiStackedAreaChartWidget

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
**MinScale** | Pointer to **float32** | Minimum scale configured in the widget. | [optional] 
**MaxScale** | Pointer to **float32** | Maximum scale configured in the widget. | [optional] 
**Unit** | Pointer to [**ApiWidgetFixedYScalePrefix**](ApiWidgetFixedYScalePrefix.md) |  | [optional] 
**Type** | **string** | Time Series: Stacked Area widget type | 
**GroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**DataSource** | Pointer to [**StackedAreaChartDatasource**](StackedAreaChartDatasource.md) |  | [optional] 
**ShowSubmetrics** | Pointer to **NullableBool** | Controls how metrics with submetric components are displayed. If &#x60;true&#x60; (default), the widget displays one chart per group. If &#x60;false&#x60;, the widget displays all submetrics in a single chart. For metrics without submetric components, this field is ignored and returned as &#x60;null&#x60;. | [optional] [default to true]

## Methods

### NewApiStackedAreaChartWidget

`func NewApiStackedAreaChartWidget(type_ string) *ApiStackedAreaChartWidget`

NewApiStackedAreaChartWidget instantiates a new ApiStackedAreaChartWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiStackedAreaChartWidgetWithDefaults

`func NewApiStackedAreaChartWidgetWithDefaults() *ApiStackedAreaChartWidget`

NewApiStackedAreaChartWidgetWithDefaults instantiates a new ApiStackedAreaChartWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiStackedAreaChartWidget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiStackedAreaChartWidget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiStackedAreaChartWidget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiStackedAreaChartWidget) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiStackedAreaChartWidget) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiStackedAreaChartWidget) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiStackedAreaChartWidget) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiStackedAreaChartWidget) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetVisualMode

`func (o *ApiStackedAreaChartWidget) GetVisualMode() VisualMode`

GetVisualMode returns the VisualMode field if non-nil, zero value otherwise.

### GetVisualModeOk

`func (o *ApiStackedAreaChartWidget) GetVisualModeOk() (*VisualMode, bool)`

GetVisualModeOk returns a tuple with the VisualMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualMode

`func (o *ApiStackedAreaChartWidget) SetVisualMode(v VisualMode)`

SetVisualMode sets VisualMode field to given value.

### HasVisualMode

`func (o *ApiStackedAreaChartWidget) HasVisualMode() bool`

HasVisualMode returns a boolean if a field has been set.


### GetEmbedUrl

`func (o *ApiStackedAreaChartWidget) GetEmbedUrl() string`

GetEmbedUrl returns the EmbedUrl field if non-nil, zero value otherwise.

### GetEmbedUrlOk

`func (o *ApiStackedAreaChartWidget) GetEmbedUrlOk() (*string, bool)`

GetEmbedUrlOk returns a tuple with the EmbedUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedUrl

`func (o *ApiStackedAreaChartWidget) SetEmbedUrl(v string)`

SetEmbedUrl sets EmbedUrl field to given value.

### HasEmbedUrl

`func (o *ApiStackedAreaChartWidget) HasEmbedUrl() bool`

HasEmbedUrl returns a boolean if a field has been set.


### GetIsEmbedded

`func (o *ApiStackedAreaChartWidget) GetIsEmbedded() bool`

GetIsEmbedded returns the IsEmbedded field if non-nil, zero value otherwise.

### GetIsEmbeddedOk

`func (o *ApiStackedAreaChartWidget) GetIsEmbeddedOk() (*bool, bool)`

GetIsEmbeddedOk returns a tuple with the IsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEmbedded

`func (o *ApiStackedAreaChartWidget) SetIsEmbedded(v bool)`

SetIsEmbedded sets IsEmbedded field to given value.

### HasIsEmbedded

`func (o *ApiStackedAreaChartWidget) HasIsEmbedded() bool`

HasIsEmbedded returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiStackedAreaChartWidget) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiStackedAreaChartWidget) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiStackedAreaChartWidget) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiStackedAreaChartWidget) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiStackedAreaChartWidget) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiStackedAreaChartWidget) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiStackedAreaChartWidget) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiStackedAreaChartWidget) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiStackedAreaChartWidget) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiStackedAreaChartWidget) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiStackedAreaChartWidget) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiStackedAreaChartWidget) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiStackedAreaChartWidget) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiStackedAreaChartWidget) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiStackedAreaChartWidget) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiStackedAreaChartWidget) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiStackedAreaChartWidget) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiStackedAreaChartWidget) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiStackedAreaChartWidget) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiStackedAreaChartWidget) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiStackedAreaChartWidget) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiStackedAreaChartWidget) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiStackedAreaChartWidget) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiStackedAreaChartWidget) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiStackedAreaChartWidget) GetApiLink() string`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiStackedAreaChartWidget) GetApiLinkOk() (*string, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiStackedAreaChartWidget) SetApiLink(v string)`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiStackedAreaChartWidget) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiStackedAreaChartWidget) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiStackedAreaChartWidget) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiStackedAreaChartWidget) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiStackedAreaChartWidget) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiStackedAreaChartWidget) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiStackedAreaChartWidget) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiStackedAreaChartWidget) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiStackedAreaChartWidget) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetMinScale

`func (o *ApiStackedAreaChartWidget) GetMinScale() float32`

GetMinScale returns the MinScale field if non-nil, zero value otherwise.

### GetMinScaleOk

`func (o *ApiStackedAreaChartWidget) GetMinScaleOk() (*float32, bool)`

GetMinScaleOk returns a tuple with the MinScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinScale

`func (o *ApiStackedAreaChartWidget) SetMinScale(v float32)`

SetMinScale sets MinScale field to given value.

### HasMinScale

`func (o *ApiStackedAreaChartWidget) HasMinScale() bool`

HasMinScale returns a boolean if a field has been set.


### GetMaxScale

`func (o *ApiStackedAreaChartWidget) GetMaxScale() float32`

GetMaxScale returns the MaxScale field if non-nil, zero value otherwise.

### GetMaxScaleOk

`func (o *ApiStackedAreaChartWidget) GetMaxScaleOk() (*float32, bool)`

GetMaxScaleOk returns a tuple with the MaxScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxScale

`func (o *ApiStackedAreaChartWidget) SetMaxScale(v float32)`

SetMaxScale sets MaxScale field to given value.

### HasMaxScale

`func (o *ApiStackedAreaChartWidget) HasMaxScale() bool`

HasMaxScale returns a boolean if a field has been set.


### GetUnit

`func (o *ApiStackedAreaChartWidget) GetUnit() ApiWidgetFixedYScalePrefix`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *ApiStackedAreaChartWidget) GetUnitOk() (*ApiWidgetFixedYScalePrefix, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *ApiStackedAreaChartWidget) SetUnit(v ApiWidgetFixedYScalePrefix)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *ApiStackedAreaChartWidget) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


### GetType

`func (o *ApiStackedAreaChartWidget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiStackedAreaChartWidget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiStackedAreaChartWidget) SetType(v string)`

SetType sets Type field to given value.


### GetGroupBy

`func (o *ApiStackedAreaChartWidget) GetGroupBy() ApiAggregateProperty`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ApiStackedAreaChartWidget) GetGroupByOk() (*ApiAggregateProperty, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ApiStackedAreaChartWidget) SetGroupBy(v ApiAggregateProperty)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ApiStackedAreaChartWidget) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiStackedAreaChartWidget) GetDataSource() StackedAreaChartDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiStackedAreaChartWidget) GetDataSourceOk() (*StackedAreaChartDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiStackedAreaChartWidget) SetDataSource(v StackedAreaChartDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiStackedAreaChartWidget) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.


### GetShowSubmetrics

`func (o *ApiStackedAreaChartWidget) GetShowSubmetrics() bool`

GetShowSubmetrics returns the ShowSubmetrics field if non-nil, zero value otherwise.

### GetShowSubmetricsOk

`func (o *ApiStackedAreaChartWidget) GetShowSubmetricsOk() (*bool, bool)`

GetShowSubmetricsOk returns a tuple with the ShowSubmetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShowSubmetrics

`func (o *ApiStackedAreaChartWidget) SetShowSubmetrics(v bool)`

SetShowSubmetrics sets ShowSubmetrics field to given value.

### HasShowSubmetrics

`func (o *ApiStackedAreaChartWidget) HasShowSubmetrics() bool`

HasShowSubmetrics returns a boolean if a field has been set.

### SetShowSubmetricsNil

`func (o *ApiStackedAreaChartWidget) SetShowSubmetricsNil()`

SetShowSubmetricsNil sets the value for ShowSubmetrics to be an explicit nil

### UnsetShowSubmetrics

`func (o *ApiStackedAreaChartWidget) UnsetShowSubmetrics()`

UnsetShowSubmetrics ensures that no value is present for ShowSubmetrics, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


