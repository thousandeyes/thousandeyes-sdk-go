# NetworkDynamicEndpointTestResult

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
**Application** | Pointer to **string** | Which supported application to monitor, can be one of &#x60;webex&#x60;, &#x60;zoom&#x60;, &#x60;microsoft-teams&#x60;. | [optional] 
**Protocol** | Pointer to [**EndpointTestResultProtocol**](EndpointTestResultProtocol.md) |  | [optional] [default to "unknown"]
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**UdpProbeMode** | Pointer to [**UdpProbeModeResponse**](UdpProbeModeResponse.md) |  | [optional] [default to "unknown"]
**Webex** | Pointer to [**DynamicEndpointTestWebex**](DynamicEndpointTestWebex.md) |  | [optional] 

## Methods

### NewNetworkDynamicEndpointTestResult

`func NewNetworkDynamicEndpointTestResult() *NetworkDynamicEndpointTestResult`

NewNetworkDynamicEndpointTestResult instantiates a new NetworkDynamicEndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkDynamicEndpointTestResultWithDefaults

`func NewNetworkDynamicEndpointTestResultWithDefaults() *NetworkDynamicEndpointTestResult`

NewNetworkDynamicEndpointTestResultWithDefaults instantiates a new NetworkDynamicEndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *NetworkDynamicEndpointTestResult) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *NetworkDynamicEndpointTestResult) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *NetworkDynamicEndpointTestResult) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *NetworkDynamicEndpointTestResult) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetTestId

`func (o *NetworkDynamicEndpointTestResult) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *NetworkDynamicEndpointTestResult) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *NetworkDynamicEndpointTestResult) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *NetworkDynamicEndpointTestResult) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *NetworkDynamicEndpointTestResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *NetworkDynamicEndpointTestResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *NetworkDynamicEndpointTestResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *NetworkDynamicEndpointTestResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetRoundId

`func (o *NetworkDynamicEndpointTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *NetworkDynamicEndpointTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *NetworkDynamicEndpointTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *NetworkDynamicEndpointTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetServerIp

`func (o *NetworkDynamicEndpointTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *NetworkDynamicEndpointTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *NetworkDynamicEndpointTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *NetworkDynamicEndpointTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *NetworkDynamicEndpointTestResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *NetworkDynamicEndpointTestResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *NetworkDynamicEndpointTestResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *NetworkDynamicEndpointTestResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *NetworkDynamicEndpointTestResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *NetworkDynamicEndpointTestResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *NetworkDynamicEndpointTestResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *NetworkDynamicEndpointTestResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetOriginalTargetProfile

`func (o *NetworkDynamicEndpointTestResult) GetOriginalTargetProfile() TargetProfile`

GetOriginalTargetProfile returns the OriginalTargetProfile field if non-nil, zero value otherwise.

### GetOriginalTargetProfileOk

`func (o *NetworkDynamicEndpointTestResult) GetOriginalTargetProfileOk() (*TargetProfile, bool)`

GetOriginalTargetProfileOk returns a tuple with the OriginalTargetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTargetProfile

`func (o *NetworkDynamicEndpointTestResult) SetOriginalTargetProfile(v TargetProfile)`

SetOriginalTargetProfile sets OriginalTargetProfile field to given value.

### HasOriginalTargetProfile

`func (o *NetworkDynamicEndpointTestResult) HasOriginalTargetProfile() bool`

HasOriginalTargetProfile returns a boolean if a field has been set.


### GetUserProfile

`func (o *NetworkDynamicEndpointTestResult) GetUserProfile() UserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *NetworkDynamicEndpointTestResult) GetUserProfileOk() (*UserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *NetworkDynamicEndpointTestResult) SetUserProfile(v UserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *NetworkDynamicEndpointTestResult) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetVpnProfile

`func (o *NetworkDynamicEndpointTestResult) GetVpnProfile() VpnProfile`

GetVpnProfile returns the VpnProfile field if non-nil, zero value otherwise.

### GetVpnProfileOk

`func (o *NetworkDynamicEndpointTestResult) GetVpnProfileOk() (*VpnProfile, bool)`

GetVpnProfileOk returns a tuple with the VpnProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfile

`func (o *NetworkDynamicEndpointTestResult) SetVpnProfile(v VpnProfile)`

