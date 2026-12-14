# PageLoadTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ResponseTime** | Pointer to **float64** | Time to first byte in milliseconds | [optional] [readonly] 
**TotalSize** | Pointer to **int32** | Sum of wire size of all objects on page in bytes | [optional] [readonly] 
**NumObjects** | Pointer to **int32** | Number of objects found on the page | [optional] [readonly] 
**NumErrors** | Pointer to **int32** | Number of objects which encountered errors during download | [optional] [readonly] 
**DomLoadTime** | Pointer to **int32** | Time to interaction in milliseconds | [optional] [readonly] 
**PageLoadTime** | Pointer to **int32** | Time to completely load page in milliseconds | [optional] [readonly] 

## Methods

### NewPageLoadTestResult

`func NewPageLoadTestResult() *PageLoadTestResult`

NewPageLoadTestResult instantiates a new PageLoadTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLoadTestResultWithDefaults

`func NewPageLoadTestResultWithDefaults() *PageLoadTestResult`

NewPageLoadTestResultWithDefaults instantiates a new PageLoadTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *PageLoadTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *PageLoadTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *PageLoadTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *PageLoadTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *PageLoadTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *PageLoadTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *PageLoadTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *PageLoadTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *PageLoadTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PageLoadTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PageLoadTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PageLoadTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *PageLoadTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *PageLoadTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *PageLoadTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *PageLoadTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *PageLoadTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *PageLoadTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *PageLoadTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *PageLoadTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *PageLoadTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *PageLoadTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *PageLoadTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *PageLoadTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetResponseTime

`func (o *PageLoadTestResult) GetResponseTime() float64`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *PageLoadTestResult) GetResponseTimeOk() (*float64, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *PageLoadTestResult) SetResponseTime(v float64)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *PageLoadTestResult) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetTotalSize

`func (o *PageLoadTestResult) GetTotalSize() int32`

GetTotalSize returns the TotalSize field if non-nil, zero value otherwise.

### GetTotalSizeOk

`func (o *PageLoadTestResult) GetTotalSizeOk() (*int32, bool)`

GetTotalSizeOk returns a tuple with the TotalSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalSize

`func (o *PageLoadTestResult) SetTotalSize(v int32)`

SetTotalSize sets TotalSize field to given value.

### HasTotalSize

`func (o *PageLoadTestResult) HasTotalSize() bool`

HasTotalSize returns a boolean if a field has been set.


### GetNumObjects

`func (o *PageLoadTestResult) GetNumObjects() int32`

GetNumObjects returns the NumObjects field if non-nil, zero value otherwise.

### GetNumObjectsOk

`func (o *PageLoadTestResult) GetNumObjectsOk() (*int32, bool)`

GetNumObjectsOk returns a tuple with the NumObjects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumObjects

`func (o *PageLoadTestResult) SetNumObjects(v int32)`

SetNumObjects sets NumObjects field to given value.

### HasNumObjects

`func (o *PageLoadTestResult) HasNumObjects() bool`

HasNumObjects returns a boolean if a field has been set.


### GetNumErrors

`func (o *PageLoadTestResult) GetNumErrors() int32`

GetNumErrors returns the NumErrors field if non-nil, zero value otherwise.

### GetNumErrorsOk

`func (o *PageLoadTestResult) GetNumErrorsOk() (*int32, bool)`

GetNumErrorsOk returns a tuple with the NumErrors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumErrors

`func (o *PageLoadTestResult) SetNumErrors(v int32)`

SetNumErrors sets NumErrors field to given value.

### HasNumErrors

`func (o *PageLoadTestResult) HasNumErrors() bool`

HasNumErrors returns a boolean if a field has been set.


### GetDomLoadTime

`func (o *PageLoadTestResult) GetDomLoadTime() int32`

GetDomLoadTime returns the DomLoadTime field if non-nil, zero value otherwise.

### GetDomLoadTimeOk

`func (o *PageLoadTestResult) GetDomLoadTimeOk() (*int32, bool)`

GetDomLoadTimeOk returns a tuple with the DomLoadTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomLoadTime

`func (o *PageLoadTestResult) SetDomLoadTime(v int32)`

SetDomLoadTime sets DomLoadTime field to given value.

### HasDomLoadTime

`func (o *PageLoadTestResult) HasDomLoadTime() bool`

HasDomLoadTime returns a boolean if a field has been set.


### GetPageLoadTime

`func (o *PageLoadTestResult) GetPageLoadTime() int32`

GetPageLoadTime returns the PageLoadTime field if non-nil, zero value otherwise.

### GetPageLoadTimeOk

`func (o *PageLoadTestResult) GetPageLoadTimeOk() (*int32, bool)`

GetPageLoadTimeOk returns a tuple with the PageLoadTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageLoadTime

`func (o *PageLoadTestResult) SetPageLoadTime(v int32)`

SetPageLoadTime sets PageLoadTime field to given value.

### HasPageLoadTime

`func (o *PageLoadTestResult) HasPageLoadTime() bool`

HasPageLoadTime returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


