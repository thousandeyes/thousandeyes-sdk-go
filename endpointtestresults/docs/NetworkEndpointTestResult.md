# NetworkEndpointTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**TestId** | Pointer to **string** | Unique ID of endpoint test. | [optional] [readonly] 
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**ServerIp** | Pointer to **string** | IP address of target server. | [optional] [readonly] 
**NetworkProfile** | Pointer to [**NetworkProfile**](NetworkProfile.md) |  | [optional] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 
**OriginalTargetProfile** | Pointer to [**TargetProfile**](TargetProfile.md) |  | [optional] 
**UserProfile** | Pointer to [**UserProfile**](UserProfile.md) |  | [optional] 
**VpnProfile** | Pointer to [**VpnProfile**](VpnProfile.md) |  | [optional] 
**BatteryMetrics** | Pointer to [**BatteryMetrics**](BatteryMetrics.md) |  | [optional] 
**CellularProfile** | Pointer to [**CellularProfile**](CellularProfile.md) |  | [optional] 
**Platform** | Pointer to [**Platform**](Platform.md) |  | [optional] 
**AvgLatency** | Pointer to **float64** | Average RTT for packets sent to destination. | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error was encountered. | [optional] [readonly] 
**Jitter** | Pointer to **float64** | Standard deviation of latency. | [optional] [readonly] 
**Score** | Pointer to [**EndpointPingDataPointScore**](EndpointPingDataPointScore.md) |  | [optional] 
**ZtaMetrics** | Pointer to [**[]EndpointZtaMetrics**](EndpointZtaMetrics.md) |  | [optional] 
**IsIcmpBlocked** | Pointer to **bool** | Set to &#x60;true&#x60; if network target is blocking ICMP echo (ping) queries. | [optional] [readonly] 
**Loss** | Pointer to **float64** | Percentage of packets not reaching destination. | [optional] [readonly] 
**MaxLatency** | Pointer to **float64** | Maximum RTT for packets sent to destination. | [optional] [readonly] 
**MinLatency** | Pointer to **float64** | Minimum RTT for packets sent to destination. | [optional] [readonly] 

## Methods

### NewNetworkEndpointTestResult

`func NewNetworkEndpointTestResult() *NetworkEndpointTestResult`

NewNetworkEndpointTestResult instantiates a new NetworkEndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkEndpointTestResultWithDefaults

`func NewNetworkEndpointTestResultWithDefaults() *NetworkEndpointTestResult`

NewNetworkEndpointTestResultWithDefaults instantiates a new NetworkEndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *NetworkEndpointTestResult) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *NetworkEndpointTestResult) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *NetworkEndpointTestResult) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *NetworkEndpointTestResult) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetTestId

`func (o *NetworkEndpointTestResult) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *NetworkEndpointTestResult) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *NetworkEndpointTestResult) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *NetworkEndpointTestResult) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *NetworkEndpointTestResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *NetworkEndpointTestResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *NetworkEndpointTestResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *NetworkEndpointTestResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetRoundId

`func (o *NetworkEndpointTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *NetworkEndpointTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *NetworkEndpointTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *NetworkEndpointTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetServerIp

`func (o *NetworkEndpointTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *NetworkEndpointTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *NetworkEndpointTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *NetworkEndpointTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *NetworkEndpointTestResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *NetworkEndpointTestResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *NetworkEndpointTestResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *NetworkEndpointTestResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *NetworkEndpointTestResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *NetworkEndpointTestResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *NetworkEndpointTestResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *NetworkEndpointTestResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetOriginalTargetProfile

`func (o *NetworkEndpointTestResult) GetOriginalTargetProfile() TargetProfile`

GetOriginalTargetProfile returns the OriginalTargetProfile field if non-nil, zero value otherwise.

### GetOriginalTargetProfileOk

`func (o *NetworkEndpointTestResult) GetOriginalTargetProfileOk() (*TargetProfile, bool)`

GetOriginalTargetProfileOk returns a tuple with the OriginalTargetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTargetProfile

`func (o *NetworkEndpointTestResult) SetOriginalTargetProfile(v TargetProfile)`

SetOriginalTargetProfile sets OriginalTargetProfile field to given value.

### HasOriginalTargetProfile

`func (o *NetworkEndpointTestResult) HasOriginalTargetProfile() bool`

HasOriginalTargetProfile returns a boolean if a field has been set.


### GetUserProfile

`func (o *NetworkEndpointTestResult) GetUserProfile() UserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *NetworkEndpointTestResult) GetUserProfileOk() (*UserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *NetworkEndpointTestResult) SetUserProfile(v UserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *NetworkEndpointTestResult) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetVpnProfile

`func (o *NetworkEndpointTestResult) GetVpnProfile() VpnProfile`

GetVpnProfile returns the VpnProfile field if non-nil, zero value otherwise.

### GetVpnProfileOk

`func (o *NetworkEndpointTestResult) GetVpnProfileOk() (*VpnProfile, bool)`

GetVpnProfileOk returns a tuple with the VpnProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfile

`func (o *NetworkEndpointTestResult) SetVpnProfile(v VpnProfile)`

SetVpnProfile sets VpnProfile field to given value.

### HasVpnProfile

`func (o *NetworkEndpointTestResult) HasVpnProfile() bool`

