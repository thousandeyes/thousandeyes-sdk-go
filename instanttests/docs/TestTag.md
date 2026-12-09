# TestTag

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique tag ID. | [optional] 
**Key** | Pointer to **string** | Tag key. For example, \&quot;Location\&quot; or \&quot;Department\&quot;. | [optional] 
**Value** | Pointer to **string** | Tag value. For example, \&quot;San Francisco\&quot; or \&quot;Engineering\&quot;. | [optional] 

## Methods

### NewTestTag

`func NewTestTag() *TestTag`

NewTestTag instantiates a new TestTag object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestTagWithDefaults

`func NewTestTagWithDefaults() *TestTag`

NewTestTagWithDefaults instantiates a new TestTag object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *TestTag) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *TestTag) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *TestTag) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *TestTag) HasId() bool`

HasId returns a boolean if a field has been set.


### GetKey

`func (o *TestTag) GetKey() string`

GetKey returns the Key field if non-nil, zero value otherwise.

### GetKeyOk

`func (o *TestTag) GetKeyOk() (*string, bool)`

GetKeyOk returns a tuple with the Key field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKey

`func (o *TestTag) SetKey(v string)`

SetKey sets Key field to given value.

### HasKey

`func (o *TestTag) HasKey() bool`

HasKey returns a boolean if a field has been set.


### GetValue

`func (o *TestTag) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *TestTag) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *TestTag) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *TestTag) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


