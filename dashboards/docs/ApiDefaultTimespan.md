# ApiDefaultTimespan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Duration** | Pointer to **int64** | Relative timespan in seconds. | [optional] 
**Start** | Pointer to **time.Time** | UTC start date of the timespan range (ISO date-time format). | [optional] 
**End** | Pointer to **time.Time** | UTC end date of the timespan range (ISO date-time format). | [optional] 

## Methods

### NewApiDefaultTimespan

`func NewApiDefaultTimespan() *ApiDefaultTimespan`

NewApiDefaultTimespan instantiates a new ApiDefaultTimespan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDefaultTimespanWithDefaults

`func NewApiDefaultTimespanWithDefaults() *ApiDefaultTimespan`

NewApiDefaultTimespanWithDefaults instantiates a new ApiDefaultTimespan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDuration

`func (o *ApiDefaultTimespan) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ApiDefaultTimespan) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ApiDefaultTimespan) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ApiDefaultTimespan) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetStart

`func (o *ApiDefaultTimespan) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ApiDefaultTimespan) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ApiDefaultTimespan) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *ApiDefaultTimespan) HasStart() bool`

HasStart returns a boolean if a field has been set.


### GetEnd

`func (o *ApiDefaultTimespan) GetEnd() time.Time`

GetEnd returns the End field if non-nil, zero value otherwise.

### GetEndOk

`func (o *ApiDefaultTimespan) GetEndOk() (*time.Time, bool)`

GetEndOk returns a tuple with the End field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnd

`func (o *ApiDefaultTimespan) SetEnd(v time.Time)`

SetEnd sets End field to given value.

### HasEnd

`func (o *ApiDefaultTimespan) HasEnd() bool`

HasEnd returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


