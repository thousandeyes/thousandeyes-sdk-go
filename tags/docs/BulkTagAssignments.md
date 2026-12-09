# BulkTagAssignments

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tags** | Pointer to [**[]BulkTagAssignment**](BulkTagAssignment.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewBulkTagAssignments

`func NewBulkTagAssignments() *BulkTagAssignments`

NewBulkTagAssignments instantiates a new BulkTagAssignments object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkTagAssignmentsWithDefaults

`func NewBulkTagAssignmentsWithDefaults() *BulkTagAssignments`

NewBulkTagAssignmentsWithDefaults instantiates a new BulkTagAssignments object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTags

`func (o *BulkTagAssignments) GetTags() []BulkTagAssignment`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *BulkTagAssignments) GetTagsOk() ([]BulkTagAssignment, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *BulkTagAssignments) SetTags(v []BulkTagAssignment)`

SetTags sets Tags field to given value.

### HasTags

`func (o *BulkTagAssignments) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetLinks

`func (o *BulkTagAssignments) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BulkTagAssignments) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BulkTagAssignments) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BulkTagAssignments) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


