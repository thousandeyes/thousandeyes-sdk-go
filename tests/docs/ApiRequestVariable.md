# ApiRequestVariable

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Variable name | [optional] 
**Value** | Pointer to **string** | The JSON path of data within the Response Body to assign to this variable. | [optional] 

## Methods

### NewApiRequestVariable

`func NewApiRequestVariable() *ApiRequestVariable`

NewApiRequestVariable instantiates a new ApiRequestVariable object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiRequestVariableWithDefaults

`func NewApiRequestVariableWithDefaults() *ApiRequestVariable`

NewApiRequestVariableWithDefaults instantiates a new ApiRequestVariable object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApiRequestVariable) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiRequestVariable) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiRequestVariable) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiRequestVariable) HasName() bool`

HasName returns a boolean if a field has been set.


### GetValue

`func (o *ApiRequestVariable) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApiRequestVariable) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApiRequestVariable) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApiRequestVariable) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


