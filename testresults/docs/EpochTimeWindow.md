# EpochTimeWindow

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 

## Methods

### NewEpochTimeWindow

`func NewEpochTimeWindow() *EpochTimeWindow`

NewEpochTimeWindow instantiates a new EpochTimeWindow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEpochTimeWindowWithDefaults

`func NewEpochTimeWindowWithDefaults() *EpochTimeWindow`

NewEpochTimeWindowWithDefaults instantiates a new EpochTimeWindow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartTime

`func (o *EpochTimeWindow) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *EpochTimeWindow) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *EpochTimeWindow) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *EpochTimeWindow) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *EpochTimeWindow) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *EpochTimeWindow) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *EpochTimeWindow) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *EpochTimeWindow) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


