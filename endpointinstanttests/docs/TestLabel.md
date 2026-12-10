# TestLabel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LabelId** | Pointer to **string** | Label ID. | [optional] 
**Name** | Pointer to **string** | Name of the label. | [optional] 
**IsBuiltin** | Pointer to **bool** | Value indicating if the label in question is BuiltIn (Account Admin, Organization Admin, Regular User). | [optional] 

## Methods

### NewTestLabel

`func NewTestLabel() *TestLabel`

NewTestLabel instantiates a new TestLabel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestLabelWithDefaults

`func NewTestLabelWithDefaults() *TestLabel`

NewTestLabelWithDefaults instantiates a new TestLabel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabelId

`func (o *TestLabel) GetLabelId() string`

GetLabelId returns the LabelId field if non-nil, zero value otherwise.

### GetLabelIdOk

`func (o *TestLabel) GetLabelIdOk() (*string, bool)`

GetLabelIdOk returns a tuple with the LabelId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabelId

`func (o *TestLabel) SetLabelId(v string)`

SetLabelId sets LabelId field to given value.

### HasLabelId

`func (o *TestLabel) HasLabelId() bool`

HasLabelId returns a boolean if a field has been set.


### GetName

`func (o *TestLabel) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TestLabel) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TestLabel) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TestLabel) HasName() bool`

HasName returns a boolean if a field has been set.


### GetIsBuiltin

`func (o *TestLabel) GetIsBuiltin() bool`

GetIsBuiltin returns the IsBuiltin field if non-nil, zero value otherwise.

### GetIsBuiltinOk

`func (o *TestLabel) GetIsBuiltinOk() (*bool, bool)`

GetIsBuiltinOk returns a tuple with the IsBuiltin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBuiltin

`func (o *TestLabel) SetIsBuiltin(v bool)`

SetIsBuiltin sets IsBuiltin field to given value.

### HasIsBuiltin

`func (o *TestLabel) HasIsBuiltin() bool`

HasIsBuiltin returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


