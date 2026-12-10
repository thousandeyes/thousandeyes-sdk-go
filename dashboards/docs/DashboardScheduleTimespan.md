# DashboardScheduleTimespan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**N** | **int32** | Number of time units in the snapshot data range. | 
**Period** | [**DashboardScheduleTimespanPeriod**](DashboardScheduleTimespanPeriod.md) |  | 

## Methods

### NewDashboardScheduleTimespan

`func NewDashboardScheduleTimespan(n int32, period DashboardScheduleTimespanPeriod) *DashboardScheduleTimespan`

NewDashboardScheduleTimespan instantiates a new DashboardScheduleTimespan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleTimespanWithDefaults

`func NewDashboardScheduleTimespanWithDefaults() *DashboardScheduleTimespan`

NewDashboardScheduleTimespanWithDefaults instantiates a new DashboardScheduleTimespan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetN

`func (o *DashboardScheduleTimespan) GetN() int32`

GetN returns the N field if non-nil, zero value otherwise.

### GetNOk

`func (o *DashboardScheduleTimespan) GetNOk() (*int32, bool)`

GetNOk returns a tuple with the N field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetN

`func (o *DashboardScheduleTimespan) SetN(v int32)`

SetN sets N field to given value.


### GetPeriod

`func (o *DashboardScheduleTimespan) GetPeriod() DashboardScheduleTimespanPeriod`

GetPeriod returns the Period field if non-nil, zero value otherwise.

### GetPeriodOk

`func (o *DashboardScheduleTimespan) GetPeriodOk() (*DashboardScheduleTimespanPeriod, bool)`

GetPeriodOk returns a tuple with the Period field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPeriod

`func (o *DashboardScheduleTimespan) SetPeriod(v DashboardScheduleTimespanPeriod)`

SetPeriod sets Period field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


