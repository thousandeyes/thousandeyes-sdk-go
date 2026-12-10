# RealUserEndpointTestNetwork

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NetworkProfile** | Pointer to [**NetworkProfile**](NetworkProfile.md) |  | [optional] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 
**GatewayPing** | Pointer to [**GatewayNetworkPing**](GatewayNetworkPing.md) |  | [optional] 
**Ping** | Pointer to [**TargetNetworkPing**](TargetNetworkPing.md) |  | [optional] 
**Traceroute** | Pointer to [**TargetTraceroute**](TargetTraceroute.md) |  | [optional] 
**ConnectRtt** | Pointer to **float64** | Represents the number of milliseconds required to establish TCP connectivity with the target. | [optional] [readonly] 
**IsIcmpBlocked** | Pointer to **bool** | Set to &#x60;true&#x60; if network target is blocking ICMP echo (ping) queries. | [optional] [readonly] 
**Errors** | Pointer to **[]string** | Array of string representing possible network errors. | [optional] [readonly] 
**VpnPing** | Pointer to [**VpnNetworkPing**](VpnNetworkPing.md) |  | [optional] 
**VpnTraceroute** | Pointer to [**VpnTraceroute**](VpnTraceroute.md) |  | [optional] 

## Methods

### NewRealUserEndpointTestNetwork

`func NewRealUserEndpointTestNetwork() *RealUserEndpointTestNetwork`

NewRealUserEndpointTestNetwork instantiates a new RealUserEndpointTestNetwork object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestNetworkWithDefaults

`func NewRealUserEndpointTestNetworkWithDefaults() *RealUserEndpointTestNetwork`

NewRealUserEndpointTestNetworkWithDefaults instantiates a new RealUserEndpointTestNetwork object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNetworkProfile

