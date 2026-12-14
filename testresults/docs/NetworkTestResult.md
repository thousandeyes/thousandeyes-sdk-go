# NetworkTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date in UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**AvailableBandwidth** | Pointer to **float64** | The bandwidth from the client to the server measured in Mbps. This value is not available if bandwidth testing is disabled, if no value could be calculated, or if the target is a proxy. | [optional] [readonly] 
**AvgLatency** | Pointer to **float64** | Average RTT for packets sent to destination | [optional] [readonly] 
**Bandwidth** | Pointer to **float64** |  | [optional] [readonly] 
**Capacity** | Pointer to **float64** | The capacity from the client to the server measured in Mbps. This value is not available if bandwidth testing is disabled, if no value could be calculated, or if the target is a proxy. | [optional] [readonly] 
**Jitter** | Pointer to **float64** | Standard deviation of latency | [optional] [readonly] 
**Loss** | Pointer to **float64** | Percentage of packets not reaching the destination. This field is omitted when no loss measurement is available. | [optional] [readonly] 
**MaxLatency** | Pointer to **float64** | Maximum RTT for packets sent to destination | [optional] [readonly] 
**MinLatency** | Pointer to **float64** | Minimum RTT for packets sent to destination | [optional] [readonly] 
**ProxyLoss** | Pointer to **float32** | Percentage of packets not reaching proxy. | [optional] [readonly] 
**ProxyAverageLatency** | Pointer to **float32** | Average RTT for packets sent to proxy, in milliseconds. | [optional] [readonly] 
**ProxyMinLatency** | Pointer to **float32** | Minimum RTT for packets sent to proxy, in milliseconds. | [optional] [readonly] 
**ProxyMaxLatency** | Pointer to **float32** | Maximum RTT for packets sent to proxy, in milliseconds. | [optional] [readonly] 
**ProxyJitter** | Pointer to **float32** | Standard deviation of proxy latency, in milliseconds. | [optional] [readonly] 
**PacketsBySecond** | Pointer to **[][]int32** | Number of packets sent and received in a second. | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ServerIp** | Pointer to **string** | IP of target server | [optional] [readonly] 
**Server** | Pointer to **string** | Target server, including port (if method used is TCP) | [optional] [readonly] 
**HealthScore** | Pointer to **float32** | A normalized value (0.0-1.0) representing the network connection health of the test target. Returns negative values as error codes. -1.0 indicates there was insufficient data to calculate the health score. | [optional] 
**Direction** | Pointer to [**TestDirection**](TestDirection.md) |  | [optional] [default to "to-target"]
**ErrorDetails** | Pointer to **string** | Error details. This field is omitted when no error occurs. | [optional] [readonly] 

## Methods

### NewNetworkTestResult

`func NewNetworkTestResult() *NetworkTestResult`

NewNetworkTestResult instantiates a new NetworkTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkTestResultWithDefaults

`func NewNetworkTestResultWithDefaults() *NetworkTestResult`

NewNetworkTestResultWithDefaults instantiates a new NetworkTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *NetworkTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *NetworkTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *NetworkTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *NetworkTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *NetworkTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *NetworkTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *NetworkTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *NetworkTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *NetworkTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *NetworkTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *NetworkTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *NetworkTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *NetworkTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *NetworkTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *NetworkTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *NetworkTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *NetworkTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *NetworkTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *NetworkTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *NetworkTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAvailableBandwidth

`func (o *NetworkTestResult) GetAvailableBandwidth() float64`

GetAvailableBandwidth returns the AvailableBandwidth field if non-nil, zero value otherwise.

### GetAvailableBandwidthOk

`func (o *NetworkTestResult) GetAvailableBandwidthOk() (*float64, bool)`

GetAvailableBandwidthOk returns a tuple with the AvailableBandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableBandwidth

`func (o *NetworkTestResult) SetAvailableBandwidth(v float64)`

SetAvailableBandwidth sets AvailableBandwidth field to given value.

### HasAvailableBandwidth

`func (o *NetworkTestResult) HasAvailableBandwidth() bool`

HasAvailableBandwidth returns a boolean if a field has been set.


### GetAvgLatency

`func (o *NetworkTestResult) GetAvgLatency() float64`

GetAvgLatency returns the AvgLatency field if non-nil, zero value otherwise.

### GetAvgLatencyOk

`func (o *NetworkTestResult) GetAvgLatencyOk() (*float64, bool)`

GetAvgLatencyOk returns a tuple with the AvgLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgLatency

`func (o *NetworkTestResult) SetAvgLatency(v float64)`

SetAvgLatency sets AvgLatency field to given value.

### HasAvgLatency

`func (o *NetworkTestResult) HasAvgLatency() bool`

HasAvgLatency returns a boolean if a field has been set.


### GetBandwidth

`func (o *NetworkTestResult) GetBandwidth() float64`

GetBandwidth returns the Bandwidth field if non-nil, zero value otherwise.

### GetBandwidthOk

`func (o *NetworkTestResult) GetBandwidthOk() (*float64, bool)`

GetBandwidthOk returns a tuple with the Bandwidth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidth

`func (o *NetworkTestResult) SetBandwidth(v float64)`

SetBandwidth sets Bandwidth field to given value.

### HasBandwidth

`func (o *NetworkTestResult) HasBandwidth() bool`

HasBandwidth returns a boolean if a field has been set.


### GetCapacity

`func (o *NetworkTestResult) GetCapacity() float64`

GetCapacity returns the Capacity field if non-nil, zero value otherwise.

### GetCapacityOk

`func (o *NetworkTestResult) GetCapacityOk() (*float64, bool)`

GetCapacityOk returns a tuple with the Capacity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapacity

`func (o *NetworkTestResult) SetCapacity(v float64)`

SetCapacity sets Capacity field to given value.

### HasCapacity

`func (o *NetworkTestResult) HasCapacity() bool`

HasCapacity returns a boolean if a field has been set.


### GetJitter

`func (o *NetworkTestResult) GetJitter() float64`

GetJitter returns the Jitter field if non-nil, zero value otherwise.

### GetJitterOk

`func (o *NetworkTestResult) GetJitterOk() (*float64, bool)`

GetJitterOk returns a tuple with the Jitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitter

`func (o *NetworkTestResult) SetJitter(v float64)`

SetJitter sets Jitter field to given value.

### HasJitter

`func (o *NetworkTestResult) HasJitter() bool`

HasJitter returns a boolean if a field has been set.


### GetLoss

