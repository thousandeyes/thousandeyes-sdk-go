# BulkTagResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tags** | Pointer to [**[]Tag**](Tag.md) |  | [optional] 
**Errors** | Pointer to [**[]TagBulkCreateError**](TagBulkCreateError.md) |  | [optional] [readonly] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewBulkTagResponse

`func NewBulkTagResponse() *BulkTagResponse`

NewBulkTagResponse instantiates a new BulkTagResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkTagResponseWithDefaults

`func NewBulkTagResponseWithDefaults() *BulkTagResponse`

NewBulkTagResponseWithDefaults instantiates a new BulkTagResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTags

`func (o *BulkTagResponse) GetTags() []Tag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *BulkTagResponse) GetTagsOk() ([]Tag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *BulkTagResponse) SetTags(v []Tag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *BulkTagResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetErrors

`func (o *BulkTagResponse) GetErrors() []TagBulkCreateError`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *BulkTagResponse) GetErrorsOk() ([]TagBulkCreateError, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *BulkTagResponse) SetErrors(v []TagBulkCreateError)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *BulkTagResponse) HasErrors() bool`

HasErrors returns a boolean if a field has been set.


### GetLinks

`func (o *BulkTagResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BulkTagResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BulkTagResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BulkTagResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


