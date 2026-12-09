# PageLoadTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]PageLoadTestResult**](PageLoadTestResult.md) |  | [optional] 
**Test** | Pointer to [**SimpleTest**](SimpleTest.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewPageLoadTestResults

`func NewPageLoadTestResults() *PageLoadTestResults`

NewPageLoadTestResults instantiates a new PageLoadTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLoadTestResultsWithDefaults

`func NewPageLoadTestResultsWithDefaults() *PageLoadTestResults`

NewPageLoadTestResultsWithDefaults instantiates a new PageLoadTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *PageLoadTestResults) GetResults() []PageLoadTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *PageLoadTestResults) GetResultsOk() ([]PageLoadTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *PageLoadTestResults) SetResults(v []PageLoadTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *PageLoadTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *PageLoadTestResults) GetTest() SimpleTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *PageLoadTestResults) GetTestOk() (*SimpleTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *PageLoadTestResults) SetTest(v SimpleTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *PageLoadTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetStartDate

`func (o *PageLoadTestResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *PageLoadTestResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *PageLoadTestResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *PageLoadTestResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *PageLoadTestResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *PageLoadTestResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *PageLoadTestResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *PageLoadTestResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *PageLoadTestResults) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PageLoadTestResults) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PageLoadTestResults) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PageLoadTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


