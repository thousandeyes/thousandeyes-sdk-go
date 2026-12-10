# ApiWidgetDataResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GroupLabels** | Pointer to [**[]ApiReportDataComponentLabelMap**](ApiReportDataComponentLabelMap.md) |  | [optional] 
**BinSize** | Pointer to **int64** | Duration of each bin. | [optional] 
**Data** | Pointer to [**ApiWidgetsDataV2**](ApiWidgetsDataV2.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewApiWidgetDataResponse

`func NewApiWidgetDataResponse() *ApiWidgetDataResponse`

NewApiWidgetDataResponse instantiates a new ApiWidgetDataResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiWidgetDataResponseWithDefaults

`func NewApiWidgetDataResponseWithDefaults() *ApiWidgetDataResponse`

NewApiWidgetDataResponseWithDefaults instantiates a new ApiWidgetDataResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGroupLabels

`func (o *ApiWidgetDataResponse) GetGroupLabels() []ApiReportDataComponentLabelMap`

GetGroupLabels returns the GroupLabels field if non-nil, zero value otherwise.

### GetGroupLabelsOk

`func (o *ApiWidgetDataResponse) GetGroupLabelsOk() ([]ApiReportDataComponentLabelMap, bool)`

GetGroupLabelsOk returns a tuple with the GroupLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupLabels

`func (o *ApiWidgetDataResponse) SetGroupLabels(v []ApiReportDataComponentLabelMap)`

SetGroupLabels sets GroupLabels field to given value.

### HasGroupLabels

`func (o *ApiWidgetDataResponse) HasGroupLabels() bool`

HasGroupLabels returns a boolean if a field has been set.


### GetBinSize

`func (o *ApiWidgetDataResponse) GetBinSize() int64`

GetBinSize returns the BinSize field if non-nil, zero value otherwise.

### GetBinSizeOk

`func (o *ApiWidgetDataResponse) GetBinSizeOk() (*int64, bool)`

GetBinSizeOk returns a tuple with the BinSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinSize

`func (o *ApiWidgetDataResponse) SetBinSize(v int64)`

SetBinSize sets BinSize field to given value.

### HasBinSize

`func (o *ApiWidgetDataResponse) HasBinSize() bool`

HasBinSize returns a boolean if a field has been set.


### GetData

`func (o *ApiWidgetDataResponse) GetData() ApiWidgetsDataV2`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *ApiWidgetDataResponse) GetDataOk() (*ApiWidgetsDataV2, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *ApiWidgetDataResponse) SetData(v ApiWidgetsDataV2)`

SetData sets Data field to given value.

### HasData

`func (o *ApiWidgetDataResponse) HasData() bool`

HasData returns a boolean if a field has been set.


### GetStartDate

`func (o *ApiWidgetDataResponse) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiWidgetDataResponse) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiWidgetDataResponse) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiWidgetDataResponse) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *ApiWidgetDataResponse) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *ApiWidgetDataResponse) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *ApiWidgetDataResponse) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *ApiWidgetDataResponse) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *ApiWidgetDataResponse) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiWidgetDataResponse) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiWidgetDataResponse) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiWidgetDataResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


