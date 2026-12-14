# FtpServerTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]FtpServerTestResult**](FtpServerTestResult.md) |  | [optional] 
**Test** | Pointer to [**SimpleTest**](SimpleTest.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewFtpServerTestResults

`func NewFtpServerTestResults() *FtpServerTestResults`

NewFtpServerTestResults instantiates a new FtpServerTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFtpServerTestResultsWithDefaults

`func NewFtpServerTestResultsWithDefaults() *FtpServerTestResults`

NewFtpServerTestResultsWithDefaults instantiates a new FtpServerTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *FtpServerTestResults) GetResults() []FtpServerTestResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *FtpServerTestResults) GetResultsOk() ([]FtpServerTestResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *FtpServerTestResults) SetResults(v []FtpServerTestResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *FtpServerTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *FtpServerTestResults) GetTest() SimpleTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *FtpServerTestResults) GetTestOk() (*SimpleTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *FtpServerTestResults) SetTest(v SimpleTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *FtpServerTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetStartDate

`func (o *FtpServerTestResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *FtpServerTestResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *FtpServerTestResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *FtpServerTestResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *FtpServerTestResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *FtpServerTestResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *FtpServerTestResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *FtpServerTestResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *FtpServerTestResults) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *FtpServerTestResults) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *FtpServerTestResults) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *FtpServerTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


