# ValidationErrorItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Code** | Pointer to **string** | (Optional) A unique error type/code that can be referenced in the documentation for further details. | [optional] 
**Field** | Pointer to **string** | Identifies the field that triggered this particular error. | [optional] 
**Message** | Pointer to **string** | A short, human-readable summary of the error. | [optional] 

## Methods

### NewValidationErrorItem

`func NewValidationErrorItem() *ValidationErrorItem`

NewValidationErrorItem instantiates a new ValidationErrorItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewValidationErrorItemWithDefaults

`func NewValidationErrorItemWithDefaults() *ValidationErrorItem`

NewValidationErrorItemWithDefaults instantiates a new ValidationErrorItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCode

`func (o *ValidationErrorItem) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *ValidationErrorItem) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *ValidationErrorItem) SetCode(v string)`

SetCode sets Code field to given value.

### HasCode

`func (o *ValidationErrorItem) HasCode() bool`

HasCode returns a boolean if a field has been set.


### GetField

`func (o *ValidationErrorItem) GetField() string`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *ValidationErrorItem) GetFieldOk() (*string, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *ValidationErrorItem) SetField(v string)`

SetField sets Field field to given value.

### HasField

`func (o *ValidationErrorItem) HasField() bool`

HasField returns a boolean if a field has been set.


### GetMessage

`func (o *ValidationErrorItem) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *ValidationErrorItem) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *ValidationErrorItem) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *ValidationErrorItem) HasMessage() bool`

HasMessage returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


