# HttpMultiEndpointTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]HttpEndpointTestResult**](HttpEndpointTestResult.md) |  | [optional] 
**TotalHits** | Pointer to **int32** | Total number of measurements that match the search criteria. | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationNextAndSelfLink**](PaginationNextAndSelfLink.md) |  | [optional] 

## Methods

### NewHttpMultiEndpointTestResults

`func NewHttpMultiEndpointTestResults() *HttpMultiEndpointTestResults`

NewHttpMultiEndpointTestResults instantiates a new HttpMultiEndpointTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpMultiEndpointTestResultsWithDefaults

`func NewHttpMultiEndpointTestResultsWithDefaults() *HttpMultiEndpointTestResults`

NewHttpMultiEndpointTestResultsWithDefaults instantiates a new HttpMultiEndpointTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *HttpMultiEndpointTestResults) GetResults() []HttpEndpointTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *HttpMultiEndpointTestResults) GetResultsOk() ([]HttpEndpointTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *HttpMultiEndpointTestResults) SetResults(v []HttpEndpointTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *HttpMultiEndpointTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTotalHits

`func (o *HttpMultiEndpointTestResults) GetTotalHits() int32`

GetTotalHits returns the TotalHits field if non-nil, zero value otherwise.

### GetTotalHitsOk

`func (o *HttpMultiEndpointTestResults) GetTotalHitsOk() (*int32, bool)`

GetTotalHitsOk returns a tuple with the TotalHits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalHits

`func (o *HttpMultiEndpointTestResults) SetTotalHits(v int32)`

SetTotalHits sets TotalHits field to given value.

### HasTotalHits

`func (o *HttpMultiEndpointTestResults) HasTotalHits() bool`

HasTotalHits returns a boolean if a field has been set.


### GetStartDate

`func (o *HttpMultiEndpointTestResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *HttpMultiEndpointTestResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *HttpMultiEndpointTestResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *HttpMultiEndpointTestResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *HttpMultiEndpointTestResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *HttpMultiEndpointTestResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *HttpMultiEndpointTestResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *HttpMultiEndpointTestResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *HttpMultiEndpointTestResults) GetLinks() PaginationNextAndSelfLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *HttpMultiEndpointTestResults) GetLinksOk() (*PaginationNextAndSelfLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *HttpMultiEndpointTestResults) SetLinks(v PaginationNextAndSelfLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *HttpMultiEndpointTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


