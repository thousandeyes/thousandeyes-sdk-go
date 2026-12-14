# LocalNetworkTopologyResultBase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**Date** | Pointer to **time.Time** | UTC date when endpoint network topology took place (ISO date-time format). | [optional] [readonly] 
**NetworkTopologyId** | Pointer to **string** | Network topology ID. Each network topology occurrence has a unique ID. | [optional] [readonly] 
**DnsServerTest** | Pointer to [**LocalNetworkTopologyDnsServerTest**](LocalNetworkTopologyDnsServerTest.md) |  | [optional] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**Target** | Pointer to **string** | IP of the target the network topology was performed against. This is typically a default gateway, proxy or VPN endpoint. | [optional] [readonly] 
**TargetPort** | Pointer to **int32** | Port of the target the network topology was performed against. | [optional] [readonly] 
**Type** | Pointer to [**NetworkTopologyType**](NetworkTopologyType.md) |  | [optional] 
**IcmpPing** | Pointer to [**NetworkPing**](NetworkPing.md) |  | [optional] 
**IsIcmpBlocked** | Pointer to **bool** | Set to &#x60;true&#x60; if network target is blocking ICMP echo (ping) queries. | [optional] [readonly] 
**TcpConnect** | Pointer to [**TcpConnect**](TcpConnect.md) |  | [optional] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 
**SystemMetricDetails** | Pointer to [**SystemMetricDetails**](SystemMetricDetails.md) |  | [optional] 
**VpnScore** | Pointer to [**EndpointProbeVpnScore**](EndpointProbeVpnScore.md) |  | [optional] 
**GatewayScore** | Pointer to [**EndpointProbeGatewayScore**](EndpointProbeGatewayScore.md) |  | [optional] 
**ProxyScore** | Pointer to [**EndpointProbeProxyScore**](EndpointProbeProxyScore.md) |  | [optional] 
**ConnectionScore** | Pointer to [**EndpointProbeConnectionScore**](EndpointProbeConnectionScore.md) |  | [optional] 
**WirelessOnboarding** | Pointer to [**WirelessOnboarding**](WirelessOnboarding.md) |  | [optional] 
**AgentScore** | Pointer to [**EndpointProbeAgentScore**](EndpointProbeAgentScore.md) |  | [optional] 
**BatteryMetrics** | Pointer to [**BatteryMetrics**](BatteryMetrics.md) |  | [optional] 
**CellularProfile** | Pointer to [**CellularProfile**](CellularProfile.md) |  | [optional] 
**Platform** | Pointer to [**Platform**](Platform.md) |  | [optional] 

## Methods

### NewLocalNetworkTopologyResultBase

`func NewLocalNetworkTopologyResultBase() *LocalNetworkTopologyResultBase`

NewLocalNetworkTopologyResultBase instantiates a new LocalNetworkTopologyResultBase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalNetworkTopologyResultBaseWithDefaults

`func NewLocalNetworkTopologyResultBaseWithDefaults() *LocalNetworkTopologyResultBase`

NewLocalNetworkTopologyResultBaseWithDefaults instantiates a new LocalNetworkTopologyResultBase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *LocalNetworkTopologyResultBase) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *LocalNetworkTopologyResultBase) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *LocalNetworkTopologyResultBase) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *LocalNetworkTopologyResultBase) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetDate

