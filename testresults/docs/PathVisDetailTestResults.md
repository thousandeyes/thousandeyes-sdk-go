# PathVisDetailTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]PathVisDetailTestResult**](PathVisDetailTestResult.md) |  | [optional] 
**Test** | Pointer to [**SimpleTest**](SimpleTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewPathVisDetailTestResults

`func NewPathVisDetailTestResults() *PathVisDetailTestResults`

NewPathVisDetailTestResults instantiates a new PathVisDetailTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisDetailTestResultsWithDefaults

`func NewPathVisDetailTestResultsWithDefaults() *PathVisDetailTestResults`

NewPathVisDetailTestResultsWithDefaults instantiates a new PathVisDetailTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *PathVisDetailTestResults) GetResults() []PathVisDetailTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *PathVisDetailTestResults) GetResultsOk() ([]PathVisDetailTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *PathVisDetailTestResults) SetResults(v []PathVisDetailTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *PathVisDetailTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *PathVisDetailTestResults) GetTest() SimpleTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *PathVisDetailTestResults) GetTestOk() (*SimpleTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *PathVisDetailTestResults) SetTest(v SimpleTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *PathVisDetailTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetLinks

`func (o *PathVisDetailTestResults) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PathVisDetailTestResults) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PathVisDetailTestResults) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PathVisDetailTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


