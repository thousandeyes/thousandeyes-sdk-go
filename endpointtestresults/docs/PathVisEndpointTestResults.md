# PathVisEndpointTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]PathVisEndpointTestResult**](PathVisEndpointTestResult.md) |  | [optional] 
**Test** | Pointer to [**EndpointTest**](EndpointTest.md) | The scheduled test configuration. Omitted when the user lacks the &#x60;View endpoint experience tests&#x60; permission. | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationNextAndSelfLink**](PaginationNextAndSelfLink.md) |  | [optional] 

## Methods

### NewPathVisEndpointTestResults

`func NewPathVisEndpointTestResults() *PathVisEndpointTestResults`

NewPathVisEndpointTestResults instantiates a new PathVisEndpointTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisEndpointTestResultsWithDefaults

`func NewPathVisEndpointTestResultsWithDefaults() *PathVisEndpointTestResults`

NewPathVisEndpointTestResultsWithDefaults instantiates a new PathVisEndpointTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *PathVisEndpointTestResults) GetResults() []PathVisEndpointTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *PathVisEndpointTestResults) GetResultsOk() ([]PathVisEndpointTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *PathVisEndpointTestResults) SetResults(v []PathVisEndpointTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *PathVisEndpointTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *PathVisEndpointTestResults) GetTest() EndpointTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *PathVisEndpointTestResults) GetTestOk() (*EndpointTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *PathVisEndpointTestResults) SetTest(v EndpointTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *PathVisEndpointTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetStartDate

`func (o *PathVisEndpointTestResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *PathVisEndpointTestResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *PathVisEndpointTestResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *PathVisEndpointTestResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *PathVisEndpointTestResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *PathVisEndpointTestResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *PathVisEndpointTestResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *PathVisEndpointTestResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *PathVisEndpointTestResults) GetLinks() PaginationNextAndSelfLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PathVisEndpointTestResults) GetLinksOk() (*PaginationNextAndSelfLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PathVisEndpointTestResults) SetLinks(v PaginationNextAndSelfLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PathVisEndpointTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


