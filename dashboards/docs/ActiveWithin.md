# ActiveWithin

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Value** | Pointer to **int32** | Timespan value. | [optional] 
**Unit** | Pointer to [**LegacyDurationUnit**](LegacyDurationUnit.md) |  | [optional] 

## Methods

### NewActiveWithin

`func NewActiveWithin() *ActiveWithin`

NewActiveWithin instantiates a new ActiveWithin object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewActiveWithinWithDefaults

`func NewActiveWithinWithDefaults() *ActiveWithin`

NewActiveWithinWithDefaults instantiates a new ActiveWithin object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetValue

`func (o *ActiveWithin) GetValue() int32`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ActiveWithin) GetValueOk() (*int32, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ActiveWithin) SetValue(v int32)`

SetValue sets Value field to given value.

### HasValue

`func (o *ActiveWithin) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetUnit

`func (o *ActiveWithin) GetUnit() LegacyDurationUnit`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *ActiveWithin) GetUnitOk() (*LegacyDurationUnit, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *ActiveWithin) SetUnit(v LegacyDurationUnit)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *ActiveWithin) HasUnit() bool`

HasUnit returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


