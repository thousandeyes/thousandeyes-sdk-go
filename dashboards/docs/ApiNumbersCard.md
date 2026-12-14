# ApiNumbersCard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MinScale** | Pointer to **float32** | Minimum scale configured in the widget. | [optional] 
**MaxScale** | Pointer to **float32** | Maximum scale configured in the widget. | [optional] 
**Unit** | Pointer to [**ApiWidgetFixedYScalePrefix**](ApiWidgetFixedYScalePrefix.md) |  | [optional] 
**Id** | Pointer to **string** | Identifier of the widget. | [optional] 
**Description** | Pointer to **string** | Description of the number card. | [optional] 
**Measure** | Pointer to [**ApiWidgetMeasure**](ApiWidgetMeasure.md) |  | [optional] 
**CompareToPreviousValue** | Pointer to **bool** |  | [optional] 
**FixedTimespan** | Pointer to [**ApiDuration**](ApiDuration.md) |  | [optional] 
**ShouldExcludeAlertSuppressionWindows** | Pointer to **bool** | Excludes alert suppression windows from the widget when set to &#x60;true&#x60;. | [optional] 
**DataSource** | Pointer to [**NumbersCardDatasource**](NumbersCardDatasource.md) |  | [optional] 
**MetricGroup** | Pointer to [**MetricGroup**](MetricGroup.md) |  | [optional] 
**Direction** | Pointer to [**DashboardMetricDirection**](DashboardMetricDirection.md) |  | [optional] 
**Metric** | Pointer to [**DashboardMetric**](DashboardMetric.md) |  | [optional] 
**Filters** | Pointer to **map[string][]interface{}** | (Optional) Specifies the filters applied to the widget. When present, the &#x60;filters&#x60; property displays. Each filter object has two properties: &#x60;filterProperty&#x60; and &#x60;filterValue&#x60;. The &#x60;filterProperty&#x60; can be values like &#x60;AGENT&#x60;, &#x60;ENDPOINT_MACHINE_ID&#x60;, &#x60;TEST&#x60;, &#x60;MONITOR&#x60;, etc.  The &#x60;filterValue&#x60; represents an identifier array of the selected property. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiNumbersCard

`func NewApiNumbersCard() *ApiNumbersCard`

NewApiNumbersCard instantiates a new ApiNumbersCard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiNumbersCardWithDefaults

`func NewApiNumbersCardWithDefaults() *ApiNumbersCard`

NewApiNumbersCardWithDefaults instantiates a new ApiNumbersCard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMinScale

`func (o *ApiNumbersCard) GetMinScale() float32`

GetMinScale returns the MinScale field if non-nil, zero value otherwise.

### GetMinScaleOk

`func (o *ApiNumbersCard) GetMinScaleOk() (*float32, bool)`

GetMinScaleOk returns a tuple with the MinScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinScale

`func (o *ApiNumbersCard) SetMinScale(v float32)`

SetMinScale sets MinScale field to given value.

### HasMinScale

`func (o *ApiNumbersCard) HasMinScale() bool`

HasMinScale returns a boolean if a field has been set.


### GetMaxScale

`func (o *ApiNumbersCard) GetMaxScale() float32`

GetMaxScale returns the MaxScale field if non-nil, zero value otherwise.

### GetMaxScaleOk

`func (o *ApiNumbersCard) GetMaxScaleOk() (*float32, bool)`

GetMaxScaleOk returns a tuple with the MaxScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxScale

`func (o *ApiNumbersCard) SetMaxScale(v float32)`

SetMaxScale sets MaxScale field to given value.

### HasMaxScale

`func (o *ApiNumbersCard) HasMaxScale() bool`

HasMaxScale returns a boolean if a field has been set.


### GetUnit

`func (o *ApiNumbersCard) GetUnit() ApiWidgetFixedYScalePrefix`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *ApiNumbersCard) GetUnitOk() (*ApiWidgetFixedYScalePrefix, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *ApiNumbersCard) SetUnit(v ApiWidgetFixedYScalePrefix)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *ApiNumbersCard) HasUnit() bool`

HasUnit returns a boolean if a field has been set.


### GetId

`func (o *ApiNumbersCard) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiNumbersCard) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiNumbersCard) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiNumbersCard) HasId() bool`

HasId returns a boolean if a field has been set.


### GetDescription

`func (o *ApiNumbersCard) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApiNumbersCard) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApiNumbersCard) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ApiNumbersCard) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetMeasure

`func (o *ApiNumbersCard) GetMeasure() ApiWidgetMeasure`

GetMeasure returns the Measure field if non-nil, zero value otherwise.

### GetMeasureOk

`func (o *ApiNumbersCard) GetMeasureOk() (*ApiWidgetMeasure, bool)`

GetMeasureOk returns a tuple with the Measure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeasure

`func (o *ApiNumbersCard) SetMeasure(v ApiWidgetMeasure)`