`func (o *NetworkTestResult) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *NetworkTestResult) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *NetworkTestResult) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *NetworkTestResult) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetMaxLatency

`func (o *NetworkTestResult) GetMaxLatency() float64`

GetMaxLatency returns the MaxLatency field if non-nil, zero value otherwise.

### GetMaxLatencyOk

`func (o *NetworkTestResult) GetMaxLatencyOk() (*float64, bool)`

GetMaxLatencyOk returns a tuple with the MaxLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxLatency

`func (o *NetworkTestResult) SetMaxLatency(v float64)`

SetMaxLatency sets MaxLatency field to given value.

### HasMaxLatency

`func (o *NetworkTestResult) HasMaxLatency() bool`

HasMaxLatency returns a boolean if a field has been set.


### GetMinLatency

`func (o *NetworkTestResult) GetMinLatency() float64`

GetMinLatency returns the MinLatency field if non-nil, zero value otherwise.

### GetMinLatencyOk

`func (o *NetworkTestResult) GetMinLatencyOk() (*float64, bool)`

GetMinLatencyOk returns a tuple with the MinLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLatency

`func (o *NetworkTestResult) SetMinLatency(v float64)`

SetMinLatency sets MinLatency field to given value.

### HasMinLatency

`func (o *NetworkTestResult) HasMinLatency() bool`

HasMinLatency returns a boolean if a field has been set.


### GetProxyLoss

`func (o *NetworkTestResult) GetProxyLoss() float32`

GetProxyLoss returns the ProxyLoss field if non-nil, zero value otherwise.

### GetProxyLossOk

`func (o *NetworkTestResult) GetProxyLossOk() (*float32, bool)`

GetProxyLossOk returns a tuple with the ProxyLoss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyLoss

`func (o *NetworkTestResult) SetProxyLoss(v float32)`

SetProxyLoss sets ProxyLoss field to given value.

### HasProxyLoss

`func (o *NetworkTestResult) HasProxyLoss() bool`

HasProxyLoss returns a boolean if a field has been set.


### GetProxyAverageLatency

`func (o *NetworkTestResult) GetProxyAverageLatency() float32`

GetProxyAverageLatency returns the ProxyAverageLatency field if non-nil, zero value otherwise.

### GetProxyAverageLatencyOk

`func (o *NetworkTestResult) GetProxyAverageLatencyOk() (*float32, bool)`

GetProxyAverageLatencyOk returns a tuple with the ProxyAverageLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyAverageLatency

`func (o *NetworkTestResult) SetProxyAverageLatency(v float32)`

SetProxyAverageLatency sets ProxyAverageLatency field to given value.

### HasProxyAverageLatency

`func (o *NetworkTestResult) HasProxyAverageLatency() bool`

HasProxyAverageLatency returns a boolean if a field has been set.


### GetProxyMinLatency

`func (o *NetworkTestResult) GetProxyMinLatency() float32`

GetProxyMinLatency returns the ProxyMinLatency field if non-nil, zero value otherwise.

### GetProxyMinLatencyOk

`func (o *NetworkTestResult) GetProxyMinLatencyOk() (*float32, bool)`

GetProxyMinLatencyOk returns a tuple with the ProxyMinLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyMinLatency

`func (o *NetworkTestResult) SetProxyMinLatency(v float32)`

SetProxyMinLatency sets ProxyMinLatency field to given value.

### HasProxyMinLatency

`func (o *NetworkTestResult) HasProxyMinLatency() bool`

HasProxyMinLatency returns a boolean if a field has been set.


### GetProxyMaxLatency

`func (o *NetworkTestResult) GetProxyMaxLatency() float32`

GetProxyMaxLatency returns the ProxyMaxLatency field if non-nil, zero value otherwise.

### GetProxyMaxLatencyOk

`func (o *NetworkTestResult) GetProxyMaxLatencyOk() (*float32, bool)`

GetProxyMaxLatencyOk returns a tuple with the ProxyMaxLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyMaxLatency

`func (o *NetworkTestResult) SetProxyMaxLatency(v float32)`

SetProxyMaxLatency sets ProxyMaxLatency field to given value.

### HasProxyMaxLatency

`func (o *NetworkTestResult) HasProxyMaxLatency() bool`

HasProxyMaxLatency returns a boolean if a field has been set.


### GetProxyJitter

`func (o *NetworkTestResult) GetProxyJitter() float32`

GetProxyJitter returns the ProxyJitter field if non-nil, zero value otherwise.

### GetProxyJitterOk

`func (o *NetworkTestResult) GetProxyJitterOk() (*float32, bool)`

GetProxyJitterOk returns a tuple with the ProxyJitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyJitter

`func (o *NetworkTestResult) SetProxyJitter(v float32)`

SetProxyJitter sets ProxyJitter field to given value.

### HasProxyJitter

`func (o *NetworkTestResult) HasProxyJitter() bool`

HasProxyJitter returns a boolean if a field has been set.


### GetPacketsBySecond

`func (o *NetworkTestResult) GetPacketsBySecond() [][]int32`

GetPacketsBySecond returns the PacketsBySecond field if non-nil, zero value otherwise.

### GetPacketsBySecondOk

`func (o *NetworkTestResult) GetPacketsBySecondOk() ([][]int32, bool)`

GetPacketsBySecondOk returns a tuple with the PacketsBySecond field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPacketsBySecond

`func (o *NetworkTestResult) SetPacketsBySecond(v [][]int32)`

SetPacketsBySecond sets PacketsBySecond field to given value.

### HasPacketsBySecond

`func (o *NetworkTestResult) HasPacketsBySecond() bool`

HasPacketsBySecond returns a boolean if a field has been set.


### GetAgent

`func (o *NetworkTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *NetworkTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *NetworkTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *NetworkTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServerIp

`func (o *NetworkTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *NetworkTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *NetworkTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *NetworkTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetServer

`func (o *NetworkTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *NetworkTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *NetworkTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *NetworkTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetHealthScore

`func (o *NetworkTestResult) GetHealthScore() float32`

GetHealthScore returns the HealthScore field if non-nil, zero value otherwise.

### GetHealthScoreOk

`func (o *NetworkTestResult) GetHealthScoreOk() (*float32, bool)`

GetHealthScoreOk returns a tuple with the HealthScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHealthScore

`func (o *NetworkTestResult) SetHealthScore(v float32)`

SetHealthScore sets HealthScore field to given value.

### HasHealthScore

`func (o *NetworkTestResult) HasHealthScore() bool`

HasHealthScore returns a boolean if a field has been set.


### GetDirection

`func (o *NetworkTestResult) GetDirection() TestDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *NetworkTestResult) GetDirectionOk() (*TestDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *NetworkTestResult) SetDirection(v TestDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *NetworkTestResult) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetErrorDetails

`func (o *NetworkTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *NetworkTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *NetworkTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *NetworkTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