SetVpnProfile sets VpnProfile field to given value.

### HasVpnProfile

`func (o *NetworkDynamicEndpointTestResult) HasVpnProfile() bool`

HasVpnProfile returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *NetworkDynamicEndpointTestResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *NetworkDynamicEndpointTestResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *NetworkDynamicEndpointTestResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *NetworkDynamicEndpointTestResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *NetworkDynamicEndpointTestResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *NetworkDynamicEndpointTestResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *NetworkDynamicEndpointTestResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *NetworkDynamicEndpointTestResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *NetworkDynamicEndpointTestResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *NetworkDynamicEndpointTestResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *NetworkDynamicEndpointTestResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *NetworkDynamicEndpointTestResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetAvgLatency

`func (o *NetworkDynamicEndpointTestResult) GetAvgLatency() float64`

GetAvgLatency returns the AvgLatency field if non-nil, zero value otherwise.

### GetAvgLatencyOk

`func (o *NetworkDynamicEndpointTestResult) GetAvgLatencyOk() (*float64, bool)`

GetAvgLatencyOk returns a tuple with the AvgLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgLatency

`func (o *NetworkDynamicEndpointTestResult) SetAvgLatency(v float64)`

SetAvgLatency sets AvgLatency field to given value.

### HasAvgLatency

`func (o *NetworkDynamicEndpointTestResult) HasAvgLatency() bool`

HasAvgLatency returns a boolean if a field has been set.


### GetErrorDetails

`func (o *NetworkDynamicEndpointTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *NetworkDynamicEndpointTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *NetworkDynamicEndpointTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *NetworkDynamicEndpointTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetJitter

`func (o *NetworkDynamicEndpointTestResult) GetJitter() float64`

GetJitter returns the Jitter field if non-nil, zero value otherwise.

### GetJitterOk

`func (o *NetworkDynamicEndpointTestResult) GetJitterOk() (*float64, bool)`

GetJitterOk returns a tuple with the Jitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitter

`func (o *NetworkDynamicEndpointTestResult) SetJitter(v float64)`

SetJitter sets Jitter field to given value.

### HasJitter

`func (o *NetworkDynamicEndpointTestResult) HasJitter() bool`

HasJitter returns a boolean if a field has been set.


### GetScore

`func (o *NetworkDynamicEndpointTestResult) GetScore() EndpointPingDataPointScore`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *NetworkDynamicEndpointTestResult) GetScoreOk() (*EndpointPingDataPointScore, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *NetworkDynamicEndpointTestResult) SetScore(v EndpointPingDataPointScore)`

SetScore sets Score field to given value.

### HasScore

`func (o *NetworkDynamicEndpointTestResult) HasScore() bool`

HasScore returns a boolean if a field has been set.


### GetZtaMetrics

`func (o *NetworkDynamicEndpointTestResult) GetZtaMetrics() []EndpointZtaMetrics`

GetZtaMetrics returns the ZtaMetrics field if non-nil, zero value otherwise.

### GetZtaMetricsOk

`func (o *NetworkDynamicEndpointTestResult) GetZtaMetricsOk() ([]EndpointZtaMetrics, bool)`

GetZtaMetricsOk returns a tuple with the ZtaMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZtaMetrics

`func (o *NetworkDynamicEndpointTestResult) SetZtaMetrics(v []EndpointZtaMetrics)`

SetZtaMetrics sets ZtaMetrics field to given value.

### HasZtaMetrics

`func (o *NetworkDynamicEndpointTestResult) HasZtaMetrics() bool`

HasZtaMetrics returns a boolean if a field has been set.


### GetIsIcmpBlocked

`func (o *NetworkDynamicEndpointTestResult) GetIsIcmpBlocked() bool`

GetIsIcmpBlocked returns the IsIcmpBlocked field if non-nil, zero value otherwise.

### GetIsIcmpBlockedOk

`func (o *NetworkDynamicEndpointTestResult) GetIsIcmpBlockedOk() (*bool, bool)`

GetIsIcmpBlockedOk returns a tuple with the IsIcmpBlocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIcmpBlocked

`func (o *NetworkDynamicEndpointTestResult) SetIsIcmpBlocked(v bool)`