`func (o *LocalNetworkTopologyResultBase) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *LocalNetworkTopologyResultBase) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *LocalNetworkTopologyResultBase) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *LocalNetworkTopologyResultBase) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetNetworkTopologyId

`func (o *LocalNetworkTopologyResultBase) GetNetworkTopologyId() string`

GetNetworkTopologyId returns the NetworkTopologyId field if non-nil, zero value otherwise.

### GetNetworkTopologyIdOk

`func (o *LocalNetworkTopologyResultBase) GetNetworkTopologyIdOk() (*string, bool)`

GetNetworkTopologyIdOk returns a tuple with the NetworkTopologyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkTopologyId

`func (o *LocalNetworkTopologyResultBase) SetNetworkTopologyId(v string)`

SetNetworkTopologyId sets NetworkTopologyId field to given value.

### HasNetworkTopologyId

`func (o *LocalNetworkTopologyResultBase) HasNetworkTopologyId() bool`

HasNetworkTopologyId returns a boolean if a field has been set.


### GetDnsServerTest

`func (o *LocalNetworkTopologyResultBase) GetDnsServerTest() LocalNetworkTopologyDnsServerTest`

GetDnsServerTest returns the DnsServerTest field if non-nil, zero value otherwise.

### GetDnsServerTestOk

`func (o *LocalNetworkTopologyResultBase) GetDnsServerTestOk() (*LocalNetworkTopologyDnsServerTest, bool)`

GetDnsServerTestOk returns a tuple with the DnsServerTest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServerTest

`func (o *LocalNetworkTopologyResultBase) SetDnsServerTest(v LocalNetworkTopologyDnsServerTest)`

SetDnsServerTest sets DnsServerTest field to given value.

### HasDnsServerTest

`func (o *LocalNetworkTopologyResultBase) HasDnsServerTest() bool`

HasDnsServerTest returns a boolean if a field has been set.


### GetRoundId

`func (o *LocalNetworkTopologyResultBase) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *LocalNetworkTopologyResultBase) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *LocalNetworkTopologyResultBase) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *LocalNetworkTopologyResultBase) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetTarget

`func (o *LocalNetworkTopologyResultBase) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *LocalNetworkTopologyResultBase) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *LocalNetworkTopologyResultBase) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *LocalNetworkTopologyResultBase) HasTarget() bool`

HasTarget returns a boolean if a field has been set.


### GetTargetPort

`func (o *LocalNetworkTopologyResultBase) GetTargetPort() int32`

GetTargetPort returns the TargetPort field if non-nil, zero value otherwise.

### GetTargetPortOk

`func (o *LocalNetworkTopologyResultBase) GetTargetPortOk() (*int32, bool)`

GetTargetPortOk returns a tuple with the TargetPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetPort

`func (o *LocalNetworkTopologyResultBase) SetTargetPort(v int32)`

SetTargetPort sets TargetPort field to given value.

### HasTargetPort

`func (o *LocalNetworkTopologyResultBase) HasTargetPort() bool`

HasTargetPort returns a boolean if a field has been set.


### GetType

`func (o *LocalNetworkTopologyResultBase) GetType() NetworkTopologyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LocalNetworkTopologyResultBase) GetTypeOk() (*NetworkTopologyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LocalNetworkTopologyResultBase) SetType(v NetworkTopologyType)`

SetType sets Type field to given value.

### HasType

`func (o *LocalNetworkTopologyResultBase) HasType() bool`

HasType returns a boolean if a field has been set.


### GetIcmpPing

`func (o *LocalNetworkTopologyResultBase) GetIcmpPing() NetworkPing`

GetIcmpPing returns the IcmpPing field if non-nil, zero value otherwise.

### GetIcmpPingOk

`func (o *LocalNetworkTopologyResultBase) GetIcmpPingOk() (*NetworkPing, bool)`

GetIcmpPingOk returns a tuple with the IcmpPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcmpPing

`func (o *LocalNetworkTopologyResultBase) SetIcmpPing(v NetworkPing)`

SetIcmpPing sets IcmpPing field to given value.

### HasIcmpPing

`func (o *LocalNetworkTopologyResultBase) HasIcmpPing() bool`

HasIcmpPing returns a boolean if a field has been set.


### GetIsIcmpBlocked

`func (o *LocalNetworkTopologyResultBase) GetIsIcmpBlocked() bool`

GetIsIcmpBlocked returns the IsIcmpBlocked field if non-nil, zero value otherwise.

