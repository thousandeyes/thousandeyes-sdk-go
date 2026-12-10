# Tests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tests** | Pointer to [**[]SimpleTest**](SimpleTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewTests

`func NewTests() *Tests`

NewTests instantiates a new Tests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestsWithDefaults

`func NewTestsWithDefaults() *Tests`

NewTestsWithDefaults instantiates a new Tests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTests

`func (o *Tests) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *Tests) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *Tests) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *Tests) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLinks

`func (o *Tests) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Tests) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Tests) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Tests) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


