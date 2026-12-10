# ConsoleLogsTestResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]ConsoleLogsResult**](ConsoleLogsResult.md) |  | [optional] 
**Test** | Pointer to [**SimpleTest**](SimpleTest.md) |  | [optional] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewConsoleLogsTestResults

`func NewConsoleLogsTestResults() *ConsoleLogsTestResults`

NewConsoleLogsTestResults instantiates a new ConsoleLogsTestResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConsoleLogsTestResultsWithDefaults

`func NewConsoleLogsTestResultsWithDefaults() *ConsoleLogsTestResults`

NewConsoleLogsTestResultsWithDefaults instantiates a new ConsoleLogsTestResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *ConsoleLogsTestResults) GetResults() []ConsoleLogsResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *ConsoleLogsTestResults) GetResultsOk() ([]ConsoleLogsResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *ConsoleLogsTestResults) SetResults(v []ConsoleLogsResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *ConsoleLogsTestResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *ConsoleLogsTestResults) GetTest() SimpleTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *ConsoleLogsTestResults) GetTestOk() (*SimpleTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *ConsoleLogsTestResults) SetTest(v SimpleTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *ConsoleLogsTestResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetLinks

`func (o *ConsoleLogsTestResults) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ConsoleLogsTestResults) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ConsoleLogsTestResults) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ConsoleLogsTestResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


