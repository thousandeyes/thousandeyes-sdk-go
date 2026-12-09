# AffectedTests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | Pointer to **int32** | The total number affected. | [optional] [readonly] 
**InAccountGroup** | Pointer to **int32** | Indicates if in the affected account group. | [optional] [readonly] 
**Tests** | Pointer to [**[]EventApiAffectedTest**](EventApiAffectedTest.md) | List of affected tests. | [optional] 

## Methods

### NewAffectedTests

`func NewAffectedTests() *AffectedTests`

NewAffectedTests instantiates a new AffectedTests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAffectedTestsWithDefaults

`func NewAffectedTestsWithDefaults() *AffectedTests`

NewAffectedTestsWithDefaults instantiates a new AffectedTests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *AffectedTests) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *AffectedTests) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *AffectedTests) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *AffectedTests) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


### GetInAccountGroup

`func (o *AffectedTests) GetInAccountGroup() int32`

GetInAccountGroup returns the InAccountGroup field if non-nil, zero value otherwise.

### GetInAccountGroupOk

`func (o *AffectedTests) GetInAccountGroupOk() (*int32, bool)`

GetInAccountGroupOk returns a tuple with the InAccountGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInAccountGroup

`func (o *AffectedTests) SetInAccountGroup(v int32)`

SetInAccountGroup sets InAccountGroup field to given value.

### HasInAccountGroup

`func (o *AffectedTests) HasInAccountGroup() bool`

HasInAccountGroup returns a boolean if a field has been set.


### GetTests

`func (o *AffectedTests) GetTests() []EventApiAffectedTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *AffectedTests) GetTestsOk() ([]EventApiAffectedTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *AffectedTests) SetTests(v []EventApiAffectedTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *AffectedTests) HasTests() bool`

HasTests returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