HasVpnProfile returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *NetworkEndpointTestResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *NetworkEndpointTestResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *NetworkEndpointTestResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *NetworkEndpointTestResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *NetworkEndpointTestResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *NetworkEndpointTestResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *NetworkEndpointTestResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *NetworkEndpointTestResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *NetworkEndpointTestResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *NetworkEndpointTestResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *NetworkEndpointTestResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *NetworkEndpointTestResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetAvgLatency

`func (o *NetworkEndpointTestResult) GetAvgLatency() float64`

GetAvgLatency returns the AvgLatency field if non-nil, zero value otherwise.

### GetAvgLatencyOk

`func (o *NetworkEndpointTestResult) GetAvgLatencyOk() (*float64, bool)`

GetAvgLatencyOk returns a tuple with the AvgLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgLatency

`func (o *NetworkEndpointTestResult) SetAvgLatency(v float64)`

SetAvgLatency sets AvgLatency field to given value.

### HasAvgLatency

`func (o *NetworkEndpointTestResult) HasAvgLatency() bool`

HasAvgLatency returns a boolean if a field has been set.


### GetErrorDetails

`func (o *NetworkEndpointTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *NetworkEndpointTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *NetworkEndpointTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *NetworkEndpointTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetJitter

`func (o *NetworkEndpointTestResult) GetJitter() float64`

GetJitter returns the Jitter field if non-nil, zero value otherwise.

### GetJitterOk

`func (o *NetworkEndpointTestResult) GetJitterOk() (*float64, bool)`

GetJitterOk returns a tuple with the Jitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitter

`func (o *NetworkEndpointTestResult) SetJitter(v float64)`

SetJitter sets Jitter field to given value.

### HasJitter

`func (o *NetworkEndpointTestResult) HasJitter() bool`

HasJitter returns a boolean if a field has been set.


### GetScore

`func (o *NetworkEndpointTestResult) GetScore() EndpointPingDataPointScore`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *NetworkEndpointTestResult) GetScoreOk() (*EndpointPingDataPointScore, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *NetworkEndpointTestResult) SetScore(v EndpointPingDataPointScore)`

SetScore sets Score field to given value.

### HasScore

`func (o *NetworkEndpointTestResult) HasScore() bool`

HasScore returns a boolean if a field has been set.


### GetZtaMetrics

`func (o *NetworkEndpointTestResult) GetZtaMetrics() []EndpointZtaMetrics`

GetZtaMetrics returns the ZtaMetrics field if non-nil, zero value otherwise.

### GetZtaMetricsOk

`func (o *NetworkEndpointTestResult) GetZtaMetricsOk() ([]EndpointZtaMetrics, bool)`

GetZtaMetricsOk returns a tuple with the ZtaMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZtaMetrics

`func (o *NetworkEndpointTestResult) SetZtaMetrics(v []EndpointZtaMetrics)`

SetZtaMetrics sets ZtaMetrics field to given value.

### HasZtaMetrics

`func (o *NetworkEndpointTestResult) HasZtaMetrics() bool`

HasZtaMetrics returns a boolean if a field has been set.


### GetIsIcmpBlocked

`func (o *NetworkEndpointTestResult) GetIsIcmpBlocked() bool`

GetIsIcmpBlocked returns the IsIcmpBlocked field if non-nil, zero value otherwise.

### GetIsIcmpBlockedOk

`func (o *NetworkEndpointTestResult) GetIsIcmpBlockedOk() (*bool, bool)`

GetIsIcmpBlockedOk returns a tuple with the IsIcmpBlocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIcmpBlocked

`func (o *NetworkEndpointTestResult) SetIsIcmpBlocked(v bool)`

SetIsIcmpBlocked sets IsIcmpBlocked field to given value.

### HasIsIcmpBlocked

`func (o *NetworkEndpointTestResult) HasIsIcmpBlocked() bool`

HasIsIcmpBlocked returns a boolean if a field has been set.


### GetLoss

`func (o *NetworkEndpointTestResult) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *NetworkEndpointTestResult) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *NetworkEndpointTestResult) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *NetworkEndpointTestResult) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetMaxLatency

`func (o *NetworkEndpointTestResult) GetMaxLatency() float64`

GetMaxLatency returns the MaxLatency field if non-nil, zero value otherwise.

### GetMaxLatencyOk

`func (o *NetworkEndpointTestResult) GetMaxLatencyOk() (*float64, bool)`

GetMaxLatencyOk returns a tuple with the MaxLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxLatency

`func (o *NetworkEndpointTestResult) SetMaxLatency(v float64)`

SetMaxLatency sets MaxLatency field to given value.

### HasMaxLatency

`func (o *NetworkEndpointTestResult) HasMaxLatency() bool`

HasMaxLatency returns a boolean if a field has been set.


### GetMinLatency

`func (o *NetworkEndpointTestResult) GetMinLatency() float64`

GetMinLatency returns the MinLatency field if non-nil, zero value otherwise.

### GetMinLatencyOk

`func (o *NetworkEndpointTestResult) GetMinLatencyOk() (*float64, bool)`

GetMinLatencyOk returns a tuple with the MinLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLatency

`func (o *NetworkEndpointTestResult) SetMinLatency(v float64)`

SetMinLatency sets MinLatency field to given value.

### HasMinLatency

`func (o *NetworkEndpointTestResult) HasMinLatency() bool`

HasMinLatency returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


