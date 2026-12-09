# EndRepeat

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to [**EndRepeatType**](EndRepeatType.md) |  | [optional] 
**Count** | Pointer to **int32** | End repeat after number of occurrences, only valid with count type option. | [optional] 
**Date** | Pointer to **string** | End repeat after specific date, only valid with date type option (ISO date format). | [optional] 

## Methods

### NewEndRepeat

`func NewEndRepeat() *EndRepeat`

NewEndRepeat instantiates a new EndRepeat object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndRepeatWithDefaults

`func NewEndRepeatWithDefaults() *EndRepeat`

NewEndRepeatWithDefaults instantiates a new EndRepeat object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EndRepeat) GetType() EndRepeatType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndRepeat) GetTypeOk() (*EndRepeatType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndRepeat) SetType(v EndRepeatType)`

SetType sets Type field to given value.

### HasType

`func (o *EndRepeat) HasType() bool`

HasType returns a boolean if a field has been set.


### GetCount

`func (o *EndRepeat) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *EndRepeat) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *EndRepeat) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *EndRepeat) HasCount() bool`

HasCount returns a boolean if a field has been set.


### GetDate

`func (o *EndRepeat) GetDate() string`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *EndRepeat) GetDateOk() (*string, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *EndRepeat) SetDate(v string)`

SetDate sets Date field to given value.

### HasDate

`func (o *EndRepeat) HasDate() bool`

HasDate returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


