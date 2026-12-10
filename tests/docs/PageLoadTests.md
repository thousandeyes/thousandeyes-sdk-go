# PageLoadTests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tests** | Pointer to [**[]UnexpandedPageLoadTest**](UnexpandedPageLoadTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewPageLoadTests

`func NewPageLoadTests() *PageLoadTests`

NewPageLoadTests instantiates a new PageLoadTests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLoadTestsWithDefaults

`func NewPageLoadTestsWithDefaults() *PageLoadTests`

NewPageLoadTestsWithDefaults instantiates a new PageLoadTests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTests

`func (o *PageLoadTests) GetTests() []UnexpandedPageLoadTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *PageLoadTests) GetTestsOk() ([]UnexpandedPageLoadTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *PageLoadTests) SetTests(v []UnexpandedPageLoadTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *PageLoadTests) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLinks

`func (o *PageLoadTests) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PageLoadTests) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PageLoadTests) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PageLoadTests) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


