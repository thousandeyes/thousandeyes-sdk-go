# Assignment

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Object Id | [optional] 
**Type** | Pointer to [**AssignmentType**](AssignmentType.md) |  | [optional] 

## Methods

### NewAssignment

`func NewAssignment() *Assignment`

NewAssignment instantiates a new Assignment object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAssignmentWithDefaults

`func NewAssignmentWithDefaults() *Assignment`

NewAssignmentWithDefaults instantiates a new Assignment object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Assignment) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Assignment) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Assignment) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Assignment) HasId() bool`

HasId returns a boolean if a field has been set.


### GetType

`func (o *Assignment) GetType() AssignmentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Assignment) GetTypeOk() (*AssignmentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Assignment) SetType(v AssignmentType)`

SetType sets Type field to given value.

### HasType

`func (o *Assignment) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


