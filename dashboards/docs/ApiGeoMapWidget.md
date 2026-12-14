# ApiGeoMapWidget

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
**Type** | **string** | Map widget type. | 
**GroupBy** | Pointer to [**ApiAggregateProperty**](ApiAggregateProperty.md) |  | [optional] 
**IsGeoMapPerTest** | Pointer to **bool** | Indicates whether a separate map is displayed for each test within the widget. When set to true, individual maps are generated. | [optional] 
**SortBy** | Pointer to [**LegacyWidgetSortProperty**](LegacyWidgetSortProperty.md) |  | [optional] 
**SortDirection** | Pointer to [**LegacyWidgetSortDirection**](LegacyWidgetSortDirection.md) |  | [optional] 
**DataSource** | Pointer to [**GeoMapDatasource**](GeoMapDatasource.md) |  | [optional] 

## Methods

### NewApiGeoMapWidget

`func NewApiGeoMapWidget(type_ string) *ApiGeoMapWidget`

NewApiGeoMapWidget instantiates a new ApiGeoMapWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiGeoMapWidgetWithDefaults

`func NewApiGeoMapWidgetWithDefaults() *ApiGeoMapWidget`

NewApiGeoMapWidgetWithDefaults instantiates a new ApiGeoMapWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiGeoMapWidget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiGeoMapWidget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiGeoMapWidget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiGeoMapWidget) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiGeoMapWidget) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiGeoMapWidget) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiGeoMapWidget) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiGeoMapWidget) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetVisualMode

`func (o *ApiGeoMapWidget) GetVisualMode() VisualMode`

GetVisualMode returns the VisualMode field if non-nil, zero value otherwise.

### GetVisualModeOk

`func (o *ApiGeoMapWidget) GetVisualModeOk() (*VisualMode, bool)`

GetVisualModeOk returns a tuple with the VisualMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualMode

`func (o *ApiGeoMapWidget) SetVisualMode(v VisualMode)`

SetVisualMode sets VisualMode field to given value.

### HasVisualMode

`func (o *ApiGeoMapWidget) HasVisualMode() bool`

HasVisualMode returns a boolean if a field has been set.


### GetEmbedUrl

`func (o *ApiGeoMapWidget) GetEmbedUrl() string`

GetEmbedUrl returns the EmbedUrl field if non-nil, zero value otherwise.

### GetEmbedUrlOk

`func (o *ApiGeoMapWidget) GetEmbedUrlOk() (*string, bool)`

GetEmbedUrlOk returns a tuple with the EmbedUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedUrl

`func (o *ApiGeoMapWidget) SetEmbedUrl(v string)`

SetEmbedUrl sets EmbedUrl field to given value.

### HasEmbedUrl

`func (o *ApiGeoMapWidget) HasEmbedUrl() bool`

HasEmbedUrl returns a boolean if a field has been set.


### GetIsEmbedded

`func (o *ApiGeoMapWidget) GetIsEmbedded() bool`

GetIsEmbedded returns the IsEmbedded field if non-nil, zero value otherwise.

### GetIsEmbeddedOk

`func (o *ApiGeoMapWidget) GetIsEmbeddedOk() (*bool, bool)`

GetIsEmbeddedOk returns a tuple with the IsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEmbedded

`func (o *ApiGeoMapWidget) SetIsEmbedded(v bool)`

SetIsEmbedded sets IsEmbedded field to given value.

### HasIsEmbedded

`func (o *ApiGeoMapWidget) HasIsEmbedded() bool`

HasIsEmbedded returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiGeoMapWidget) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiGeoMapWidget) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiGeoMapWidget) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiGeoMapWidget) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiGeoMapWidget) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiGeoMapWidget) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiGeoMapWidget) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiGeoMapWidget) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiGeoMapWidget) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiGeoMapWidget) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiGeoMapWidget) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiGeoMapWidget) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiGeoMapWidget) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiGeoMapWidget) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiGeoMapWidget) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiGeoMapWidget) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiGeoMapWidget) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiGeoMapWidget) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiGeoMapWidget) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiGeoMapWidget) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiGeoMapWidget) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiGeoMapWidget) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiGeoMapWidget) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiGeoMapWidget) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiGeoMapWidget) GetApiLink() string`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiGeoMapWidget) GetApiLinkOk() (*string, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiGeoMapWidget) SetApiLink(v string)`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiGeoMapWidget) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiGeoMapWidget) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiGeoMapWidget) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiGeoMapWidget) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiGeoMapWidget) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiGeoMapWidget) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiGeoMapWidget) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiGeoMapWidget) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiGeoMapWidget) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetMinScale

`func (o *ApiGeoMapWidget) GetMinScale() float32`

GetMinScale returns the MinScale field if non-nil, zero value otherwise.

