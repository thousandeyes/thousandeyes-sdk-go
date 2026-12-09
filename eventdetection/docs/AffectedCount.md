# AffectedCount

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | Pointer to **int32** | The total number affected. | [optional] [readonly] 
**InAccountGroup** | Pointer to **int32** | Indicates if in the affected account group. | [optional] [readonly] 

## Methods

### NewAffectedCount

`func NewAffectedCount() *AffectedCount`

NewAffectedCount instantiates a new AffectedCount object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAffectedCountWithDefaults

`func NewAffectedCountWithDefaults() *AffectedCount`

NewAffectedCountWithDefaults instantiates a new AffectedCount object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *AffectedCount) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *AffectedCount) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *AffectedCount) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *AffectedCount) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


### GetInAccountGroup

`func (o *AffectedCount) GetInAccountGroup() int32`

GetInAccountGroup returns the InAccountGroup field if non-nil, zero value otherwise.

### GetInAccountGroupOk

`func (o *AffectedCount) GetInAccountGroupOk() (*int32, bool)`

GetInAccountGroupOk returns a tuple with the InAccountGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInAccountGroup

`func (o *AffectedCount) SetInAccountGroup(v int32)`

SetInAccountGroup sets InAccountGroup field to given value.

### HasInAccountGroup

`func (o *AffectedCount) HasInAccountGroup() bool`

HasInAccountGroup returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


