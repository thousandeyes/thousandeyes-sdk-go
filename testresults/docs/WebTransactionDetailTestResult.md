# WebTransactionDetailTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ComponentErrors** | Pointer to **int32** | Number of components which did not successfully load | [optional] [readonly] 
**TransactionTime** | Pointer to **int32** | Elapsed execution time of the web transaction script in milliseconds | [optional] [readonly] 
**ErrorType** | Pointer to **string** | Type of error encountered; corresponds to phase of connection | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered | [optional] [readonly] 
**Markers** | Pointer to [**[]Marker**](Marker.md) |  | [optional] 
**Pages** | Pointer to [**[]Page**](Page.md) |  | [optional] 

## Methods

### NewWebTransactionDetailTestResult

`func NewWebTransactionDetailTestResult() *WebTransactionDetailTestResult`

NewWebTransactionDetailTestResult instantiates a new WebTransactionDetailTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebTransactionDetailTestResultWithDefaults

`func NewWebTransactionDetailTestResultWithDefaults() *WebTransactionDetailTestResult`

NewWebTransactionDetailTestResultWithDefaults instantiates a new WebTransactionDetailTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *WebTransactionDetailTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *WebTransactionDetailTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *WebTransactionDetailTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *WebTransactionDetailTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *WebTransactionDetailTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *WebTransactionDetailTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *WebTransactionDetailTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *WebTransactionDetailTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *WebTransactionDetailTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *WebTransactionDetailTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *WebTransactionDetailTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *WebTransactionDetailTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *WebTransactionDetailTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *WebTransactionDetailTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *WebTransactionDetailTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *WebTransactionDetailTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *WebTransactionDetailTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *WebTransactionDetailTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *WebTransactionDetailTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *WebTransactionDetailTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *WebTransactionDetailTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *WebTransactionDetailTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *WebTransactionDetailTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *WebTransactionDetailTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetComponentErrors

`func (o *WebTransactionDetailTestResult) GetComponentErrors() int32`

GetComponentErrors returns the ComponentErrors field if non-nil, zero value otherwise.

### GetComponentErrorsOk

`func (o *WebTransactionDetailTestResult) GetComponentErrorsOk() (*int32, bool)`

GetComponentErrorsOk returns a tuple with the ComponentErrors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponentErrors

`func (o *WebTransactionDetailTestResult) SetComponentErrors(v int32)`

SetComponentErrors sets ComponentErrors field to given value.

### HasComponentErrors

`func (o *WebTransactionDetailTestResult) HasComponentErrors() bool`

HasComponentErrors returns a boolean if a field has been set.


### GetTransactionTime

`func (o *WebTransactionDetailTestResult) GetTransactionTime() int32`

GetTransactionTime returns the TransactionTime field if non-nil, zero value otherwise.

### GetTransactionTimeOk

`func (o *WebTransactionDetailTestResult) GetTransactionTimeOk() (*int32, bool)`

GetTransactionTimeOk returns a tuple with the TransactionTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionTime

`func (o *WebTransactionDetailTestResult) SetTransactionTime(v int32)`

SetTransactionTime sets TransactionTime field to given value.

### HasTransactionTime

`func (o *WebTransactionDetailTestResult) HasTransactionTime() bool`

HasTransactionTime returns a boolean if a field has been set.


### GetErrorType

`func (o *WebTransactionDetailTestResult) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *WebTransactionDetailTestResult) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *WebTransactionDetailTestResult) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *WebTransactionDetailTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetErrorDetails

`func (o *WebTransactionDetailTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *WebTransactionDetailTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *WebTransactionDetailTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *WebTransactionDetailTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetMarkers

`func (o *WebTransactionDetailTestResult) GetMarkers() []Marker`

GetMarkers returns the Markers field if non-nil, zero value otherwise.

### GetMarkersOk

`func (o *WebTransactionDetailTestResult) GetMarkersOk() ([]Marker, bool)`

GetMarkersOk returns a tuple with the Markers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMarkers

`func (o *WebTransactionDetailTestResult) SetMarkers(v []Marker)`

SetMarkers sets Markers field to given value.

### HasMarkers

`func (o *WebTransactionDetailTestResult) HasMarkers() bool`

HasMarkers returns a boolean if a field has been set.


### GetPages

`func (o *WebTransactionDetailTestResult) GetPages() []Page`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *WebTransactionDetailTestResult) GetPagesOk() ([]Page, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *WebTransactionDetailTestResult) SetPages(v []Page)`

SetPages sets Pages field to given value.

### HasPages

`func (o *WebTransactionDetailTestResult) HasPages() bool`

HasPages returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


