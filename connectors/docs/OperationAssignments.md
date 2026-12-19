# OperationAssignments

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | Pointer to **[]string** |  | [optional]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional]
**Operations** | Pointer to [**[]OperationReference**](OperationReference.md) |  | [optional]

## Methods

### NewOperationAssignments

`func NewOperationAssignments() *OperationAssignments`

NewOperationAssignments instantiates a new OperationAssignments object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationAssignmentsWithDefaults

`func NewOperationAssignmentsWithDefaults() *OperationAssignments`

NewOperationAssignmentsWithDefaults instantiates a new OperationAssignments object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *OperationAssignments) GetItems() []string`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *OperationAssignments) GetItemsOk() ([]string, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *OperationAssignments) SetItems(v []string)`

SetItems sets Items field to given value.

### HasItems

`func (o *OperationAssignments) HasItems() bool`

HasItems returns a boolean if a field has been set.


### GetLinks

`func (o *OperationAssignments) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *OperationAssignments) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *OperationAssignments) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *OperationAssignments) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetOperations

`func (o *OperationAssignments) GetOperations() []OperationReference`

GetOperations returns the Operations field if non-nil, zero value otherwise.

### GetOperationsOk

`func (o *OperationAssignments) GetOperationsOk() ([]OperationReference, bool)`

GetOperationsOk returns a tuple with the Operations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperations

`func (o *OperationAssignments) SetOperations(v []OperationReference)`

SetOperations sets Operations field to given value.

### HasOperations

`func (o *OperationAssignments) HasOperations() bool`

HasOperations returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