SetMeasure sets Measure field to given value.

### HasMeasure

`func (o *ApiNumbersCard) HasMeasure() bool`

HasMeasure returns a boolean if a field has been set.


### GetCompareToPreviousValue

`func (o *ApiNumbersCard) GetCompareToPreviousValue() bool`

GetCompareToPreviousValue returns the CompareToPreviousValue field if non-nil, zero value otherwise.

### GetCompareToPreviousValueOk

`func (o *ApiNumbersCard) GetCompareToPreviousValueOk() (*bool, bool)`

GetCompareToPreviousValueOk returns a tuple with the CompareToPreviousValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompareToPreviousValue

`func (o *ApiNumbersCard) SetCompareToPreviousValue(v bool)`

SetCompareToPreviousValue sets CompareToPreviousValue field to given value.

### HasCompareToPreviousValue

`func (o *ApiNumbersCard) HasCompareToPreviousValue() bool`

HasCompareToPreviousValue returns a boolean if a field has been set.


### GetFixedTimespan

`func (o *ApiNumbersCard) GetFixedTimespan() ApiDuration`

GetFixedTimespan returns the FixedTimespan field if non-nil, zero value otherwise.

### GetFixedTimespanOk

`func (o *ApiNumbersCard) GetFixedTimespanOk() (*ApiDuration, bool)`

GetFixedTimespanOk returns a tuple with the FixedTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedTimespan

`func (o *ApiNumbersCard) SetFixedTimespan(v ApiDuration)`

SetFixedTimespan sets FixedTimespan field to given value.

### HasFixedTimespan

`func (o *ApiNumbersCard) HasFixedTimespan() bool`

HasFixedTimespan returns a boolean if a field has been set.


### GetShouldExcludeAlertSuppressionWindows

`func (o *ApiNumbersCard) GetShouldExcludeAlertSuppressionWindows() bool`

GetShouldExcludeAlertSuppressionWindows returns the ShouldExcludeAlertSuppressionWindows field if non-nil, zero value otherwise.

### GetShouldExcludeAlertSuppressionWindowsOk

`func (o *ApiNumbersCard) GetShouldExcludeAlertSuppressionWindowsOk() (*bool, bool)`

GetShouldExcludeAlertSuppressionWindowsOk returns a tuple with the ShouldExcludeAlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShouldExcludeAlertSuppressionWindows

`func (o *ApiNumbersCard) SetShouldExcludeAlertSuppressionWindows(v bool)`

SetShouldExcludeAlertSuppressionWindows sets ShouldExcludeAlertSuppressionWindows field to given value.

### HasShouldExcludeAlertSuppressionWindows

`func (o *ApiNumbersCard) HasShouldExcludeAlertSuppressionWindows() bool`

HasShouldExcludeAlertSuppressionWindows returns a boolean if a field has been set.


### GetDataSource

`func (o *ApiNumbersCard) GetDataSource() NumbersCardDatasource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *ApiNumbersCard) GetDataSourceOk() (*NumbersCardDatasource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *ApiNumbersCard) SetDataSource(v NumbersCardDatasource)`

SetDataSource sets DataSource field to given value.

### HasDataSource

`func (o *ApiNumbersCard) HasDataSource() bool`

HasDataSource returns a boolean if a field has been set.


### GetMetricGroup

`func (o *ApiNumbersCard) GetMetricGroup() MetricGroup`

GetMetricGroup returns the MetricGroup field if non-nil, zero value otherwise.

### GetMetricGroupOk

`func (o *ApiNumbersCard) GetMetricGroupOk() (*MetricGroup, bool)`

GetMetricGroupOk returns a tuple with the MetricGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricGroup

`func (o *ApiNumbersCard) SetMetricGroup(v MetricGroup)`

SetMetricGroup sets MetricGroup field to given value.

### HasMetricGroup

`func (o *ApiNumbersCard) HasMetricGroup() bool`

HasMetricGroup returns a boolean if a field has been set.


### GetDirection

`func (o *ApiNumbersCard) GetDirection() DashboardMetricDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *ApiNumbersCard) GetDirectionOk() (*DashboardMetricDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *ApiNumbersCard) SetDirection(v DashboardMetricDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *ApiNumbersCard) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetMetric

`func (o *ApiNumbersCard) GetMetric() DashboardMetric`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiNumbersCard) GetMetricOk() (*DashboardMetric, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiNumbersCard) SetMetric(v DashboardMetric)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiNumbersCard) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetFilters

`func (o *ApiNumbersCard) GetFilters() map[string][]interface{}`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *ApiNumbersCard) GetFiltersOk() (*map[string][]interface{}, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *ApiNumbersCard) SetFilters(v map[string][]interface{})`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *ApiNumbersCard) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetLinks

`func (o *ApiNumbersCard) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiNumbersCard) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiNumbersCard) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiNumbersCard) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


