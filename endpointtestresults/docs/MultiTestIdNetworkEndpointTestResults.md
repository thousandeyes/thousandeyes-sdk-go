# MultiTestIdNetworkEndpointTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]NetworkEndpointTestResult**](NetworkEndpointTestResult.md) |  | [optional] 
**TotalHits** | Pointer to **int32** | Total number of measurements that match the search criteria. | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationNextLink**](PaginationNextLink.md) |  | [optional] 

## Methods

### NewMultiTestIdNetworkEndpointTestResults

`func NewMultiTestIdNetworkEndpointTestResults() *MultiTestIdNetworkEndpointTestResults`

NewMultiTestIdNetworkEndpointTestResults instantiates a new MultiTestIdNetworkEndpointTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMultiTestIdNetworkEndpointTestResultsWithDefaults

`func NewMultiTestIdNetworkEndpointTestResultsWithDefaults() *MultiTestIdNetworkEndpointTestResults`

NewMultiTestIdNetworkEndpointTestResultsWithDefaults instantiates a new MultiTestIdNetworkEndpointTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *MultiTestIdNetworkEndpointTestResults) GetResults() []NetworkEndpointTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *MultiTestIdNetworkEndpointTestResults) GetResultsOk() ([]NetworkEndpointTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *MultiTestIdNetworkEndpointTestResults) SetResults(v []NetworkEndpointTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *MultiTestIdNetworkEndpointTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTotalHits

`func (o *MultiTestIdNetworkEndpointTestResults) GetTotalHits() int32`

GetTotalHits returns the TotalHits field if non-nil, zero value otherwise.

### GetTotalHitsOk

`func (o *MultiTestIdNetworkEndpointTestResults) GetTotalHitsOk() (*int32, bool)`

GetTotalHitsOk returns a tuple with the TotalHits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalHits

`func (o *MultiTestIdNetworkEndpointTestResults) SetTotalHits(v int32)`

SetTotalHits sets TotalHits field to given value.

### HasTotalHits

`func (o *MultiTestIdNetworkEndpointTestResults) HasTotalHits() bool`

HasTotalHits returns a boolean if a field has been set.


### GetStartDate

`func (o *MultiTestIdNetworkEndpointTestResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *MultiTestIdNetworkEndpointTestResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *MultiTestIdNetworkEndpointTestResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *MultiTestIdNetworkEndpointTestResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *MultiTestIdNetworkEndpointTestResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *MultiTestIdNetworkEndpointTestResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *MultiTestIdNetworkEndpointTestResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *MultiTestIdNetworkEndpointTestResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *MultiTestIdNetworkEndpointTestResults) GetLinks() PaginationNextLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *MultiTestIdNetworkEndpointTestResults) GetLinksOk() (*PaginationNextLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *MultiTestIdNetworkEndpointTestResults) SetLinks(v PaginationNextLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *MultiTestIdNetworkEndpointTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