### GetIsIcmpBlockedOk

`func (o *LocalNetworkTopologyResultBase) GetIsIcmpBlockedOk() (*bool, bool)`

GetIsIcmpBlockedOk returns a tuple with the IsIcmpBlocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIcmpBlocked

`func (o *LocalNetworkTopologyResultBase) SetIsIcmpBlocked(v bool)`

SetIsIcmpBlocked sets IsIcmpBlocked field to given value.

### HasIsIcmpBlocked

`func (o *LocalNetworkTopologyResultBase) HasIsIcmpBlocked() bool`

HasIsIcmpBlocked returns a boolean if a field has been set.


### GetTcpConnect

`func (o *LocalNetworkTopologyResultBase) GetTcpConnect() TcpConnect`

GetTcpConnect returns the TcpConnect field if non-nil, zero value otherwise.

### GetTcpConnectOk

`func (o *LocalNetworkTopologyResultBase) GetTcpConnectOk() (*TcpConnect, bool)`

GetTcpConnectOk returns a tuple with the TcpConnect field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpConnect

`func (o *LocalNetworkTopologyResultBase) SetTcpConnect(v TcpConnect)`

SetTcpConnect sets TcpConnect field to given value.

### HasTcpConnect

`func (o *LocalNetworkTopologyResultBase) HasTcpConnect() bool`

HasTcpConnect returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *LocalNetworkTopologyResultBase) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *LocalNetworkTopologyResultBase) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *LocalNetworkTopologyResultBase) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *LocalNetworkTopologyResultBase) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetSystemMetricDetails

`func (o *LocalNetworkTopologyResultBase) GetSystemMetricDetails() SystemMetricDetails`

GetSystemMetricDetails returns the SystemMetricDetails field if non-nil, zero value otherwise.

### GetSystemMetricDetailsOk

`func (o *LocalNetworkTopologyResultBase) GetSystemMetricDetailsOk() (*SystemMetricDetails, bool)`

GetSystemMetricDetailsOk returns a tuple with the SystemMetricDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetricDetails

`func (o *LocalNetworkTopologyResultBase) SetSystemMetricDetails(v SystemMetricDetails)`

SetSystemMetricDetails sets SystemMetricDetails field to given value.

### HasSystemMetricDetails

`func (o *LocalNetworkTopologyResultBase) HasSystemMetricDetails() bool`

HasSystemMetricDetails returns a boolean if a field has been set.


### GetVpnScore

`func (o *LocalNetworkTopologyResultBase) GetVpnScore() EndpointProbeVpnScore`

GetVpnScore returns the VpnScore field if non-nil, zero value otherwise.

### GetVpnScoreOk

`func (o *LocalNetworkTopologyResultBase) GetVpnScoreOk() (*EndpointProbeVpnScore, bool)`

GetVpnScoreOk returns a tuple with the VpnScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnScore

`func (o *LocalNetworkTopologyResultBase) SetVpnScore(v EndpointProbeVpnScore)`

SetVpnScore sets VpnScore field to given value.

### HasVpnScore

`func (o *LocalNetworkTopologyResultBase) HasVpnScore() bool`

HasVpnScore returns a boolean if a field has been set.


### GetGatewayScore

`func (o *LocalNetworkTopologyResultBase) GetGatewayScore() EndpointProbeGatewayScore`

GetGatewayScore returns the GatewayScore field if non-nil, zero value otherwise.

### GetGatewayScoreOk

`func (o *LocalNetworkTopologyResultBase) GetGatewayScoreOk() (*EndpointProbeGatewayScore, bool)`

GetGatewayScoreOk returns a tuple with the GatewayScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewayScore

`func (o *LocalNetworkTopologyResultBase) SetGatewayScore(v EndpointProbeGatewayScore)`

SetGatewayScore sets GatewayScore field to given value.

### HasGatewayScore

