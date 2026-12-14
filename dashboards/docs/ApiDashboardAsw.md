# ApiDashboardAsw

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Identifier of the alert suppression window. | [optional] 
**Name** | Pointer to **string** | Name of the alert suppression window. | [optional] 
**TestIds** | Pointer to **[]string** |  | [optional] 
**StartTimes** | Pointer to **[]time.Time** |  | [optional] 
**DurationInSeconds** | Pointer to **int64** |  | [optional] 
**Repeat** | Pointer to [**AswRepeat**](AswRepeat.md) |  | [optional] 
**RepeatEvery** | Pointer to **int32** |  | [optional] 
**RepeatUnit** | Pointer to [**AswRepeatUnit**](AswRepeatUnit.md) |  | [optional] 

## Methods

### NewApiDashboardAsw

`func NewApiDashboardAsw() *ApiDashboardAsw`

NewApiDashboardAsw instantiates a new ApiDashboardAsw object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDashboardAswWithDefaults

`func NewApiDashboardAswWithDefaults() *ApiDashboardAsw`

NewApiDashboardAswWithDefaults instantiates a new ApiDashboardAsw object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiDashboardAsw) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiDashboardAsw) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiDashboardAsw) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ApiDashboardAsw) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *ApiDashboardAsw) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiDashboardAsw) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiDashboardAsw) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiDashboardAsw) HasName() bool`

HasName returns a boolean if a field has been set.


### GetTestIds

`func (o *ApiDashboardAsw) GetTestIds() []string`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *ApiDashboardAsw) GetTestIdsOk() ([]string, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *ApiDashboardAsw) SetTestIds(v []string)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *ApiDashboardAsw) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetStartTimes

`func (o *ApiDashboardAsw) GetStartTimes() []time.Time`

GetStartTimes returns the StartTimes field if non-nil, zero value otherwise.

### GetStartTimesOk

`func (o *ApiDashboardAsw) GetStartTimesOk() ([]time.Time, bool)`

GetStartTimesOk returns a tuple with the StartTimes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimes

`func (o *ApiDashboardAsw) SetStartTimes(v []time.Time)`

SetStartTimes sets StartTimes field to given value.

### HasStartTimes

`func (o *ApiDashboardAsw) HasStartTimes() bool`

HasStartTimes returns a boolean if a field has been set.


### GetDurationInSeconds

`func (o *ApiDashboardAsw) GetDurationInSeconds() int64`

GetDurationInSeconds returns the DurationInSeconds field if non-nil, zero value otherwise.

### GetDurationInSecondsOk

`func (o *ApiDashboardAsw) GetDurationInSecondsOk() (*int64, bool)`

GetDurationInSecondsOk returns a tuple with the DurationInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationInSeconds

`func (o *ApiDashboardAsw) SetDurationInSeconds(v int64)`

SetDurationInSeconds sets DurationInSeconds field to given value.

### HasDurationInSeconds

`func (o *ApiDashboardAsw) HasDurationInSeconds() bool`

HasDurationInSeconds returns a boolean if a field has been set.


### GetRepeat

`func (o *ApiDashboardAsw) GetRepeat() AswRepeat`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *ApiDashboardAsw) GetRepeatOk() (*AswRepeat, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *ApiDashboardAsw) SetRepeat(v AswRepeat)`

SetRepeat sets Repeat field to given value.

### HasRepeat

`func (o *ApiDashboardAsw) HasRepeat() bool`

HasRepeat returns a boolean if a field has been set.


### GetRepeatEvery

`func (o *ApiDashboardAsw) GetRepeatEvery() int32`

GetRepeatEvery returns the RepeatEvery field if non-nil, zero value otherwise.

### GetRepeatEveryOk

`func (o *ApiDashboardAsw) GetRepeatEveryOk() (*int32, bool)`

GetRepeatEveryOk returns a tuple with the RepeatEvery field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatEvery

`func (o *ApiDashboardAsw) SetRepeatEvery(v int32)`

SetRepeatEvery sets RepeatEvery field to given value.

### HasRepeatEvery

`func (o *ApiDashboardAsw) HasRepeatEvery() bool`

HasRepeatEvery returns a boolean if a field has been set.


### GetRepeatUnit

`func (o *ApiDashboardAsw) GetRepeatUnit() AswRepeatUnit`

GetRepeatUnit returns the RepeatUnit field if non-nil, zero value otherwise.

### GetRepeatUnitOk

`func (o *ApiDashboardAsw) GetRepeatUnitOk() (*AswRepeatUnit, bool)`

GetRepeatUnitOk returns a tuple with the RepeatUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeatUnit

`func (o *ApiDashboardAsw) SetRepeatUnit(v AswRepeatUnit)`

SetRepeatUnit sets RepeatUnit field to given value.

### HasRepeatUnit

`func (o *ApiDashboardAsw) HasRepeatUnit() bool`

HasRepeatUnit returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


