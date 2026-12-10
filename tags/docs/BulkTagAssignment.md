# BulkTagAssignment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assignments** | Pointer to [**[]Assignment**](Assignment.md) |  | [optional] 
**TagId** | Pointer to **string** | The ID of the tag to assign | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewBulkTagAssignment

`func NewBulkTagAssignment() *BulkTagAssignment`

NewBulkTagAssignment instantiates a new BulkTagAssignment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBulkTagAssignmentWithDefaults

`func NewBulkTagAssignmentWithDefaults() *BulkTagAssignment`

NewBulkTagAssignmentWithDefaults instantiates a new BulkTagAssignment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssignments

`func (o *BulkTagAssignment) GetAssignments() []Assignment`

GetAssignments returns the Assignments field if non-nil, zero value otherwise.

### GetAssignmentsOk

`func (o *BulkTagAssignment) GetAssignmentsOk() ([]Assignment, bool)`

GetAssignmentsOk returns a tuple with the Assignments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssignments

`func (o *BulkTagAssignment) SetAssignments(v []Assignment)`

SetAssignments sets Assignments field to given value.

### HasAssignments

`func (o *BulkTagAssignment) HasAssignments() bool`

HasAssignments returns a boolean if a field has been set.


### GetTagId

`func (o *BulkTagAssignment) GetTagId() string`

GetTagId returns the TagId field if non-nil, zero value otherwise.

### GetTagIdOk

`func (o *BulkTagAssignment) GetTagIdOk() (*string, bool)`

GetTagIdOk returns a tuple with the TagId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagId

`func (o *BulkTagAssignment) SetTagId(v string)`

SetTagId sets TagId field to given value.

### HasTagId

`func (o *BulkTagAssignment) HasTagId() bool`

HasTagId returns a boolean if a field has been set.


### GetLinks

`func (o *BulkTagAssignment) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BulkTagAssignment) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BulkTagAssignment) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BulkTagAssignment) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


