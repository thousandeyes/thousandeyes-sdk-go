# PathVisBaseTestResult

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

## Methods

### NewPathVisBaseTestResult

`func NewPathVisBaseTestResult() *PathVisBaseTestResult`

NewPathVisBaseTestResult instantiates a new PathVisBaseTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisBaseTestResultWithDefaults

`func NewPathVisBaseTestResultWithDefaults() *PathVisBaseTestResult`

NewPathVisBaseTestResultWithDefaults instantiates a new PathVisBaseTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *PathVisBaseTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *PathVisBaseTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *PathVisBaseTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *PathVisBaseTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *PathVisBaseTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *PathVisBaseTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *PathVisBaseTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *PathVisBaseTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *PathVisBaseTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PathVisBaseTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PathVisBaseTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PathVisBaseTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *PathVisBaseTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *PathVisBaseTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *PathVisBaseTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *PathVisBaseTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *PathVisBaseTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *PathVisBaseTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *PathVisBaseTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *PathVisBaseTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *PathVisBaseTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *PathVisBaseTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *PathVisBaseTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *PathVisBaseTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServer

`func (o *PathVisBaseTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *PathVisBaseTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *PathVisBaseTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *PathVisBaseTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetServerIp

`func (o *PathVisBaseTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *PathVisBaseTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *PathVisBaseTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *PathVisBaseTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetSourceIp

`func (o *PathVisBaseTestResult) GetSourceIp() string`

GetSourceIp returns the SourceIp field if non-nil, zero value otherwise.

### GetSourceIpOk

`func (o *PathVisBaseTestResult) GetSourceIpOk() (*string, bool)`

GetSourceIpOk returns a tuple with the SourceIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIp

`func (o *PathVisBaseTestResult) SetSourceIp(v string)`

SetSourceIp sets SourceIp field to given value.

### HasSourceIp

`func (o *PathVisBaseTestResult) HasSourceIp() bool`

HasSourceIp returns a boolean if a field has been set.


### GetSourcePrefix

`func (o *PathVisBaseTestResult) GetSourcePrefix() string`

GetSourcePrefix returns the SourcePrefix field if non-nil, zero value otherwise.

### GetSourcePrefixOk

`func (o *PathVisBaseTestResult) GetSourcePrefixOk() (*string, bool)`

GetSourcePrefixOk returns a tuple with the SourcePrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePrefix

`func (o *PathVisBaseTestResult) SetSourcePrefix(v string)`

SetSourcePrefix sets SourcePrefix field to given value.

### HasSourcePrefix

`func (o *PathVisBaseTestResult) HasSourcePrefix() bool`

HasSourcePrefix returns a boolean if a field has been set.


### GetTargetIsProxy

`func (o *PathVisBaseTestResult) GetTargetIsProxy() bool`

GetTargetIsProxy returns the TargetIsProxy field if non-nil, zero value otherwise.

### GetTargetIsProxyOk

`func (o *PathVisBaseTestResult) GetTargetIsProxyOk() (*bool, bool)`

GetTargetIsProxyOk returns a tuple with the TargetIsProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetIsProxy

`func (o *PathVisBaseTestResult) SetTargetIsProxy(v bool)`

SetTargetIsProxy sets TargetIsProxy field to given value.

### HasTargetIsProxy

`func (o *PathVisBaseTestResult) HasTargetIsProxy() bool`

HasTargetIsProxy returns a boolean if a field has been set.


### GetDirection

`func (o *PathVisBaseTestResult) GetDirection() PathVisDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *PathVisBaseTestResult) GetDirectionOk() (*PathVisDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *PathVisBaseTestResult) SetDirection(v PathVisDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *PathVisBaseTestResult) HasDirection() bool`

HasDirection returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