`func (o *LocalNetworkTopologyResultBase) HasGatewayScore() bool`

HasGatewayScore returns a boolean if a field has been set.


### GetProxyScore

`func (o *LocalNetworkTopologyResultBase) GetProxyScore() EndpointProbeProxyScore`

GetProxyScore returns the ProxyScore field if non-nil, zero value otherwise.

### GetProxyScoreOk

`func (o *LocalNetworkTopologyResultBase) GetProxyScoreOk() (*EndpointProbeProxyScore, bool)`

GetProxyScoreOk returns a tuple with the ProxyScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyScore

`func (o *LocalNetworkTopologyResultBase) SetProxyScore(v EndpointProbeProxyScore)`

SetProxyScore sets ProxyScore field to given value.

### HasProxyScore

`func (o *LocalNetworkTopologyResultBase) HasProxyScore() bool`

HasProxyScore returns a boolean if a field has been set.


### GetConnectionScore

`func (o *LocalNetworkTopologyResultBase) GetConnectionScore() EndpointProbeConnectionScore`

GetConnectionScore returns the ConnectionScore field if non-nil, zero value otherwise.

### GetConnectionScoreOk

`func (o *LocalNetworkTopologyResultBase) GetConnectionScoreOk() (*EndpointProbeConnectionScore, bool)`

GetConnectionScoreOk returns a tuple with the ConnectionScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionScore

`func (o *LocalNetworkTopologyResultBase) SetConnectionScore(v EndpointProbeConnectionScore)`

SetConnectionScore sets ConnectionScore field to given value.

### HasConnectionScore

`func (o *LocalNetworkTopologyResultBase) HasConnectionScore() bool`

HasConnectionScore returns a boolean if a field has been set.


### GetWirelessOnboarding

`func (o *LocalNetworkTopologyResultBase) GetWirelessOnboarding() WirelessOnboarding`

GetWirelessOnboarding returns the WirelessOnboarding field if non-nil, zero value otherwise.

### GetWirelessOnboardingOk

`func (o *LocalNetworkTopologyResultBase) GetWirelessOnboardingOk() (*WirelessOnboarding, bool)`

GetWirelessOnboardingOk returns a tuple with the WirelessOnboarding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessOnboarding

`func (o *LocalNetworkTopologyResultBase) SetWirelessOnboarding(v WirelessOnboarding)`

SetWirelessOnboarding sets WirelessOnboarding field to given value.

### HasWirelessOnboarding

`func (o *LocalNetworkTopologyResultBase) HasWirelessOnboarding() bool`

HasWirelessOnboarding returns a boolean if a field has been set.


### GetAgentScore

`func (o *LocalNetworkTopologyResultBase) GetAgentScore() EndpointProbeAgentScore`

GetAgentScore returns the AgentScore field if non-nil, zero value otherwise.

### GetAgentScoreOk

`func (o *LocalNetworkTopologyResultBase) GetAgentScoreOk() (*EndpointProbeAgentScore, bool)`

GetAgentScoreOk returns a tuple with the AgentScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentScore

`func (o *LocalNetworkTopologyResultBase) SetAgentScore(v EndpointProbeAgentScore)`

SetAgentScore sets AgentScore field to given value.

### HasAgentScore

`func (o *LocalNetworkTopologyResultBase) HasAgentScore() bool`

HasAgentScore returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *LocalNetworkTopologyResultBase) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *LocalNetworkTopologyResultBase) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *LocalNetworkTopologyResultBase) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *LocalNetworkTopologyResultBase) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *LocalNetworkTopologyResultBase) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *LocalNetworkTopologyResultBase) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *LocalNetworkTopologyResultBase) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *LocalNetworkTopologyResultBase) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *LocalNetworkTopologyResultBase) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *LocalNetworkTopologyResultBase) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *LocalNetworkTopologyResultBase) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *LocalNetworkTopologyResultBase) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


