# DashboardScheduleNonCustomCronSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartTime** | **int64** | Schedule start time as a Unix timestamp in seconds. | 
**ZoneCode** | **string** | An IANA time zone identifier used to interpret &#x60;startTime&#x60; and recurrence. For example, &#x60;America/Los_Angeles&#x60;. | 
**Repeat** | [**DashboardScheduleNonCustomRepeat**](DashboardScheduleNonCustomRepeat.md) |  | 
**EndRepeat** | Pointer to [**DashboardScheduleEndCondition**](DashboardScheduleEndCondition.md) |  | [optional] 

## Methods

### NewDashboardScheduleNonCustomCronSpec

`func NewDashboardScheduleNonCustomCronSpec(startTime int64, zoneCode string, repeat DashboardScheduleNonCustomRepeat) *DashboardScheduleNonCustomCronSpec`

NewDashboardScheduleNonCustomCronSpec instantiates a new DashboardScheduleNonCustomCronSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleNonCustomCronSpecWithDefaults

`func NewDashboardScheduleNonCustomCronSpecWithDefaults() *DashboardScheduleNonCustomCronSpec`

NewDashboardScheduleNonCustomCronSpecWithDefaults instantiates a new DashboardScheduleNonCustomCronSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartTime

`func (o *DashboardScheduleNonCustomCronSpec) GetStartTime() int64`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *DashboardScheduleNonCustomCronSpec) GetStartTimeOk() (*int64, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *DashboardScheduleNonCustomCronSpec) SetStartTime(v int64)`

SetStartTime sets StartTime field to given value.


### GetZoneCode

`func (o *DashboardScheduleNonCustomCronSpec) GetZoneCode() string`

GetZoneCode returns the ZoneCode field if non-nil, zero value otherwise.

### GetZoneCodeOk

`func (o *DashboardScheduleNonCustomCronSpec) GetZoneCodeOk() (*string, bool)`

GetZoneCodeOk returns a tuple with the ZoneCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZoneCode

`func (o *DashboardScheduleNonCustomCronSpec) SetZoneCode(v string)`

SetZoneCode sets ZoneCode field to given value.


### GetRepeat

`func (o *DashboardScheduleNonCustomCronSpec) GetRepeat() DashboardScheduleNonCustomRepeat`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *DashboardScheduleNonCustomCronSpec) GetRepeatOk() (*DashboardScheduleNonCustomRepeat, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *DashboardScheduleNonCustomCronSpec) SetRepeat(v DashboardScheduleNonCustomRepeat)`

SetRepeat sets Repeat field to given value.


### GetEndRepeat

`func (o *DashboardScheduleNonCustomCronSpec) GetEndRepeat() DashboardScheduleEndCondition`

GetEndRepeat returns the EndRepeat field if non-nil, zero value otherwise.

### GetEndRepeatOk

`func (o *DashboardScheduleNonCustomCronSpec) GetEndRepeatOk() (*DashboardScheduleEndCondition, bool)`

GetEndRepeatOk returns a tuple with the EndRepeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRepeat

`func (o *DashboardScheduleNonCustomCronSpec) SetEndRepeat(v DashboardScheduleEndCondition)`

SetEndRepeat sets EndRepeat field to given value.

### HasEndRepeat

`func (o *DashboardScheduleNonCustomCronSpec) HasEndRepeat() bool`

HasEndRepeat returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


