# AffectedTargets

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | Pointer to **int32** | The total number affected. | [optional] [readonly] 
**InAccountGroup** | Pointer to **int32** | Indicates if in the affected account group. | [optional] [readonly] 
**Targets** | Pointer to [**[]ApiAffectedTarget**](ApiAffectedTarget.md) | List of affected targets. | [optional] 

## Methods

### NewAffectedTargets

`func NewAffectedTargets() *AffectedTargets`

NewAffectedTargets instantiates a new AffectedTargets object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAffectedTargetsWithDefaults

`func NewAffectedTargetsWithDefaults() *AffectedTargets`

NewAffectedTargetsWithDefaults instantiates a new AffectedTargets object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *AffectedTargets) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *AffectedTargets) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *AffectedTargets) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *AffectedTargets) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


### GetInAccountGroup

`func (o *AffectedTargets) GetInAccountGroup() int32`

GetInAccountGroup returns the InAccountGroup field if non-nil, zero value otherwise.

### GetInAccountGroupOk

`func (o *AffectedTargets) GetInAccountGroupOk() (*int32, bool)`

GetInAccountGroupOk returns a tuple with the InAccountGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInAccountGroup

`func (o *AffectedTargets) SetInAccountGroup(v int32)`

SetInAccountGroup sets InAccountGroup field to given value.

### HasInAccountGroup

`func (o *AffectedTargets) HasInAccountGroup() bool`

HasInAccountGroup returns a boolean if a field has been set.


### GetTargets

`func (o *AffectedTargets) GetTargets() []ApiAffectedTarget`

GetTargets returns the Targets field if non-nil, zero value otherwise.

### GetTargetsOk

`func (o *AffectedTargets) GetTargetsOk() ([]ApiAffectedTarget, bool)`

GetTargetsOk returns a tuple with the Targets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargets

`func (o *AffectedTargets) SetTargets(v []ApiAffectedTarget)`

SetTargets sets Targets field to given value.

### HasTargets

`func (o *AffectedTargets) HasTargets() bool`

HasTargets returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


