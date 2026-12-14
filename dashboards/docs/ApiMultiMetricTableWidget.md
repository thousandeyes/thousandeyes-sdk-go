# ApiMultiMetricTableWidget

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
**Type** | **string** | Multi Metric Table widget type. | 
**CompareToPreviousValue** | Pointer to **bool** | Enables comparison of the current metric value with the previous value. | [optional] 
**RowGroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**SortBy** | Pointer to [**LegacyWidgetSortProperty**](LegacyWidgetSortProperty.md) |  | [optional] 
**SortDirection** | Pointer to [**LegacyWidgetSortDirection**](LegacyWidgetSortDirection.md) |  | [optional] 
**Limit** | Pointer to **int32** | Limit configured in the widget. | [optional] 
**MultiMetricColumns** | Pointer to [**[]ApiMultiMetricColumn**](ApiMultiMetricColumn.md) |  | [optional] 
**DataSource** | Pointer to [**MultiMetricsTableDatasource**](MultiMetricsTableDatasource.md) |  | [optional] 

## Methods

### NewApiMultiMetricTableWidget

`func NewApiMultiMetricTableWidget(type_ string) *ApiMultiMetricTableWidget`

NewApiMultiMetricTableWidget instantiates a new ApiMultiMetricTableWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiMultiMetricTableWidgetWithDefaults

`func NewApiMultiMetricTableWidgetWithDefaults() *ApiMultiMetricTableWidget`

NewApiMultiMetricTableWidgetWithDefaults instantiates a new ApiMultiMetricTableWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiMultiMetricTableWidget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiMultiMetricTableWidget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiMultiMetricTableWidget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiMultiMetricTableWidget) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiMultiMetricTableWidget) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiMultiMetricTableWidget) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiMultiMetricTableWidget) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiMultiMetricTableWidget) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetVisualMode

`func (o *ApiMultiMetricTableWidget) GetVisualMode() VisualMode`

GetVisualMode returns the VisualMode field if non-nil, zero value otherwise.

### GetVisualModeOk

`func (o *ApiMultiMetricTableWidget) GetVisualModeOk() (*VisualMode, bool)`

GetVisualModeOk returns a tuple with the VisualMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualMode

`func (o *ApiMultiMetricTableWidget) SetVisualMode(v VisualMode)`

SetVisualMode sets VisualMode field to given value.

### HasVisualMode

`func (o *ApiMultiMetricTableWidget) HasVisualMode() bool`

HasVisualMode returns a boolean if a field has been set.


### GetEmbedUrl

`func (o *ApiMultiMetricTableWidget) GetEmbedUrl() string`

GetEmbedUrl returns the EmbedUrl field if non-nil, zero value otherwise.

### GetEmbedUrlOk

`func (o *ApiMultiMetricTableWidget) GetEmbedUrlOk() (*string, bool)`

GetEmbedUrlOk returns a tuple with the EmbedUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedUrl

`func (o *ApiMultiMetricTableWidget) SetEmbedUrl(v string)`

SetEmbedUrl sets EmbedUrl field to given value.

### HasEmbedUrl

`func (o *ApiMultiMetricTableWidget) HasEmbedUrl() bool`

HasEmbedUrl returns a boolean if a field has been set.


### GetIsEmbedded

`func (o *ApiMultiMetricTableWidget) GetIsEmbedded() bool`

GetIsEmbedded returns the IsEmbedded field if non-nil, zero value otherwise.

### GetIsEmbeddedOk

`func (o *ApiMultiMetricTableWidget) GetIsEmbeddedOk() (*bool, bool)`

GetIsEmbeddedOk returns a tuple with the IsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEmbedded

`func (o *ApiMultiMetricTableWidget) SetIsEmbedded(v bool)`

SetIsEmbedded sets IsEmbedded field to given value.

### HasIsEmbedded

`func (o *ApiMultiMetricTableWidget) HasIsEmbedded() bool`

