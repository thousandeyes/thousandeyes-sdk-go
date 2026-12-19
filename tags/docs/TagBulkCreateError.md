# TagBulkCreateError

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tag** | Pointer to [**map[string]TagInfo**](TagInfo.md) |  | [optional] 
**ResponseCode** | Pointer to **int32** | HTTP response code. | [optional] 
**Message** | Pointer to **string** | Status or error message. | [optional] 
**Errors** | Pointer to [**[]ValidationErrorItem**](ValidationErrorItem.md) | Structured error details for this item. For duplicate tags, includes one entry for each distinct matching tag ID, with &#x60;field&#x60; set to &#x60;tagId&#x60; and the ID returned in &#x60;message&#x60;. Omitted for failures that do not include structured error details. | [optional] [readonly] 

## Methods

### NewTagBulkCreateError

`func NewTagBulkCreateError() *TagBulkCreateError`

NewTagBulkCreateError instantiates a new TagBulkCreateError object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTagBulkCreateErrorWithDefaults

`func NewTagBulkCreateErrorWithDefaults() *TagBulkCreateError`

NewTagBulkCreateErrorWithDefaults instantiates a new TagBulkCreateError object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTag

`func (o *TagBulkCreateError) GetTag() map[string]TagInfo`

GetTag returns the Tag field if non-nil, zero value otherwise.

### GetTagOk

`func (o *TagBulkCreateError) GetTagOk() (*map[string]TagInfo, bool)`

GetTagOk returns a tuple with the Tag field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTag

`func (o *TagBulkCreateError) SetTag(v map[string]TagInfo)`

SetTag sets Tag field to given value.

### HasTag

`func (o *TagBulkCreateError) HasTag() bool`

HasTag returns a boolean if a field has been set.


### GetResponseCode

`func (o *TagBulkCreateError) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *TagBulkCreateError) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *TagBulkCreateError) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *TagBulkCreateError) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetMessage

`func (o *TagBulkCreateError) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *TagBulkCreateError) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *TagBulkCreateError) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *TagBulkCreateError) HasMessage() bool`

HasMessage returns a boolean if a field has been set.


### GetErrors

`func (o *TagBulkCreateError) GetErrors() []ValidationErrorItem`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *TagBulkCreateError) GetErrorsOk() ([]ValidationErrorItem, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *TagBulkCreateError) SetErrors(v []ValidationErrorItem)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *TagBulkCreateError) HasErrors() bool`

HasErrors returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


