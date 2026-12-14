# DynamicTests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tests** | Pointer to [**[]DynamicTest**](DynamicTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewDynamicTests

`func NewDynamicTests() *DynamicTests`

NewDynamicTests instantiates a new DynamicTests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDynamicTestsWithDefaults

`func NewDynamicTestsWithDefaults() *DynamicTests`

NewDynamicTestsWithDefaults instantiates a new DynamicTests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTests

`func (o *DynamicTests) GetTests() []DynamicTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *DynamicTests) GetTestsOk() ([]DynamicTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *DynamicTests) SetTests(v []DynamicTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *DynamicTests) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLinks

`func (o *DynamicTests) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DynamicTests) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DynamicTests) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DynamicTests) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


