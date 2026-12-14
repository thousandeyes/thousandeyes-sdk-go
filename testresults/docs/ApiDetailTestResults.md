# ApiDetailTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]ApiDetailTestResult**](ApiDetailTestResult.md) |  | [optional] 
**Test** | Pointer to [**SimpleTest**](SimpleTest.md) |  | [optional] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewApiDetailTestResults

`func NewApiDetailTestResults() *ApiDetailTestResults`

NewApiDetailTestResults instantiates a new ApiDetailTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDetailTestResultsWithDefaults

`func NewApiDetailTestResultsWithDefaults() *ApiDetailTestResults`

NewApiDetailTestResultsWithDefaults instantiates a new ApiDetailTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *ApiDetailTestResults) GetResults() []ApiDetailTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *ApiDetailTestResults) GetResultsOk() ([]ApiDetailTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *ApiDetailTestResults) SetResults(v []ApiDetailTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *ApiDetailTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *ApiDetailTestResults) GetTest() SimpleTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *ApiDetailTestResults) GetTestOk() (*SimpleTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *ApiDetailTestResults) SetTest(v SimpleTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *ApiDetailTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetLinks

`func (o *ApiDetailTestResults) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiDetailTestResults) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiDetailTestResults) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiDetailTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


