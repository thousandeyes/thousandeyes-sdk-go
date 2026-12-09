# PathVisTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**Server** | Pointer to **string** | Target server, including port (if method used is TCP) | [optional] [readonly] 
**ServerIp** | Pointer to **string** | IP of target server | [optional] [readonly] 
**SourceIp** | Pointer to **string** | IP address of source agent | [optional] [readonly] 
**SourcePrefix** | Pointer to **string** | IP prefix of source agent | [optional] [readonly] 
**TargetIsProxy** | Pointer to **bool** | Specifies whether the traces are targeting a proxy. If not set, it is considered as false. | [optional] [readonly] 
**Direction** | Pointer to [**PathVisDirection**](PathVisDirection.md) |  | [optional] 
**PathTraces** | Pointer to [**[]PathTrace**](PathTrace.md) | Shows all iterations of path trace, with each iteration specified by a pathId | [optional] 

## Methods

### NewPathVisTestResult

`func NewPathVisTestResult() *PathVisTestResult`

NewPathVisTestResult instantiates a new PathVisTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisTestResultWithDefaults

`func NewPathVisTestResultWithDefaults() *PathVisTestResult`

NewPathVisTestResultWithDefaults instantiates a new PathVisTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *PathVisTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *PathVisTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *PathVisTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *PathVisTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *PathVisTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *PathVisTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *PathVisTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *PathVisTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *PathVisTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PathVisTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PathVisTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PathVisTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *PathVisTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *PathVisTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *PathVisTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *PathVisTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *PathVisTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *PathVisTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *PathVisTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *PathVisTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *PathVisTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *PathVisTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *PathVisTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *PathVisTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServer

`func (o *PathVisTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *PathVisTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *PathVisTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *PathVisTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetServerIp

`func (o *PathVisTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *PathVisTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *PathVisTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *PathVisTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetSourceIp

`func (o *PathVisTestResult) GetSourceIp() string`

GetSourceIp returns the SourceIp field if non-nil, zero value otherwise.

### GetSourceIpOk

`func (o *PathVisTestResult) GetSourceIpOk() (*string, bool)`

GetSourceIpOk returns a tuple with the SourceIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIp

`func (o *PathVisTestResult) SetSourceIp(v string)`

SetSourceIp sets SourceIp field to given value.

### HasSourceIp

`func (o *PathVisTestResult) HasSourceIp() bool`

HasSourceIp returns a boolean if a field has been set.


### GetSourcePrefix

`func (o *PathVisTestResult) GetSourcePrefix() string`

GetSourcePrefix returns the SourcePrefix field if non-nil, zero value otherwise.

### GetSourcePrefixOk

`func (o *PathVisTestResult) GetSourcePrefixOk() (*string, bool)`

GetSourcePrefixOk returns a tuple with the SourcePrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePrefix

`func (o *PathVisTestResult) SetSourcePrefix(v string)`

SetSourcePrefix sets SourcePrefix field to given value.

### HasSourcePrefix

`func (o *PathVisTestResult) HasSourcePrefix() bool`

HasSourcePrefix returns a boolean if a field has been set.


### GetTargetIsProxy

`func (o *PathVisTestResult) GetTargetIsProxy() bool`

GetTargetIsProxy returns the TargetIsProxy field if non-nil, zero value otherwise.

### GetTargetIsProxyOk

`func (o *PathVisTestResult) GetTargetIsProxyOk() (*bool, bool)`

GetTargetIsProxyOk returns a tuple with the TargetIsProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetIsProxy

`func (o *PathVisTestResult) SetTargetIsProxy(v bool)`

SetTargetIsProxy sets TargetIsProxy field to given value.

### HasTargetIsProxy

`func (o *PathVisTestResult) HasTargetIsProxy() bool`

HasTargetIsProxy returns a boolean if a field has been set.


### GetDirection

`func (o *PathVisTestResult) GetDirection() PathVisDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *PathVisTestResult) GetDirectionOk() (*PathVisDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *PathVisTestResult) SetDirection(v PathVisDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *PathVisTestResult) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetPathTraces

`func (o *PathVisTestResult) GetPathTraces() []PathTrace`

GetPathTraces returns the PathTraces field if non-nil, zero value otherwise.

### GetPathTracesOk

`func (o *PathVisTestResult) GetPathTracesOk() ([]PathTrace, bool)`

GetPathTracesOk returns a tuple with the PathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraces

`func (o *PathVisTestResult) SetPathTraces(v []PathTrace)`

SetPathTraces sets PathTraces field to given value.

### HasPathTraces

`func (o *PathVisTestResult) HasPathTraces() bool`

HasPathTraces returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


