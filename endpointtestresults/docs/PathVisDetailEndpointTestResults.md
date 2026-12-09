# PathVisDetailEndpointTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]PathVisDetailEndpointTestResult**](PathVisDetailEndpointTestResult.md) |  | [optional] 
**Test** | Pointer to [**EndpointTest**](EndpointTest.md) | The scheduled test configuration. Omitted when the user lacks the &#x60;View endpoint experience tests&#x60; permission. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewPathVisDetailEndpointTestResults

`func NewPathVisDetailEndpointTestResults() *PathVisDetailEndpointTestResults`

NewPathVisDetailEndpointTestResults instantiates a new PathVisDetailEndpointTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisDetailEndpointTestResultsWithDefaults

`func NewPathVisDetailEndpointTestResultsWithDefaults() *PathVisDetailEndpointTestResults`

NewPathVisDetailEndpointTestResultsWithDefaults instantiates a new PathVisDetailEndpointTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *PathVisDetailEndpointTestResults) GetResults() []PathVisDetailEndpointTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *PathVisDetailEndpointTestResults) GetResultsOk() ([]PathVisDetailEndpointTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *PathVisDetailEndpointTestResults) SetResults(v []PathVisDetailEndpointTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *PathVisDetailEndpointTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *PathVisDetailEndpointTestResults) GetTest() EndpointTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *PathVisDetailEndpointTestResults) GetTestOk() (*EndpointTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *PathVisDetailEndpointTestResults) SetTest(v EndpointTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *PathVisDetailEndpointTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetLinks

`func (o *PathVisDetailEndpointTestResults) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PathVisDetailEndpointTestResults) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PathVisDetailEndpointTestResults) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PathVisDetailEndpointTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


