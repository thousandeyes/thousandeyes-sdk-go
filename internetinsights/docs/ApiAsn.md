# ApiAsn

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | ASN (Autonomous Systems Number) | [optional] 
**Name** | Pointer to **string** | ASN (Autonomous Systems Number) name | [optional] 

## Methods

### NewApiAsn

`func NewApiAsn() *ApiAsn`

NewApiAsn instantiates a new ApiAsn object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiAsnWithDefaults

`func NewApiAsnWithDefaults() *ApiAsn`

NewApiAsnWithDefaults instantiates a new ApiAsn object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ApiAsn) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ApiAsn) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ApiAsn) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *ApiAsn) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *ApiAsn) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiAsn) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiAsn) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiAsn) HasName() bool`

HasName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