HasIsEmbedded returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiMultiMetricTableWidget) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiMultiMetricTableWidget) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiMultiMetricTableWidget) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiMultiMetricTableWidget) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiMultiMetricTableWidget) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiMultiMetricTableWidget) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiMultiMetricTableWidget) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiMultiMetricTableWidget) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiMultiMetricTableWidget) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiMultiMetricTableWidget) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiMultiMetricTableWidget) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiMultiMetricTableWidget) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiMultiMetricTableWidget) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiMultiMetricTableWidget) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiMultiMetricTableWidget) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiMultiMetricTableWidget) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiMultiMetricTableWidget) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiMultiMetricTableWidget) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiMultiMetricTableWidget) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiMultiMetricTableWidget) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiMultiMetricTableWidget) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiMultiMetricTableWidget) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiMultiMetricTableWidget) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiMultiMetricTableWidget) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiMultiMetricTableWidget) GetApiLink() string`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiMultiMetricTableWidget) GetApiLinkOk() (*string, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiMultiMetricTableWidget) SetApiLink(v string)`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiMultiMetricTableWidget) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiMultiMetricTableWidget) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiMultiMetricTableWidget) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiMultiMetricTableWidget) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiMultiMetricTableWidget) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiMultiMetricTableWidget) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiMultiMetricTableWidget) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiMultiMetricTableWidget) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiMultiMetricTableWidget) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *ApiMultiMetricTableWidget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiMultiMetricTableWidget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiMultiMetricTableWidget) SetType(v string)`

SetType sets Type field to given value.


### GetCompareToPreviousValue

`func (o *ApiMultiMetricTableWidget) GetCompareToPreviousValue() bool`

GetCompareToPreviousValue returns the CompareToPreviousValue field if non-nil, zero value otherwise.

### GetCompareToPreviousValueOk

`func (o *ApiMultiMetricTableWidget) GetCompareToPreviousValueOk() (*bool, bool)`

GetCompareToPreviousValueOk returns a tuple with the CompareToPreviousValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareToPreviousValue

`func (o *ApiMultiMetricTableWidget) SetCompareToPreviousValue(v bool)`

SetCompareToPreviousValue sets CompareToPreviousValue field to given value.

### HasCompareToPreviousValue

`func (o *ApiMultiMetricTableWidget) HasCompareToPreviousValue() bool`

HasCompareToPreviousValue returns a boolean if a field has been set.


### GetRowGroupBy

`func (o *ApiMultiMetricTableWidget) GetRowGroupBy() ApiAggregateProperty`

GetRowGroupBy returns the RowGroupBy field if non-nil, zero value otherwise.

### GetRowGroupByOk

`func (o *ApiMultiMetricTableWidget) GetRowGroupByOk() (*ApiAggregateProperty, bool)`

GetRowGroupByOk returns a tuple with the RowGroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRowGroupBy

`func (o *ApiMultiMetricTableWidget) SetRowGroupBy(v ApiAggregateProperty)`

SetRowGroupBy sets RowGroupBy field to given value.

### HasRowGroupBy

`func (o *ApiMultiMetricTableWidget) HasRowGroupBy() bool`

HasRowGroupBy returns a boolean if a field has been set.


### GetSortBy

`func (o *ApiMultiMetricTableWidget) GetSortBy() LegacyWidgetSortProperty`

GetSortBy returns the SortBy field if non-nil, zero value otherwise.

### GetSortByOk

`func (o *ApiMultiMetricTableWidget) GetSortByOk() (*LegacyWidgetSortProperty, bool)`

GetSortByOk returns a tuple with the SortBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortBy

`func (o *ApiMultiMetricTableWidget) SetSortBy(v LegacyWidgetSortProperty)`

SetSortBy sets SortBy field to given value.

### HasSortBy

`func (o *ApiMultiMetricTableWidget) HasSortBy() bool`

HasSortBy returns a boolean if a field has been set.


### GetSortDirection

`func (o *ApiMultiMetricTableWidget) GetSortDirection() LegacyWidgetSortDirection`

GetSortDirection returns the SortDirection field if non-nil, zero value otherwise.

### GetSortDirectionOk

`func (o *ApiMultiMetricTableWidget) GetSortDirectionOk() (*LegacyWidgetSortDirection, bool)`

GetSortDirectionOk returns a tuple with the SortDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortDirection

`func (o *ApiMultiMetricTableWidget) SetSortDirection(v LegacyWidgetSortDirection)`

SetSortDirection sets SortDirection field to given value.

### HasSortDirection

`func (o *ApiMultiMetricTableWidget) HasSortDirection() bool`

HasSortDirection returns a boolean if a field has been set.


### GetLimit

`func (o *ApiMultiMetricTableWidget) GetLimit() int32`

GetLimit returns the Limit field if non-nil, zero value otherwise.

### GetLimitOk

`func (o *ApiMultiMetricTableWidget) GetLimitOk() (*int32, bool)`

GetLimitOk returns a tuple with the Limit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLimit

`func (o *ApiMultiMetricTableWidget) SetLimit(v int32)`

SetLimit sets Limit field to given value.

### HasLimit

`func (o *ApiMultiMetricTableWidget) HasLimit() bool`

HasLimit returns a boolean if a field has been set.


### GetMultiMetricColumns

`func (o *ApiMultiMetricTableWidget) GetMultiMetricColumns() []ApiMultiMetricColumn`

GetMultiMetricColumns returns the MultiMetricColumns field if non-nil, zero value otherwise.

### GetMultiMetricColumnsOk

`func (o *ApiMultiMetricTableWidget) GetMultiMetricColumnsOk() ([]ApiMultiMetricColumn, bool)`

GetMultiMetricColumnsOk returns a tuple with the MultiMetricColumns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMultiMetricColumns

`func (o *ApiMultiMetricTableWidget) SetMultiMetricColumns(v []ApiMultiMetricColumn)`

SetMultiMetricColumns sets MultiMetricColumns field to given value.

### HasMultiMetricColumns

`func (o *ApiMultiMetricTableWidget) HasMultiMetricColumns() bool`

HasMultiMetricColumns returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiMultiMetricTableWidget) GetDataSource() MultiMetricsTableDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiMultiMetricTableWidget) GetDataSourceOk() (*MultiMetricsTableDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiMultiMetricTableWidget) SetDataSource(v MultiMetricsTableDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiMultiMetricTableWidget) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