SetIsIcmpBlocked sets IsIcmpBlocked field to given value.

### HasIsIcmpBlocked

`func (o *NetworkDynamicEndpointTestResult) HasIsIcmpBlocked() bool`

HasIsIcmpBlocked returns a boolean if a field has been set.


### GetLoss

`func (o *NetworkDynamicEndpointTestResult) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *NetworkDynamicEndpointTestResult) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *NetworkDynamicEndpointTestResult) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *NetworkDynamicEndpointTestResult) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetMaxLatency

`func (o *NetworkDynamicEndpointTestResult) GetMaxLatency() float64`

GetMaxLatency returns the MaxLatency field if non-nil, zero value otherwise.

### GetMaxLatencyOk

`func (o *NetworkDynamicEndpointTestResult) GetMaxLatencyOk() (*float64, bool)`

GetMaxLatencyOk returns a tuple with the MaxLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxLatency

`func (o *NetworkDynamicEndpointTestResult) SetMaxLatency(v float64)`

SetMaxLatency sets MaxLatency field to given value.

### HasMaxLatency

`func (o *NetworkDynamicEndpointTestResult) HasMaxLatency() bool`

HasMaxLatency returns a boolean if a field has been set.


### GetMinLatency

`func (o *NetworkDynamicEndpointTestResult) GetMinLatency() float64`

GetMinLatency returns the MinLatency field if non-nil, zero value otherwise.

### GetMinLatencyOk

`func (o *NetworkDynamicEndpointTestResult) GetMinLatencyOk() (*float64, bool)`

GetMinLatencyOk returns a tuple with the MinLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinLatency

`func (o *NetworkDynamicEndpointTestResult) SetMinLatency(v float64)`

SetMinLatency sets MinLatency field to given value.

### HasMinLatency

`func (o *NetworkDynamicEndpointTestResult) HasMinLatency() bool`

HasMinLatency returns a boolean if a field has been set.


### GetApplication

`func (o *NetworkDynamicEndpointTestResult) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *NetworkDynamicEndpointTestResult) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *NetworkDynamicEndpointTestResult) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *NetworkDynamicEndpointTestResult) HasApplication() bool`

HasApplication returns a boolean if a field has been set.


### GetProtocol

`func (o *NetworkDynamicEndpointTestResult) GetProtocol() EndpointTestResultProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *NetworkDynamicEndpointTestResult) GetProtocolOk() (*EndpointTestResultProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *NetworkDynamicEndpointTestResult) SetProtocol(v EndpointTestResultProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *NetworkDynamicEndpointTestResult) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *NetworkDynamicEndpointTestResult) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *NetworkDynamicEndpointTestResult) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *NetworkDynamicEndpointTestResult) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *NetworkDynamicEndpointTestResult) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetUdpProbeMode

`func (o *NetworkDynamicEndpointTestResult) GetUdpProbeMode() UdpProbeModeResponse`

GetUdpProbeMode returns the UdpProbeMode field if non-nil, zero value otherwise.

### GetUdpProbeModeOk

`func (o *NetworkDynamicEndpointTestResult) GetUdpProbeModeOk() (*UdpProbeModeResponse, bool)`

GetUdpProbeModeOk returns a tuple with the UdpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUdpProbeMode

`func (o *NetworkDynamicEndpointTestResult) SetUdpProbeMode(v UdpProbeModeResponse)`

SetUdpProbeMode sets UdpProbeMode field to given value.

### HasUdpProbeMode

`func (o *NetworkDynamicEndpointTestResult) HasUdpProbeMode() bool`

HasUdpProbeMode returns a boolean if a field has been set.


### GetWebex

`func (o *NetworkDynamicEndpointTestResult) GetWebex() DynamicEndpointTestWebex`

GetWebex returns the Webex field if non-nil, zero value otherwise.

### GetWebexOk

`func (o *NetworkDynamicEndpointTestResult) GetWebexOk() (*DynamicEndpointTestWebex, bool)`

GetWebexOk returns a tuple with the Webex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebex

`func (o *NetworkDynamicEndpointTestResult) SetWebex(v DynamicEndpointTestWebex)`

SetWebex sets Webex field to given value.

### HasWebex

`func (o *NetworkDynamicEndpointTestResult) HasWebex() bool`

HasWebex returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


