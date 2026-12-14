# ApiWidgetDataSnapshotResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupLabels** | Pointer to [**[]ApiReportDataComponentLabelMap**](ApiReportDataComponentLabelMap.md) |  | [optional] 
**BinSize** | Pointer to **int64** | Duration of each bin. | [optional] 
**Data** | Pointer to [**ApiWidgetsDataV2**](ApiWidgetsDataV2.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiWidgetDataSnapshotResponse

`func NewApiWidgetDataSnapshotResponse() *ApiWidgetDataSnapshotResponse`

NewApiWidgetDataSnapshotResponse instantiates a new ApiWidgetDataSnapshotResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiWidgetDataSnapshotResponseWithDefaults

`func NewApiWidgetDataSnapshotResponseWithDefaults() *ApiWidgetDataSnapshotResponse`

NewApiWidgetDataSnapshotResponseWithDefaults instantiates a new ApiWidgetDataSnapshotResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupLabels

`func (o *ApiWidgetDataSnapshotResponse) GetGroupLabels() []ApiReportDataComponentLabelMap`

GetGroupLabels returns the GroupLabels field if non-nil, zero value otherwise.

### GetGroupLabelsOk

`func (o *ApiWidgetDataSnapshotResponse) GetGroupLabelsOk() ([]ApiReportDataComponentLabelMap, bool)`

GetGroupLabelsOk returns a tuple with the GroupLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupLabels

`func (o *ApiWidgetDataSnapshotResponse) SetGroupLabels(v []ApiReportDataComponentLabelMap)`

SetGroupLabels sets GroupLabels field to given value.

### HasGroupLabels

`func (o *ApiWidgetDataSnapshotResponse) HasGroupLabels() bool`

HasGroupLabels returns a boolean if a field has been set.


### GetBinSize

`func (o *ApiWidgetDataSnapshotResponse) GetBinSize() int64`

GetBinSize returns the BinSize field if non-nil, zero value otherwise.

### GetBinSizeOk

`func (o *ApiWidgetDataSnapshotResponse) GetBinSizeOk() (*int64, bool)`

GetBinSizeOk returns a tuple with the BinSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinSize

`func (o *ApiWidgetDataSnapshotResponse) SetBinSize(v int64)`

SetBinSize sets BinSize field to given value.

### HasBinSize

`func (o *ApiWidgetDataSnapshotResponse) HasBinSize() bool`

HasBinSize returns a boolean if a field has been set.


### GetData

`func (o *ApiWidgetDataSnapshotResponse) GetData() ApiWidgetsDataV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ApiWidgetDataSnapshotResponse) GetDataOk() (*ApiWidgetsDataV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ApiWidgetDataSnapshotResponse) SetData(v ApiWidgetsDataV2)`

SetData sets Data field to given value.

### HasData

`func (o *ApiWidgetDataSnapshotResponse) HasData() bool`

HasData returns a boolean if a field has been set.


### GetStartDate

`func (o *ApiWidgetDataSnapshotResponse) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiWidgetDataSnapshotResponse) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiWidgetDataSnapshotResponse) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiWidgetDataSnapshotResponse) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiWidgetDataSnapshotResponse) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiWidgetDataSnapshotResponse) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiWidgetDataSnapshotResponse) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiWidgetDataSnapshotResponse) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *ApiWidgetDataSnapshotResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiWidgetDataSnapshotResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiWidgetDataSnapshotResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiWidgetDataSnapshotResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


