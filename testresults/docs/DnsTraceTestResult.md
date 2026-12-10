# DnsTraceTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**Output** | Pointer to **string** | Verbose output from the trace request | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered | [optional] [readonly] 
**Queries** | Pointer to **int32** | How many queries were required to get to the requested result | [optional] [readonly] 
**FailedQueries** | Pointer to **int32** | How many queries failed while getting to the requested result | [optional] [readonly] 
**FinalServerQueried** | Pointer to **string** | DNS server that provided the final result | [optional] [readonly] 
**FinalQueryTime** | Pointer to **int32** | How long the final query took to return a response | [optional] [readonly] 
**Mappings** | Pointer to **string** | Final mappings returned from the request | [optional] [readonly] 

## Methods

### NewDnsTraceTestResult

`func NewDnsTraceTestResult() *DnsTraceTestResult`

NewDnsTraceTestResult instantiates a new DnsTraceTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsTraceTestResultWithDefaults

`func NewDnsTraceTestResultWithDefaults() *DnsTraceTestResult`

NewDnsTraceTestResultWithDefaults instantiates a new DnsTraceTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *DnsTraceTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *DnsTraceTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *DnsTraceTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *DnsTraceTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *DnsTraceTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *DnsTraceTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *DnsTraceTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *DnsTraceTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *DnsTraceTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsTraceTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsTraceTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsTraceTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *DnsTraceTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *DnsTraceTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *DnsTraceTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *DnsTraceTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *DnsTraceTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *DnsTraceTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *DnsTraceTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *DnsTraceTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *DnsTraceTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *DnsTraceTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *DnsTraceTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *DnsTraceTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetOutput

`func (o *DnsTraceTestResult) GetOutput() string`

GetOutput returns the Output field if non-nil, zero value otherwise.

### GetOutputOk

`func (o *DnsTraceTestResult) GetOutputOk() (*string, bool)`

GetOutputOk returns a tuple with the Output field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOutput

`func (o *DnsTraceTestResult) SetOutput(v string)`

SetOutput sets Output field to given value.

### HasOutput

`func (o *DnsTraceTestResult) HasOutput() bool`

HasOutput returns a boolean if a field has been set.


### GetErrorDetails

`func (o *DnsTraceTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *DnsTraceTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *DnsTraceTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *DnsTraceTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetQueries

`func (o *DnsTraceTestResult) GetQueries() int32`

GetQueries returns the Queries field if non-nil, zero value otherwise.

### GetQueriesOk

`func (o *DnsTraceTestResult) GetQueriesOk() (*int32, bool)`

GetQueriesOk returns a tuple with the Queries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQueries

`func (o *DnsTraceTestResult) SetQueries(v int32)`

SetQueries sets Queries field to given value.

### HasQueries

`func (o *DnsTraceTestResult) HasQueries() bool`

HasQueries returns a boolean if a field has been set.


### GetFailedQueries

`func (o *DnsTraceTestResult) GetFailedQueries() int32`

GetFailedQueries returns the FailedQueries field if non-nil, zero value otherwise.

### GetFailedQueriesOk

`func (o *DnsTraceTestResult) GetFailedQueriesOk() (*int32, bool)`

GetFailedQueriesOk returns a tuple with the FailedQueries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailedQueries

`func (o *DnsTraceTestResult) SetFailedQueries(v int32)`

SetFailedQueries sets FailedQueries field to given value.

### HasFailedQueries

`func (o *DnsTraceTestResult) HasFailedQueries() bool`

HasFailedQueries returns a boolean if a field has been set.


### GetFinalServerQueried

`func (o *DnsTraceTestResult) GetFinalServerQueried() string`

GetFinalServerQueried returns the FinalServerQueried field if non-nil, zero value otherwise.

### GetFinalServerQueriedOk

`func (o *DnsTraceTestResult) GetFinalServerQueriedOk() (*string, bool)`

GetFinalServerQueriedOk returns a tuple with the FinalServerQueried field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinalServerQueried

`func (o *DnsTraceTestResult) SetFinalServerQueried(v string)`

SetFinalServerQueried sets FinalServerQueried field to given value.

### HasFinalServerQueried

`func (o *DnsTraceTestResult) HasFinalServerQueried() bool`

HasFinalServerQueried returns a boolean if a field has been set.


### GetFinalQueryTime

`func (o *DnsTraceTestResult) GetFinalQueryTime() int32`

GetFinalQueryTime returns the FinalQueryTime field if non-nil, zero value otherwise.

### GetFinalQueryTimeOk

`func (o *DnsTraceTestResult) GetFinalQueryTimeOk() (*int32, bool)`

GetFinalQueryTimeOk returns a tuple with the FinalQueryTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinalQueryTime

`func (o *DnsTraceTestResult) SetFinalQueryTime(v int32)`

SetFinalQueryTime sets FinalQueryTime field to given value.

### HasFinalQueryTime

`func (o *DnsTraceTestResult) HasFinalQueryTime() bool`

HasFinalQueryTime returns a boolean if a field has been set.


### GetMappings

`func (o *DnsTraceTestResult) GetMappings() string`

GetMappings returns the Mappings field if non-nil, zero value otherwise.

### GetMappingsOk

`func (o *DnsTraceTestResult) GetMappingsOk() (*string, bool)`

GetMappingsOk returns a tuple with the Mappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappings

`func (o *DnsTraceTestResult) SetMappings(v string)`

SetMappings sets Mappings field to given value.

### HasMappings

`func (o *DnsTraceTestResult) HasMappings() bool`

HasMappings returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