### GetMinScaleOk

`func (o *ApiGeoMapWidget) GetMinScaleOk() (*float32, bool)`

GetMinScaleOk returns a tuple with the MinScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinScale

`func (o *ApiGeoMapWidget) SetMinScale(v float32)`

SetMinScale sets MinScale field to given value.

### HasMinScale

`func (o *ApiGeoMapWidget) HasMinScale() bool`

HasMinScale returns a boolean if a field has been set.


### GetMaxScale

`func (o *ApiGeoMapWidget) GetMaxScale() float32`

GetMaxScale returns the MaxScale field if non-nil, zero value otherwise.

### GetMaxScaleOk

`func (o *ApiGeoMapWidget) GetMaxScaleOk() (*float32, bool)`

GetMaxScaleOk returns a tuple with the MaxScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxScale

`func (o *ApiGeoMapWidget) SetMaxScale(v float32)`

SetMaxScale sets MaxScale field to given value.

### HasMaxScale

`func (o *ApiGeoMapWidget) HasMaxScale() bool`

HasMaxScale returns a boolean if a field has been set.


### GetUnit

`func (o *ApiGeoMapWidget) GetUnit() ApiWidgetFixedYScalePrefix`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *ApiGeoMapWidget) GetUnitOk() (*ApiWidgetFixedYScalePrefix, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *ApiGeoMapWidget) SetUnit(v ApiWidgetFixedYScalePrefix)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *ApiGeoMapWidget) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


### GetType

`func (o *ApiGeoMapWidget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiGeoMapWidget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiGeoMapWidget) SetType(v string)`

SetType sets Type field to given value.


### GetGroupBy

`func (o *ApiGeoMapWidget) GetGroupBy() ApiAggregateProperty`

GetGroupBy returns the GroupBy field if non-nil, zero value otherwise.

### GetGroupByOk

`func (o *ApiGeoMapWidget) GetGroupByOk() (*ApiAggregateProperty, bool)`

GetGroupByOk returns a tuple with the GroupBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupBy

`func (o *ApiGeoMapWidget) SetGroupBy(v ApiAggregateProperty)`

SetGroupBy sets GroupBy field to given value.

### HasGroupBy

`func (o *ApiGeoMapWidget) HasGroupBy() bool`

HasGroupBy returns a boolean if a field has been set.


### GetIsGeoMapPerTest

`func (o *ApiGeoMapWidget) GetIsGeoMapPerTest() bool`

GetIsGeoMapPerTest returns the IsGeoMapPerTest field if non-nil, zero value otherwise.

### GetIsGeoMapPerTestOk

`func (o *ApiGeoMapWidget) GetIsGeoMapPerTestOk() (*bool, bool)`

GetIsGeoMapPerTestOk returns a tuple with the IsGeoMapPerTest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGeoMapPerTest

`func (o *ApiGeoMapWidget) SetIsGeoMapPerTest(v bool)`

SetIsGeoMapPerTest sets IsGeoMapPerTest field to given value.

### HasIsGeoMapPerTest

`func (o *ApiGeoMapWidget) HasIsGeoMapPerTest() bool`

HasIsGeoMapPerTest returns a boolean if a field has been set.


### GetSortBy

`func (o *ApiGeoMapWidget) GetSortBy() LegacyWidgetSortProperty`

GetSortBy returns the SortBy field if non-nil, zero value otherwise.

### GetSortByOk

`func (o *ApiGeoMapWidget) GetSortByOk() (*LegacyWidgetSortProperty, bool)`

GetSortByOk returns a tuple with the SortBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortBy

`func (o *ApiGeoMapWidget) SetSortBy(v LegacyWidgetSortProperty)`

SetSortBy sets SortBy field to given value.

### HasSortBy

`func (o *ApiGeoMapWidget) HasSortBy() bool`

HasSortBy returns a boolean if a field has been set.


### GetSortDirection

`func (o *ApiGeoMapWidget) GetSortDirection() LegacyWidgetSortDirection`

GetSortDirection returns the SortDirection field if non-nil, zero value otherwise.

### GetSortDirectionOk

`func (o *ApiGeoMapWidget) GetSortDirectionOk() (*LegacyWidgetSortDirection, bool)`

GetSortDirectionOk returns a tuple with the SortDirection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSortDirection

`func (o *ApiGeoMapWidget) SetSortDirection(v LegacyWidgetSortDirection)`

SetSortDirection sets SortDirection field to given value.

### HasSortDirection

`func (o *ApiGeoMapWidget) HasSortDirection() bool`

HasSortDirection returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiGeoMapWidget) GetDataSource() GeoMapDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiGeoMapWidget) GetDataSourceOk() (*GeoMapDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiGeoMapWidget) SetDataSource(v GeoMapDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiGeoMapWidget) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


