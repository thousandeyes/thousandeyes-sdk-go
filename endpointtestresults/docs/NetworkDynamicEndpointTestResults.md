# NetworkDynamicEndpointTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]NetworkDynamicEndpointTestResult**](NetworkDynamicEndpointTestResult.md) |  | [optional] 
**Test** | Pointer to [**DynamicTest**](DynamicTest.md) |  | [optional] 
**TotalHits** | Pointer to **int32** | Total number of measurements that match the search criteria. | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationNextLink**](PaginationNextLink.md) |  | [optional] 

## Methods

### NewNetworkDynamicEndpointTestResults

`func NewNetworkDynamicEndpointTestResults() *NetworkDynamicEndpointTestResults`

NewNetworkDynamicEndpointTestResults instantiates a new NetworkDynamicEndpointTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkDynamicEndpointTestResultsWithDefaults

`func NewNetworkDynamicEndpointTestResultsWithDefaults() *NetworkDynamicEndpointTestResults`

NewNetworkDynamicEndpointTestResultsWithDefaults instantiates a new NetworkDynamicEndpointTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *NetworkDynamicEndpointTestResults) GetResults() []NetworkDynamicEndpointTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *NetworkDynamicEndpointTestResults) GetResultsOk() ([]NetworkDynamicEndpointTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *NetworkDynamicEndpointTestResults) SetResults(v []NetworkDynamicEndpointTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *NetworkDynamicEndpointTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *NetworkDynamicEndpointTestResults) GetTest() DynamicTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *NetworkDynamicEndpointTestResults) GetTestOk() (*DynamicTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *NetworkDynamicEndpointTestResults) SetTest(v DynamicTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *NetworkDynamicEndpointTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetTotalHits

`func (o *NetworkDynamicEndpointTestResults) GetTotalHits() int32`

GetTotalHits returns the TotalHits field if non-nil, zero value otherwise.

### GetTotalHitsOk

`func (o *NetworkDynamicEndpointTestResults) GetTotalHitsOk() (*int32, bool)`

GetTotalHitsOk returns a tuple with the TotalHits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalHits

`func (o *NetworkDynamicEndpointTestResults) SetTotalHits(v int32)`

SetTotalHits sets TotalHits field to given value.

### HasTotalHits

`func (o *NetworkDynamicEndpointTestResults) HasTotalHits() bool`

HasTotalHits returns a boolean if a field has been set.


### GetStartDate

`func (o *NetworkDynamicEndpointTestResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *NetworkDynamicEndpointTestResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *NetworkDynamicEndpointTestResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *NetworkDynamicEndpointTestResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *NetworkDynamicEndpointTestResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *NetworkDynamicEndpointTestResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *NetworkDynamicEndpointTestResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *NetworkDynamicEndpointTestResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *NetworkDynamicEndpointTestResults) GetLinks() PaginationNextLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *NetworkDynamicEndpointTestResults) GetLinksOk() (*PaginationNextLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *NetworkDynamicEndpointTestResults) SetLinks(v PaginationNextLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *NetworkDynamicEndpointTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


