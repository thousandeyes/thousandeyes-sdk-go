# ApiNumbersCardWidget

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
**Type** | **string** | Number widget type. | 
**NumberCards** | Pointer to [**[]ApiNumbersCard**](ApiNumbersCard.md) |  | [optional] 
**DataSource** | Pointer to [**NumbersCardDatasource**](NumbersCardDatasource.md) |  | [optional] 

## Methods

### NewApiNumbersCardWidget

`func NewApiNumbersCardWidget(type_ string) *ApiNumbersCardWidget`

NewApiNumbersCardWidget instantiates a new ApiNumbersCardWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiNumbersCardWidgetWithDefaults

`func NewApiNumbersCardWidgetWithDefaults() *ApiNumbersCardWidget`

NewApiNumbersCardWidgetWithDefaults instantiates a new ApiNumbersCardWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiNumbersCardWidget) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiNumbersCardWidget) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiNumbersCardWidget) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiNumbersCardWidget) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiNumbersCardWidget) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiNumbersCardWidget) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiNumbersCardWidget) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiNumbersCardWidget) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetVisualMode

`func (o *ApiNumbersCardWidget) GetVisualMode() VisualMode`

GetVisualMode returns the VisualMode field if non-nil, zero value otherwise.

### GetVisualModeOk

`func (o *ApiNumbersCardWidget) GetVisualModeOk() (*VisualMode, bool)`

GetVisualModeOk returns a tuple with the VisualMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisualMode

`func (o *ApiNumbersCardWidget) SetVisualMode(v VisualMode)`

SetVisualMode sets VisualMode field to given value.

### HasVisualMode

`func (o *ApiNumbersCardWidget) HasVisualMode() bool`

HasVisualMode returns a boolean if a field has been set.


### GetEmbedUrl

`func (o *ApiNumbersCardWidget) GetEmbedUrl() string`

GetEmbedUrl returns the EmbedUrl field if non-nil, zero value otherwise.

### GetEmbedUrlOk

`func (o *ApiNumbersCardWidget) GetEmbedUrlOk() (*string, bool)`

GetEmbedUrlOk returns a tuple with the EmbedUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedUrl

`func (o *ApiNumbersCardWidget) SetEmbedUrl(v string)`

SetEmbedUrl sets EmbedUrl field to given value.

### HasEmbedUrl

`func (o *ApiNumbersCardWidget) HasEmbedUrl() bool`

HasEmbedUrl returns a boolean if a field has been set.


### GetIsEmbedded

`func (o *ApiNumbersCardWidget) GetIsEmbedded() bool`

GetIsEmbedded returns the IsEmbedded field if non-nil, zero value otherwise.

### GetIsEmbeddedOk

`func (o *ApiNumbersCardWidget) GetIsEmbeddedOk() (*bool, bool)`

GetIsEmbeddedOk returns a tuple with the IsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEmbedded

`func (o *ApiNumbersCardWidget) SetIsEmbedded(v bool)`

SetIsEmbedded sets IsEmbedded field to given value.

### HasIsEmbedded

`func (o *ApiNumbersCardWidget) HasIsEmbedded() bool`

HasIsEmbedded returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiNumbersCardWidget) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiNumbersCardWidget) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiNumbersCardWidget) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiNumbersCardWidget) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiNumbersCardWidget) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiNumbersCardWidget) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiNumbersCardWidget) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiNumbersCardWidget) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiNumbersCardWidget) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiNumbersCardWidget) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiNumbersCardWidget) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiNumbersCardWidget) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiNumbersCardWidget) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiNumbersCardWidget) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiNumbersCardWidget) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiNumbersCardWidget) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiNumbersCardWidget) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiNumbersCardWidget) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiNumbersCardWidget) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiNumbersCardWidget) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiNumbersCardWidget) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiNumbersCardWidget) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiNumbersCardWidget) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiNumbersCardWidget) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiNumbersCardWidget) GetApiLink() string`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiNumbersCardWidget) GetApiLinkOk() (*string, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiNumbersCardWidget) SetApiLink(v string)`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiNumbersCardWidget) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiNumbersCardWidget) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiNumbersCardWidget) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiNumbersCardWidget) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiNumbersCardWidget) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiNumbersCardWidget) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiNumbersCardWidget) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiNumbersCardWidget) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiNumbersCardWidget) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *ApiNumbersCardWidget) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiNumbersCardWidget) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiNumbersCardWidget) SetType(v string)`

SetType sets Type field to given value.


### GetNumberCards

`func (o *ApiNumbersCardWidget) GetNumberCards() []ApiNumbersCard`

GetNumberCards returns the NumberCards field if non-nil, zero value otherwise.

### GetNumberCardsOk

`func (o *ApiNumbersCardWidget) GetNumberCardsOk() ([]ApiNumbersCard, bool)`

GetNumberCardsOk returns a tuple with the NumberCards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberCards

`func (o *ApiNumbersCardWidget) SetNumberCards(v []ApiNumbersCard)`

SetNumberCards sets NumberCards field to given value.

### HasNumberCards

`func (o *ApiNumbersCardWidget) HasNumberCards() bool`

HasNumberCards returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiNumbersCardWidget) GetDataSource() NumbersCardDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiNumbersCardWidget) GetDataSourceOk() (*NumbersCardDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiNumbersCardWidget) SetDataSource(v NumbersCardDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiNumbersCardWidget) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


