# ApiPredefinedVariable

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Variable name. Must be unique. | [optional] 
**Value** | Pointer to **string** | Variable value, will be treated as string. | [optional] 

## Methods

### NewApiPredefinedVariable

`func NewApiPredefinedVariable() *ApiPredefinedVariable`

NewApiPredefinedVariable instantiates a new ApiPredefinedVariable object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiPredefinedVariableWithDefaults

`func NewApiPredefinedVariableWithDefaults() *ApiPredefinedVariable`

NewApiPredefinedVariableWithDefaults instantiates a new ApiPredefinedVariable object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApiPredefinedVariable) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiPredefinedVariable) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiPredefinedVariable) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiPredefinedVariable) HasName() bool`

HasName returns a boolean if a field has been set.


### GetValue

`func (o *ApiPredefinedVariable) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApiPredefinedVariable) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApiPredefinedVariable) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApiPredefinedVariable) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


