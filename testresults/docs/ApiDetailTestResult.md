# ApiDetailTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ApiTransactionTime** | Pointer to **float32** | Elapsed execution time of the API steps. | [optional] [readonly] 
**Completion** | Pointer to **float32** | Percentage of steps which completed successfully and passed assertions. | [optional] [readonly] 
**ErrorType** | Pointer to **string** | Type of error encountered. | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered | [optional] [readonly] 
**Requests** | Pointer to [**[]ApiRequestDetail**](ApiRequestDetail.md) |  | [optional] 

## Methods

### NewApiDetailTestResult

`func NewApiDetailTestResult() *ApiDetailTestResult`

NewApiDetailTestResult instantiates a new ApiDetailTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDetailTestResultWithDefaults

`func NewApiDetailTestResultWithDefaults() *ApiDetailTestResult`

NewApiDetailTestResultWithDefaults instantiates a new ApiDetailTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *ApiDetailTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ApiDetailTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ApiDetailTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *ApiDetailTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *ApiDetailTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *ApiDetailTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *ApiDetailTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *ApiDetailTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *ApiDetailTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiDetailTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiDetailTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiDetailTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *ApiDetailTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *ApiDetailTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *ApiDetailTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *ApiDetailTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *ApiDetailTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *ApiDetailTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *ApiDetailTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *ApiDetailTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *ApiDetailTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *ApiDetailTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *ApiDetailTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *ApiDetailTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetApiTransactionTime

`func (o *ApiDetailTestResult) GetApiTransactionTime() float32`

GetApiTransactionTime returns the ApiTransactionTime field if non-nil, zero value otherwise.

### GetApiTransactionTimeOk

`func (o *ApiDetailTestResult) GetApiTransactionTimeOk() (*float32, bool)`

GetApiTransactionTimeOk returns a tuple with the ApiTransactionTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiTransactionTime

`func (o *ApiDetailTestResult) SetApiTransactionTime(v float32)`

SetApiTransactionTime sets ApiTransactionTime field to given value.

### HasApiTransactionTime

`func (o *ApiDetailTestResult) HasApiTransactionTime() bool`

HasApiTransactionTime returns a boolean if a field has been set.


### GetCompletion

`func (o *ApiDetailTestResult) GetCompletion() float32`

GetCompletion returns the Completion field if non-nil, zero value otherwise.

### GetCompletionOk

`func (o *ApiDetailTestResult) GetCompletionOk() (*float32, bool)`

GetCompletionOk returns a tuple with the Completion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletion

`func (o *ApiDetailTestResult) SetCompletion(v float32)`

SetCompletion sets Completion field to given value.

### HasCompletion

`func (o *ApiDetailTestResult) HasCompletion() bool`

HasCompletion returns a boolean if a field has been set.


### GetErrorType

`func (o *ApiDetailTestResult) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *ApiDetailTestResult) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *ApiDetailTestResult) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *ApiDetailTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetErrorDetails

`func (o *ApiDetailTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *ApiDetailTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *ApiDetailTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *ApiDetailTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetRequests

`func (o *ApiDetailTestResult) GetRequests() []ApiRequestDetail`

GetRequests returns the Requests field if non-nil, zero value otherwise.

### GetRequestsOk

`func (o *ApiDetailTestResult) GetRequestsOk() ([]ApiRequestDetail, bool)`

GetRequestsOk returns a tuple with the Requests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequests

`func (o *ApiDetailTestResult) SetRequests(v []ApiRequestDetail)`

SetRequests sets Requests field to given value.

### HasRequests

`func (o *ApiDetailTestResult) HasRequests() bool`

HasRequests returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


