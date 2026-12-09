# PathVisDetailTestResult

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
**PathTraces** | Pointer to [**[]PathVisRoute**](PathVisRoute.md) | Shows 3 iterations of path trace, with each iteration specified by a pathId | [optional] 

## Methods

### NewPathVisDetailTestResult

`func NewPathVisDetailTestResult() *PathVisDetailTestResult`

NewPathVisDetailTestResult instantiates a new PathVisDetailTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisDetailTestResultWithDefaults

`func NewPathVisDetailTestResultWithDefaults() *PathVisDetailTestResult`

NewPathVisDetailTestResultWithDefaults instantiates a new PathVisDetailTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *PathVisDetailTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *PathVisDetailTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *PathVisDetailTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *PathVisDetailTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *PathVisDetailTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *PathVisDetailTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *PathVisDetailTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *PathVisDetailTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *PathVisDetailTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PathVisDetailTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PathVisDetailTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PathVisDetailTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *PathVisDetailTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *PathVisDetailTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *PathVisDetailTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *PathVisDetailTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *PathVisDetailTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *PathVisDetailTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *PathVisDetailTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *PathVisDetailTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *PathVisDetailTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *PathVisDetailTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *PathVisDetailTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *PathVisDetailTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServer

`func (o *PathVisDetailTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *PathVisDetailTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *PathVisDetailTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *PathVisDetailTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetServerIp

`func (o *PathVisDetailTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *PathVisDetailTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *PathVisDetailTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *PathVisDetailTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetSourceIp

`func (o *PathVisDetailTestResult) GetSourceIp() string`

GetSourceIp returns the SourceIp field if non-nil, zero value otherwise.

### GetSourceIpOk

`func (o *PathVisDetailTestResult) GetSourceIpOk() (*string, bool)`

GetSourceIpOk returns a tuple with the SourceIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIp

`func (o *PathVisDetailTestResult) SetSourceIp(v string)`

SetSourceIp sets SourceIp field to given value.

### HasSourceIp

`func (o *PathVisDetailTestResult) HasSourceIp() bool`

HasSourceIp returns a boolean if a field has been set.


### GetSourcePrefix

`func (o *PathVisDetailTestResult) GetSourcePrefix() string`

GetSourcePrefix returns the SourcePrefix field if non-nil, zero value otherwise.

### GetSourcePrefixOk

`func (o *PathVisDetailTestResult) GetSourcePrefixOk() (*string, bool)`

GetSourcePrefixOk returns a tuple with the SourcePrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePrefix

`func (o *PathVisDetailTestResult) SetSourcePrefix(v string)`

SetSourcePrefix sets SourcePrefix field to given value.

### HasSourcePrefix

`func (o *PathVisDetailTestResult) HasSourcePrefix() bool`

HasSourcePrefix returns a boolean if a field has been set.


### GetTargetIsProxy

`func (o *PathVisDetailTestResult) GetTargetIsProxy() bool`

GetTargetIsProxy returns the TargetIsProxy field if non-nil, zero value otherwise.

### GetTargetIsProxyOk

`func (o *PathVisDetailTestResult) GetTargetIsProxyOk() (*bool, bool)`

GetTargetIsProxyOk returns a tuple with the TargetIsProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetIsProxy

`func (o *PathVisDetailTestResult) SetTargetIsProxy(v bool)`

SetTargetIsProxy sets TargetIsProxy field to given value.

### HasTargetIsProxy

`func (o *PathVisDetailTestResult) HasTargetIsProxy() bool`

HasTargetIsProxy returns a boolean if a field has been set.


### GetDirection

`func (o *PathVisDetailTestResult) GetDirection() PathVisDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *PathVisDetailTestResult) GetDirectionOk() (*PathVisDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *PathVisDetailTestResult) SetDirection(v PathVisDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *PathVisDetailTestResult) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetPathTraces

`func (o *PathVisDetailTestResult) GetPathTraces() []PathVisRoute`

GetPathTraces returns the PathTraces field if non-nil, zero value otherwise.

### GetPathTracesOk

`func (o *PathVisDetailTestResult) GetPathTracesOk() ([]PathVisRoute, bool)`

GetPathTracesOk returns a tuple with the PathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraces

`func (o *PathVisDetailTestResult) SetPathTraces(v []PathVisRoute)`

SetPathTraces sets PathTraces field to given value.

### HasPathTraces

`func (o *PathVisDetailTestResult) HasPathTraces() bool`

HasPathTraces returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


