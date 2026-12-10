# LocalNetworkTopologyResult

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
**Coordinates** | Pointer to [**RealUserEndpointTestCoordinates**](RealUserEndpointTestCoordinates.md) |  | [optional] 
**NetworkProfile** | Pointer to [**NetworkProfile**](NetworkProfile.md) |  | [optional] 
**IcmpTraceroute** | Pointer to [**Traceroute**](Traceroute.md) |  | [optional] 
**IcmpTraceroutes** | Pointer to [**[]Traceroute**](Traceroute.md) |  | [optional] 

## Methods

### NewLocalNetworkTopologyResult

`func NewLocalNetworkTopologyResult() *LocalNetworkTopologyResult`

NewLocalNetworkTopologyResult instantiates a new LocalNetworkTopologyResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalNetworkTopologyResultWithDefaults

`func NewLocalNetworkTopologyResultWithDefaults() *LocalNetworkTopologyResult`

NewLocalNetworkTopologyResultWithDefaults instantiates a new LocalNetworkTopologyResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *LocalNetworkTopologyResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *LocalNetworkTopologyResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *LocalNetworkTopologyResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *LocalNetworkTopologyResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetDate

`func (o *LocalNetworkTopologyResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *LocalNetworkTopologyResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *LocalNetworkTopologyResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *LocalNetworkTopologyResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetNetworkTopologyId

`func (o *LocalNetworkTopologyResult) GetNetworkTopologyId() string`

GetNetworkTopologyId returns the NetworkTopologyId field if non-nil, zero value otherwise.

### GetNetworkTopologyIdOk

`func (o *LocalNetworkTopologyResult) GetNetworkTopologyIdOk() (*string, bool)`

GetNetworkTopologyIdOk returns a tuple with the NetworkTopologyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkTopologyId

`func (o *LocalNetworkTopologyResult) SetNetworkTopologyId(v string)`

SetNetworkTopologyId sets NetworkTopologyId field to given value.

### HasNetworkTopologyId

`func (o *LocalNetworkTopologyResult) HasNetworkTopologyId() bool`

HasNetworkTopologyId returns a boolean if a field has been set.


### GetDnsServerTest

`func (o *LocalNetworkTopologyResult) GetDnsServerTest() LocalNetworkTopologyDnsServerTest`

GetDnsServerTest returns the DnsServerTest field if non-nil, zero value otherwise.

### GetDnsServerTestOk

`func (o *LocalNetworkTopologyResult) GetDnsServerTestOk() (*LocalNetworkTopologyDnsServerTest, bool)`

GetDnsServerTestOk returns a tuple with the DnsServerTest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServerTest

`func (o *LocalNetworkTopologyResult) SetDnsServerTest(v LocalNetworkTopologyDnsServerTest)`

SetDnsServerTest sets DnsServerTest field to given value.

### HasDnsServerTest

`func (o *LocalNetworkTopologyResult) HasDnsServerTest() bool`

HasDnsServerTest returns a boolean if a field has been set.


### GetRoundId

`func (o *LocalNetworkTopologyResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *LocalNetworkTopologyResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *LocalNetworkTopologyResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *LocalNetworkTopologyResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetTarget

`func (o *LocalNetworkTopologyResult) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *LocalNetworkTopologyResult) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *LocalNetworkTopologyResult) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *LocalNetworkTopologyResult) HasTarget() bool`

HasTarget returns a boolean if a field has been set.


### GetTargetPort

`func (o *LocalNetworkTopologyResult) GetTargetPort() int32`

GetTargetPort returns the TargetPort field if non-nil, zero value otherwise.

### GetTargetPortOk

`func (o *LocalNetworkTopologyResult) GetTargetPortOk() (*int32, bool)`

GetTargetPortOk returns a tuple with the TargetPort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetPort

`func (o *LocalNetworkTopologyResult) SetTargetPort(v int32)`

SetTargetPort sets TargetPort field to given value.

### HasTargetPort

`func (o *LocalNetworkTopologyResult) HasTargetPort() bool`

HasTargetPort returns a boolean if a field has been set.


### GetType

`func (o *LocalNetworkTopologyResult) GetType() NetworkTopologyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *LocalNetworkTopologyResult) GetTypeOk() (*NetworkTopologyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *LocalNetworkTopologyResult) SetType(v NetworkTopologyType)`

SetType sets Type field to given value.

### HasType

`func (o *LocalNetworkTopologyResult) HasType() bool`

HasType returns a boolean if a field has been set.


### GetIcmpPing

`func (o *LocalNetworkTopologyResult) GetIcmpPing() NetworkPing`

GetIcmpPing returns the IcmpPing field if non-nil, zero value otherwise.

### GetIcmpPingOk

`func (o *LocalNetworkTopologyResult) GetIcmpPingOk() (*NetworkPing, bool)`

GetIcmpPingOk returns a tuple with the IcmpPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcmpPing

`func (o *LocalNetworkTopologyResult) SetIcmpPing(v NetworkPing)`

SetIcmpPing sets IcmpPing field to given value.

### HasIcmpPing

`func (o *LocalNetworkTopologyResult) HasIcmpPing() bool`

HasIcmpPing returns a boolean if a field has been set.


### GetIsIcmpBlocked

`func (o *LocalNetworkTopologyResult) GetIsIcmpBlocked() bool`

GetIsIcmpBlocked returns the IsIcmpBlocked field if non-nil, zero value otherwise.

### GetIsIcmpBlockedOk

`func (o *LocalNetworkTopologyResult) GetIsIcmpBlockedOk() (*bool, bool)`

GetIsIcmpBlockedOk returns a tuple with the IsIcmpBlocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIcmpBlocked

`func (o *LocalNetworkTopologyResult) SetIsIcmpBlocked(v bool)`

SetIsIcmpBlocked sets IsIcmpBlocked field to given value.

### HasIsIcmpBlocked

`func (o *LocalNetworkTopologyResult) HasIsIcmpBlocked() bool`

HasIsIcmpBlocked returns a boolean if a field has been set.


### GetTcpConnect

`func (o *LocalNetworkTopologyResult) GetTcpConnect() TcpConnect`

GetTcpConnect returns the TcpConnect field if non-nil, zero value otherwise.

### GetTcpConnectOk

`func (o *LocalNetworkTopologyResult) GetTcpConnectOk() (*TcpConnect, bool)`

GetTcpConnectOk returns a tuple with the TcpConnect field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpConnect

`func (o *LocalNetworkTopologyResult) SetTcpConnect(v TcpConnect)`

SetTcpConnect sets TcpConnect field to given value.

### HasTcpConnect

`func (o *LocalNetworkTopologyResult) HasTcpConnect() bool`

HasTcpConnect returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *LocalNetworkTopologyResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *LocalNetworkTopologyResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *LocalNetworkTopologyResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *LocalNetworkTopologyResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetSystemMetricDetails

`func (o *LocalNetworkTopologyResult) GetSystemMetricDetails() SystemMetricDetails`

GetSystemMetricDetails returns the SystemMetricDetails field if non-nil, zero value otherwise.

### GetSystemMetricDetailsOk

`func (o *LocalNetworkTopologyResult) GetSystemMetricDetailsOk() (*SystemMetricDetails, bool)`

GetSystemMetricDetailsOk returns a tuple with the SystemMetricDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetricDetails

`func (o *LocalNetworkTopologyResult) SetSystemMetricDetails(v SystemMetricDetails)`

SetSystemMetricDetails sets SystemMetricDetails field to given value.

### HasSystemMetricDetails

`func (o *LocalNetworkTopologyResult) HasSystemMetricDetails() bool`

HasSystemMetricDetails returns a boolean if a field has been set.


### GetVpnScore

`func (o *LocalNetworkTopologyResult) GetVpnScore() EndpointProbeVpnScore`

GetVpnScore returns the VpnScore field if non-nil, zero value otherwise.

### GetVpnScoreOk

`func (o *LocalNetworkTopologyResult) GetVpnScoreOk() (*EndpointProbeVpnScore, bool)`

GetVpnScoreOk returns a tuple with the VpnScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnScore

`func (o *LocalNetworkTopologyResult) SetVpnScore(v EndpointProbeVpnScore)`

SetVpnScore sets VpnScore field to given value.

### HasVpnScore

`func (o *LocalNetworkTopologyResult) HasVpnScore() bool`

HasVpnScore returns a boolean if a field has been set.


### GetGatewayScore

`func (o *LocalNetworkTopologyResult) GetGatewayScore() EndpointProbeGatewayScore`

GetGatewayScore returns the GatewayScore field if non-nil, zero value otherwise.

### GetGatewayScoreOk

`func (o *LocalNetworkTopologyResult) GetGatewayScoreOk() (*EndpointProbeGatewayScore, bool)`

GetGatewayScoreOk returns a tuple with the GatewayScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewayScore

`func (o *LocalNetworkTopologyResult) SetGatewayScore(v EndpointProbeGatewayScore)`

SetGatewayScore sets GatewayScore field to given value.

### HasGatewayScore

`func (o *LocalNetworkTopologyResult) HasGatewayScore() bool`

HasGatewayScore returns a boolean if a field has been set.


### GetProxyScore

`func (o *LocalNetworkTopologyResult) GetProxyScore() EndpointProbeProxyScore`

GetProxyScore returns the ProxyScore field if non-nil, zero value otherwise.

### GetProxyScoreOk

`func (o *LocalNetworkTopologyResult) GetProxyScoreOk() (*EndpointProbeProxyScore, bool)`

GetProxyScoreOk returns a tuple with the ProxyScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyScore

`func (o *LocalNetworkTopologyResult) SetProxyScore(v EndpointProbeProxyScore)`

SetProxyScore sets ProxyScore field to given value.

### HasProxyScore

`func (o *LocalNetworkTopologyResult) HasProxyScore() bool`

HasProxyScore returns a boolean if a field has been set.


### GetConnectionScore

`func (o *LocalNetworkTopologyResult) GetConnectionScore() EndpointProbeConnectionScore`

GetConnectionScore returns the ConnectionScore field if non-nil, zero value otherwise.

### GetConnectionScoreOk

`func (o *LocalNetworkTopologyResult) GetConnectionScoreOk() (*EndpointProbeConnectionScore, bool)`

GetConnectionScoreOk returns a tuple with the ConnectionScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectionScore

`func (o *LocalNetworkTopologyResult) SetConnectionScore(v EndpointProbeConnectionScore)`

SetConnectionScore sets ConnectionScore field to given value.

### HasConnectionScore

`func (o *LocalNetworkTopologyResult) HasConnectionScore() bool`

HasConnectionScore returns a boolean if a field has been set.


### GetWirelessOnboarding

`func (o *LocalNetworkTopologyResult) GetWirelessOnboarding() WirelessOnboarding`

GetWirelessOnboarding returns the WirelessOnboarding field if non-nil, zero value otherwise.

### GetWirelessOnboardingOk

`func (o *LocalNetworkTopologyResult) GetWirelessOnboardingOk() (*WirelessOnboarding, bool)`

GetWirelessOnboardingOk returns a tuple with the WirelessOnboarding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessOnboarding

`func (o *LocalNetworkTopologyResult) SetWirelessOnboarding(v WirelessOnboarding)`

SetWirelessOnboarding sets WirelessOnboarding field to given value.

### HasWirelessOnboarding

`func (o *LocalNetworkTopologyResult) HasWirelessOnboarding() bool`

HasWirelessOnboarding returns a boolean if a field has been set.


### GetAgentScore

`func (o *LocalNetworkTopologyResult) GetAgentScore() EndpointProbeAgentScore`

GetAgentScore returns the AgentScore field if non-nil, zero value otherwise.

### GetAgentScoreOk

`func (o *LocalNetworkTopologyResult) GetAgentScoreOk() (*EndpointProbeAgentScore, bool)`

GetAgentScoreOk returns a tuple with the AgentScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentScore

`func (o *LocalNetworkTopologyResult) SetAgentScore(v EndpointProbeAgentScore)`

SetAgentScore sets AgentScore field to given value.

### HasAgentScore

`func (o *LocalNetworkTopologyResult) HasAgentScore() bool`

HasAgentScore returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *LocalNetworkTopologyResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *LocalNetworkTopologyResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *LocalNetworkTopologyResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *LocalNetworkTopologyResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *LocalNetworkTopologyResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *LocalNetworkTopologyResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *LocalNetworkTopologyResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *LocalNetworkTopologyResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *LocalNetworkTopologyResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *LocalNetworkTopologyResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *LocalNetworkTopologyResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *LocalNetworkTopologyResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetCoordinates

`func (o *LocalNetworkTopologyResult) GetCoordinates() RealUserEndpointTestCoordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *LocalNetworkTopologyResult) GetCoordinatesOk() (*RealUserEndpointTestCoordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *LocalNetworkTopologyResult) SetCoordinates(v RealUserEndpointTestCoordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *LocalNetworkTopologyResult) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *LocalNetworkTopologyResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *LocalNetworkTopologyResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *LocalNetworkTopologyResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *LocalNetworkTopologyResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetIcmpTraceroute

`func (o *LocalNetworkTopologyResult) GetIcmpTraceroute() Traceroute`

GetIcmpTraceroute returns the IcmpTraceroute field if non-nil, zero value otherwise.

### GetIcmpTracerouteOk

`func (o *LocalNetworkTopologyResult) GetIcmpTracerouteOk() (*Traceroute, bool)`

GetIcmpTracerouteOk returns a tuple with the IcmpTraceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcmpTraceroute

`func (o *LocalNetworkTopologyResult) SetIcmpTraceroute(v Traceroute)`

SetIcmpTraceroute sets IcmpTraceroute field to given value.

### HasIcmpTraceroute

`func (o *LocalNetworkTopologyResult) HasIcmpTraceroute() bool`

HasIcmpTraceroute returns a boolean if a field has been set.


### GetIcmpTraceroutes

`func (o *LocalNetworkTopologyResult) GetIcmpTraceroutes() []Traceroute`

GetIcmpTraceroutes returns the IcmpTraceroutes field if non-nil, zero value otherwise.

### GetIcmpTraceroutesOk

`func (o *LocalNetworkTopologyResult) GetIcmpTraceroutesOk() ([]Traceroute, bool)`

GetIcmpTraceroutesOk returns a tuple with the IcmpTraceroutes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIcmpTraceroutes

`func (o *LocalNetworkTopologyResult) SetIcmpTraceroutes(v []Traceroute)`

SetIcmpTraceroutes sets IcmpTraceroutes field to given value.

### HasIcmpTraceroutes

`func (o *LocalNetworkTopologyResult) HasIcmpTraceroutes() bool`

HasIcmpTraceroutes returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


