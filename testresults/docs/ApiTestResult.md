# ApiTestResult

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

## Methods

### NewApiTestResult

`func NewApiTestResult() *ApiTestResult`

NewApiTestResult instantiates a new ApiTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiTestResultWithDefaults

`func NewApiTestResultWithDefaults() *ApiTestResult`

NewApiTestResultWithDefaults instantiates a new ApiTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *ApiTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ApiTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ApiTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *ApiTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *ApiTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *ApiTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *ApiTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *ApiTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *ApiTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *ApiTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *ApiTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *ApiTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *ApiTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *ApiTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *ApiTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *ApiTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *ApiTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *ApiTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *ApiTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *ApiTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *ApiTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetApiTransactionTime

`func (o *ApiTestResult) GetApiTransactionTime() float32`

GetApiTransactionTime returns the ApiTransactionTime field if non-nil, zero value otherwise.

### GetApiTransactionTimeOk

`func (o *ApiTestResult) GetApiTransactionTimeOk() (*float32, bool)`

GetApiTransactionTimeOk returns a tuple with the ApiTransactionTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiTransactionTime

`func (o *ApiTestResult) SetApiTransactionTime(v float32)`

SetApiTransactionTime sets ApiTransactionTime field to given value.

### HasApiTransactionTime

`func (o *ApiTestResult) HasApiTransactionTime() bool`

HasApiTransactionTime returns a boolean if a field has been set.


### GetCompletion

`func (o *ApiTestResult) GetCompletion() float32`

GetCompletion returns the Completion field if non-nil, zero value otherwise.

### GetCompletionOk

`func (o *ApiTestResult) GetCompletionOk() (*float32, bool)`

GetCompletionOk returns a tuple with the Completion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletion

`func (o *ApiTestResult) SetCompletion(v float32)`

SetCompletion sets Completion field to given value.

### HasCompletion

`func (o *ApiTestResult) HasCompletion() bool`

HasCompletion returns a boolean if a field has been set.


### GetErrorType

`func (o *ApiTestResult) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *ApiTestResult) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *ApiTestResult) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *ApiTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetErrorDetails

`func (o *ApiTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *ApiTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *ApiTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *ApiTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


