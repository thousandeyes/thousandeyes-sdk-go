# OperationReference

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The operation ID. |
**Type** | **string** | The operation type. |
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional]

## Methods

### NewOperationReference

`func NewOperationReference(id string, type_ string) *OperationReference`

NewOperationReference instantiates a new OperationReference object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOperationReferenceWithDefaults

`func NewOperationReferenceWithDefaults() *OperationReference`

NewOperationReferenceWithDefaults instantiates a new OperationReference object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OperationReference) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OperationReference) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OperationReference) SetId(v string)`

SetId sets Id field to given value.


### GetType

`func (o *OperationReference) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OperationReference) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OperationReference) SetType(v string)`

SetType sets Type field to given value.


### GetLinks

`func (o *OperationReference) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *OperationReference) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *OperationReference) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *OperationReference) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
