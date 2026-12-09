# Repeat

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to [**RepeatType**](RepeatType.md) |  | [optional] 
**IntervalType** | Pointer to [**IntervalType**](IntervalType.md) |  | [optional] 
**IntervalLength** | Pointer to **int32** | Number of &#x60;intervalTypes&#x60; to wait before reactivating the alert suppression window. | [optional] 
**DaysOfWeek** | Pointer to [**[]DaysOfWeek**](DaysOfWeek.md) |  | [optional] 

## Methods

### NewRepeat

`func NewRepeat() *Repeat`

NewRepeat instantiates a new Repeat object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRepeatWithDefaults

`func NewRepeatWithDefaults() *Repeat`

NewRepeatWithDefaults instantiates a new Repeat object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *Repeat) GetType() RepeatType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Repeat) GetTypeOk() (*RepeatType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Repeat) SetType(v RepeatType)`

SetType sets Type field to given value.

### HasType

`func (o *Repeat) HasType() bool`

HasType returns a boolean if a field has been set.


### GetIntervalType

`func (o *Repeat) GetIntervalType() IntervalType`

GetIntervalType returns the IntervalType field if non-nil, zero value otherwise.

### GetIntervalTypeOk

`func (o *Repeat) GetIntervalTypeOk() (*IntervalType, bool)`

GetIntervalTypeOk returns a tuple with the IntervalType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalType

`func (o *Repeat) SetIntervalType(v IntervalType)`

SetIntervalType sets IntervalType field to given value.

### HasIntervalType

`func (o *Repeat) HasIntervalType() bool`

HasIntervalType returns a boolean if a field has been set.


### GetIntervalLength

`func (o *Repeat) GetIntervalLength() int32`

GetIntervalLength returns the IntervalLength field if non-nil, zero value otherwise.

### GetIntervalLengthOk

`func (o *Repeat) GetIntervalLengthOk() (*int32, bool)`

GetIntervalLengthOk returns a tuple with the IntervalLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntervalLength

`func (o *Repeat) SetIntervalLength(v int32)`

SetIntervalLength sets IntervalLength field to given value.

### HasIntervalLength

`func (o *Repeat) HasIntervalLength() bool`

HasIntervalLength returns a boolean if a field has been set.


### GetDaysOfWeek

`func (o *Repeat) GetDaysOfWeek() []DaysOfWeek`

GetDaysOfWeek returns the DaysOfWeek field if non-nil, zero value otherwise.

### GetDaysOfWeekOk

`func (o *Repeat) GetDaysOfWeekOk() ([]DaysOfWeek, bool)`

GetDaysOfWeekOk returns a tuple with the DaysOfWeek field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDaysOfWeek

`func (o *Repeat) SetDaysOfWeek(v []DaysOfWeek)`

SetDaysOfWeek sets DaysOfWeek field to given value.

### HasDaysOfWeek

`func (o *Repeat) HasDaysOfWeek() bool`

HasDaysOfWeek returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


