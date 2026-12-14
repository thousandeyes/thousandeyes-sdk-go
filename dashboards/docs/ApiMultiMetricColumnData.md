# ApiMultiMetricColumnData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ColumnId** | Pointer to **string** | Identifier of the column. | [optional] 
**BinSize** | Pointer to **int64** | Duration of each bin. | [optional] 
**Points** | Pointer to [**[]ApiWidgetDataPoint**](ApiWidgetDataPoint.md) |  | [optional] 
**Status** | Pointer to **string** | Message for not fully configured card or no data. | [optional] 
**AlertSuppressionWindows** | Pointer to [**[]ApiDashboardAsw**](ApiDashboardAsw.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiMultiMetricColumnData

`func NewApiMultiMetricColumnData() *ApiMultiMetricColumnData`

NewApiMultiMetricColumnData instantiates a new ApiMultiMetricColumnData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiMultiMetricColumnDataWithDefaults

`func NewApiMultiMetricColumnDataWithDefaults() *ApiMultiMetricColumnData`

NewApiMultiMetricColumnDataWithDefaults instantiates a new ApiMultiMetricColumnData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetColumnId

`func (o *ApiMultiMetricColumnData) GetColumnId() string`

GetColumnId returns the ColumnId field if non-nil, zero value otherwise.

### GetColumnIdOk

`func (o *ApiMultiMetricColumnData) GetColumnIdOk() (*string, bool)`

GetColumnIdOk returns a tuple with the ColumnId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColumnId

`func (o *ApiMultiMetricColumnData) SetColumnId(v string)`

SetColumnId sets ColumnId field to given value.

### HasColumnId

`func (o *ApiMultiMetricColumnData) HasColumnId() bool`

HasColumnId returns a boolean if a field has been set.


### GetBinSize

`func (o *ApiMultiMetricColumnData) GetBinSize() int64`

GetBinSize returns the BinSize field if non-nil, zero value otherwise.

### GetBinSizeOk

`func (o *ApiMultiMetricColumnData) GetBinSizeOk() (*int64, bool)`

GetBinSizeOk returns a tuple with the BinSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinSize

`func (o *ApiMultiMetricColumnData) SetBinSize(v int64)`

SetBinSize sets BinSize field to given value.

### HasBinSize

`func (o *ApiMultiMetricColumnData) HasBinSize() bool`

HasBinSize returns a boolean if a field has been set.


### GetPoints

`func (o *ApiMultiMetricColumnData) GetPoints() []ApiWidgetDataPoint`

GetPoints returns the Points field if non-nil, zero value otherwise.

### GetPointsOk

`func (o *ApiMultiMetricColumnData) GetPointsOk() ([]ApiWidgetDataPoint, bool)`

GetPointsOk returns a tuple with the Points field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoints

`func (o *ApiMultiMetricColumnData) SetPoints(v []ApiWidgetDataPoint)`

SetPoints sets Points field to given value.

### HasPoints

`func (o *ApiMultiMetricColumnData) HasPoints() bool`

HasPoints returns a boolean if a field has been set.


### GetStatus

`func (o *ApiMultiMetricColumnData) GetStatus() string`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *ApiMultiMetricColumnData) GetStatusOk() (*string, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *ApiMultiMetricColumnData) SetStatus(v string)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *ApiMultiMetricColumnData) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetAlertSuppressionWindows

`func (o *ApiMultiMetricColumnData) GetAlertSuppressionWindows() []ApiDashboardAsw`

GetAlertSuppressionWindows returns the AlertSuppressionWindows field if non-nil, zero value otherwise.

### GetAlertSuppressionWindowsOk

`func (o *ApiMultiMetricColumnData) GetAlertSuppressionWindowsOk() ([]ApiDashboardAsw, bool)`

GetAlertSuppressionWindowsOk returns a tuple with the AlertSuppressionWindows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSuppressionWindows

`func (o *ApiMultiMetricColumnData) SetAlertSuppressionWindows(v []ApiDashboardAsw)`

SetAlertSuppressionWindows sets AlertSuppressionWindows field to given value.

### HasAlertSuppressionWindows

`func (o *ApiMultiMetricColumnData) HasAlertSuppressionWindows() bool`

HasAlertSuppressionWindows returns a boolean if a field has been set.


### GetLinks

`func (o *ApiMultiMetricColumnData) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiMultiMetricColumnData) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiMultiMetricColumnData) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiMultiMetricColumnData) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


