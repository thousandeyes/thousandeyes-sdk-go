# DefaultTimespan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TimespanDuration** | Pointer to **int64** | Relative timespan in seconds. | [optional] 
**TimespanStart** | Pointer to **string** | UTC start date of the timespan range. | [optional] 
**TimespanEnd** | Pointer to **string** | UTC end date of the timespan range. | [optional] 
**Duration** | Pointer to **int64** | Relative timespan in seconds. | [optional] 
**Start** | Pointer to **time.Time** | UTC start date of the timespan range (ISO date-time format). | [optional] 
**End** | Pointer to **time.Time** | UTC end date of the timespan range (ISO date-time format). | [optional] 

## Methods

### NewDefaultTimespan

`func NewDefaultTimespan() *DefaultTimespan`

NewDefaultTimespan instantiates a new DefaultTimespan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDefaultTimespanWithDefaults

`func NewDefaultTimespanWithDefaults() *DefaultTimespan`

NewDefaultTimespanWithDefaults instantiates a new DefaultTimespan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimespanDuration

`func (o *DefaultTimespan) GetTimespanDuration() int64`

GetTimespanDuration returns the TimespanDuration field if non-nil, zero value otherwise.

### GetTimespanDurationOk

`func (o *DefaultTimespan) GetTimespanDurationOk() (*int64, bool)`

GetTimespanDurationOk returns a tuple with the TimespanDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimespanDuration

`func (o *DefaultTimespan) SetTimespanDuration(v int64)`

SetTimespanDuration sets TimespanDuration field to given value.

### HasTimespanDuration

`func (o *DefaultTimespan) HasTimespanDuration() bool`

HasTimespanDuration returns a boolean if a field has been set.


### GetTimespanStart

`func (o *DefaultTimespan) GetTimespanStart() string`

GetTimespanStart returns the TimespanStart field if non-nil, zero value otherwise.

### GetTimespanStartOk

`func (o *DefaultTimespan) GetTimespanStartOk() (*string, bool)`

GetTimespanStartOk returns a tuple with the TimespanStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimespanStart

`func (o *DefaultTimespan) SetTimespanStart(v string)`

SetTimespanStart sets TimespanStart field to given value.

### HasTimespanStart

`func (o *DefaultTimespan) HasTimespanStart() bool`

HasTimespanStart returns a boolean if a field has been set.


### GetTimespanEnd

`func (o *DefaultTimespan) GetTimespanEnd() string`

GetTimespanEnd returns the TimespanEnd field if non-nil, zero value otherwise.

### GetTimespanEndOk

`func (o *DefaultTimespan) GetTimespanEndOk() (*string, bool)`

GetTimespanEndOk returns a tuple with the TimespanEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimespanEnd

`func (o *DefaultTimespan) SetTimespanEnd(v string)`

SetTimespanEnd sets TimespanEnd field to given value.

### HasTimespanEnd

`func (o *DefaultTimespan) HasTimespanEnd() bool`

HasTimespanEnd returns a boolean if a field has been set.


### GetDuration

`func (o *DefaultTimespan) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *DefaultTimespan) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *DefaultTimespan) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *DefaultTimespan) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetStart

`func (o *DefaultTimespan) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *DefaultTimespan) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *DefaultTimespan) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *DefaultTimespan) HasStart() bool`

HasStart returns a boolean if a field has been set.


### GetEnd

`func (o *DefaultTimespan) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *DefaultTimespan) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *DefaultTimespan) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *DefaultTimespan) HasEnd() bool`

HasEnd returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


