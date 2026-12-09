# DashboardScheduleCustomRepeat

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RepeatEvery** | **int32** | Interval count for custom recurrence. | 
**DaysOfWeek** | Pointer to **[]int32** | Days of the week for custom weekly recurrence (&#x60;1&#x60; &#x3D; Monday through &#x60;7&#x60; &#x3D; Sunday). | [optional] 
**RepeatUnit** | [**DashboardScheduleCustomRepeatUnit**](DashboardScheduleCustomRepeatUnit.md) |  | 

## Methods

### NewDashboardScheduleCustomRepeat

`func NewDashboardScheduleCustomRepeat(repeatEvery int32, repeatUnit DashboardScheduleCustomRepeatUnit) *DashboardScheduleCustomRepeat`

NewDashboardScheduleCustomRepeat instantiates a new DashboardScheduleCustomRepeat object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleCustomRepeatWithDefaults

`func NewDashboardScheduleCustomRepeatWithDefaults() *DashboardScheduleCustomRepeat`

NewDashboardScheduleCustomRepeatWithDefaults instantiates a new DashboardScheduleCustomRepeat object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRepeatEvery

`func (o *DashboardScheduleCustomRepeat) GetRepeatEvery() int32`

GetRepeatEvery returns the RepeatEvery field if non-nil, zero value otherwise.

### GetRepeatEveryOk

`func (o *DashboardScheduleCustomRepeat) GetRepeatEveryOk() (*int32, bool)`

GetRepeatEveryOk returns a tuple with the RepeatEvery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatEvery

`func (o *DashboardScheduleCustomRepeat) SetRepeatEvery(v int32)`

SetRepeatEvery sets RepeatEvery field to given value.


### GetDaysOfWeek

`func (o *DashboardScheduleCustomRepeat) GetDaysOfWeek() []int32`

GetDaysOfWeek returns the DaysOfWeek field if non-nil, zero value otherwise.

### GetDaysOfWeekOk

`func (o *DashboardScheduleCustomRepeat) GetDaysOfWeekOk() ([]int32, bool)`

GetDaysOfWeekOk returns a tuple with the DaysOfWeek field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaysOfWeek

`func (o *DashboardScheduleCustomRepeat) SetDaysOfWeek(v []int32)`

SetDaysOfWeek sets DaysOfWeek field to given value.

### HasDaysOfWeek

`func (o *DashboardScheduleCustomRepeat) HasDaysOfWeek() bool`

HasDaysOfWeek returns a boolean if a field has been set.


### GetRepeatUnit

`func (o *DashboardScheduleCustomRepeat) GetRepeatUnit() DashboardScheduleCustomRepeatUnit`

GetRepeatUnit returns the RepeatUnit field if non-nil, zero value otherwise.

### GetRepeatUnitOk

`func (o *DashboardScheduleCustomRepeat) GetRepeatUnitOk() (*DashboardScheduleCustomRepeatUnit, bool)`

GetRepeatUnitOk returns a tuple with the RepeatUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatUnit

`func (o *DashboardScheduleCustomRepeat) SetRepeatUnit(v DashboardScheduleCustomRepeatUnit)`

SetRepeatUnit sets RepeatUnit field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