`func (o *RealUserEndpointTestNetwork) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *RealUserEndpointTestNetwork) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *RealUserEndpointTestNetwork) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *RealUserEndpointTestNetwork) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *RealUserEndpointTestNetwork) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *RealUserEndpointTestNetwork) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *RealUserEndpointTestNetwork) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *RealUserEndpointTestNetwork) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetGatewayPing

`func (o *RealUserEndpointTestNetwork) GetGatewayPing() GatewayNetworkPing`

GetGatewayPing returns the GatewayPing field if non-nil, zero value otherwise.

### GetGatewayPingOk

`func (o *RealUserEndpointTestNetwork) GetGatewayPingOk() (*GatewayNetworkPing, bool)`

GetGatewayPingOk returns a tuple with the GatewayPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGatewayPing

`func (o *RealUserEndpointTestNetwork) SetGatewayPing(v GatewayNetworkPing)`

SetGatewayPing sets GatewayPing field to given value.

### HasGatewayPing

`func (o *RealUserEndpointTestNetwork) HasGatewayPing() bool`

HasGatewayPing returns a boolean if a field has been set.


### GetPing

`func (o *RealUserEndpointTestNetwork) GetPing() TargetNetworkPing`

GetPing returns the Ping field if non-nil, zero value otherwise.

### GetPingOk

`func (o *RealUserEndpointTestNetwork) GetPingOk() (*TargetNetworkPing, bool)`

GetPingOk returns a tuple with the Ping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPing

`func (o *RealUserEndpointTestNetwork) SetPing(v TargetNetworkPing)`

SetPing sets Ping field to given value.

### HasPing

`func (o *RealUserEndpointTestNetwork) HasPing() bool`

HasPing returns a boolean if a field has been set.


### GetTraceroute

`func (o *RealUserEndpointTestNetwork) GetTraceroute() TargetTraceroute`

GetTraceroute returns the Traceroute field if non-nil, zero value otherwise.

### GetTracerouteOk

`func (o *RealUserEndpointTestNetwork) GetTracerouteOk() (*TargetTraceroute, bool)`

GetTracerouteOk returns a tuple with the Traceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceroute

`func (o *RealUserEndpointTestNetwork) SetTraceroute(v TargetTraceroute)`

SetTraceroute sets Traceroute field to given value.

### HasTraceroute

`func (o *RealUserEndpointTestNetwork) HasTraceroute() bool`

HasTraceroute returns a boolean if a field has been set.


### GetConnectRtt

`func (o *RealUserEndpointTestNetwork) GetConnectRtt() float64`

GetConnectRtt returns the ConnectRtt field if non-nil, zero value otherwise.

### GetConnectRttOk

`func (o *RealUserEndpointTestNetwork) GetConnectRttOk() (*float64, bool)`

GetConnectRttOk returns a tuple with the ConnectRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectRtt

`func (o *RealUserEndpointTestNetwork) SetConnectRtt(v float64)`

SetConnectRtt sets ConnectRtt field to given value.

### HasConnectRtt

`func (o *RealUserEndpointTestNetwork) HasConnectRtt() bool`

HasConnectRtt returns a boolean if a field has been set.


### GetIsIcmpBlocked

`func (o *RealUserEndpointTestNetwork) GetIsIcmpBlocked() bool`

GetIsIcmpBlocked returns the IsIcmpBlocked field if non-nil, zero value otherwise.

### GetIsIcmpBlockedOk

`func (o *RealUserEndpointTestNetwork) GetIsIcmpBlockedOk() (*bool, bool)`

GetIsIcmpBlockedOk returns a tuple with the IsIcmpBlocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsIcmpBlocked

`func (o *RealUserEndpointTestNetwork) SetIsIcmpBlocked(v bool)`

SetIsIcmpBlocked sets IsIcmpBlocked field to given value.

### HasIsIcmpBlocked

`func (o *RealUserEndpointTestNetwork) HasIsIcmpBlocked() bool`

HasIsIcmpBlocked returns a boolean if a field has been set.


### GetErrors

`func (o *RealUserEndpointTestNetwork) GetErrors() []string`

GetErrors returns the Errors field if non-nil, zero value otherwise.

### GetErrorsOk

`func (o *RealUserEndpointTestNetwork) GetErrorsOk() ([]string, bool)`

GetErrorsOk returns a tuple with the Errors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrors

`func (o *RealUserEndpointTestNetwork) SetErrors(v []string)`

SetErrors sets Errors field to given value.

### HasErrors

`func (o *RealUserEndpointTestNetwork) HasErrors() bool`

HasErrors returns a boolean if a field has been set.


### GetVpnPing

`func (o *RealUserEndpointTestNetwork) GetVpnPing() VpnNetworkPing`

GetVpnPing returns the VpnPing field if non-nil, zero value otherwise.

### GetVpnPingOk

`func (o *RealUserEndpointTestNetwork) GetVpnPingOk() (*VpnNetworkPing, bool)`

GetVpnPingOk returns a tuple with the VpnPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnPing

`func (o *RealUserEndpointTestNetwork) SetVpnPing(v VpnNetworkPing)`

SetVpnPing sets VpnPing field to given value.

### HasVpnPing

`func (o *RealUserEndpointTestNetwork) HasVpnPing() bool`

HasVpnPing returns a boolean if a field has been set.


### GetVpnTraceroute

`func (o *RealUserEndpointTestNetwork) GetVpnTraceroute() VpnTraceroute`

GetVpnTraceroute returns the VpnTraceroute field if non-nil, zero value otherwise.

### GetVpnTracerouteOk

`func (o *RealUserEndpointTestNetwork) GetVpnTracerouteOk() (*VpnTraceroute, bool)`

GetVpnTracerouteOk returns a tuple with the VpnTraceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnTraceroute

`func (o *RealUserEndpointTestNetwork) SetVpnTraceroute(v VpnTraceroute)`

SetVpnTraceroute sets VpnTraceroute field to given value.

### HasVpnTraceroute

`func (o *RealUserEndpointTestNetwork) HasVpnTraceroute() bool`

HasVpnTraceroute returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


