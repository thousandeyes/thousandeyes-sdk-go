# DashboardScheduleCustomCronSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartTime** | **int64** | Schedule start time as a Unix timestamp in seconds. | 
**ZoneCode** | **string** | An IANA time zone identifier used to interpret &#x60;startTime&#x60; and recurrence. For example, &#x60;America/Los_Angeles&#x60;. | 
**Repeat** | [**DashboardScheduleCustomRepeatType**](DashboardScheduleCustomRepeatType.md) |  | 
**EndRepeat** | Pointer to [**DashboardScheduleEndCondition**](DashboardScheduleEndCondition.md) |  | [optional] 
**CustomRepeat** | [**DashboardScheduleCustomRepeat**](DashboardScheduleCustomRepeat.md) |  | 

## Methods

### NewDashboardScheduleCustomCronSpec

`func NewDashboardScheduleCustomCronSpec(startTime int64, zoneCode string, repeat DashboardScheduleCustomRepeatType, customRepeat DashboardScheduleCustomRepeat) *DashboardScheduleCustomCronSpec`

NewDashboardScheduleCustomCronSpec instantiates a new DashboardScheduleCustomCronSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleCustomCronSpecWithDefaults

`func NewDashboardScheduleCustomCronSpecWithDefaults() *DashboardScheduleCustomCronSpec`

NewDashboardScheduleCustomCronSpecWithDefaults instantiates a new DashboardScheduleCustomCronSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartTime

`func (o *DashboardScheduleCustomCronSpec) GetStartTime() int64`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *DashboardScheduleCustomCronSpec) GetStartTimeOk() (*int64, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *DashboardScheduleCustomCronSpec) SetStartTime(v int64)`

SetStartTime sets StartTime field to given value.


### GetZoneCode

`func (o *DashboardScheduleCustomCronSpec) GetZoneCode() string`

GetZoneCode returns the ZoneCode field if non-nil, zero value otherwise.

### GetZoneCodeOk

`func (o *DashboardScheduleCustomCronSpec) GetZoneCodeOk() (*string, bool)`

GetZoneCodeOk returns a tuple with the ZoneCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZoneCode

`func (o *DashboardScheduleCustomCronSpec) SetZoneCode(v string)`

SetZoneCode sets ZoneCode field to given value.


### GetRepeat

`func (o *DashboardScheduleCustomCronSpec) GetRepeat() DashboardScheduleCustomRepeatType`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *DashboardScheduleCustomCronSpec) GetRepeatOk() (*DashboardScheduleCustomRepeatType, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *DashboardScheduleCustomCronSpec) SetRepeat(v DashboardScheduleCustomRepeatType)`

SetRepeat sets Repeat field to given value.


### GetEndRepeat

`func (o *DashboardScheduleCustomCronSpec) GetEndRepeat() DashboardScheduleEndCondition`

GetEndRepeat returns the EndRepeat field if non-nil, zero value otherwise.

### GetEndRepeatOk

`func (o *DashboardScheduleCustomCronSpec) GetEndRepeatOk() (*DashboardScheduleEndCondition, bool)`

GetEndRepeatOk returns a tuple with the EndRepeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRepeat

`func (o *DashboardScheduleCustomCronSpec) SetEndRepeat(v DashboardScheduleEndCondition)`

SetEndRepeat sets EndRepeat field to given value.

### HasEndRepeat

`func (o *DashboardScheduleCustomCronSpec) HasEndRepeat() bool`

HasEndRepeat returns a boolean if a field has been set.


### GetCustomRepeat

`func (o *DashboardScheduleCustomCronSpec) GetCustomRepeat() DashboardScheduleCustomRepeat`

GetCustomRepeat returns the CustomRepeat field if non-nil, zero value otherwise.

### GetCustomRepeatOk

`func (o *DashboardScheduleCustomCronSpec) GetCustomRepeatOk() (*DashboardScheduleCustomRepeat, bool)`

GetCustomRepeatOk returns a tuple with the CustomRepeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomRepeat

`func (o *DashboardScheduleCustomCronSpec) SetCustomRepeat(v DashboardScheduleCustomRepeat)`

SetCustomRepeat sets CustomRepeat field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


