# RealUserEndpointTestNetworkResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**Date** | Pointer to **time.Time** | UTC date when endpoint real user test took place (ISO date-time format). | [optional] [readonly] 
**Id** | Pointer to **string** | Endpoint real user test ID. Each endpoint real user test occurrence has a unique ID. | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**Destination** | Pointer to [**NetworkMetrics**](NetworkMetrics.md) |  | [optional] 
**Vpn** | Pointer to [**NetworkMetrics**](NetworkMetrics.md) |  | [optional] 
**Proxy** | Pointer to [**NetworkMetrics**](NetworkMetrics.md) |  | [optional] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 

## Methods

### NewRealUserEndpointTestNetworkResult

`func NewRealUserEndpointTestNetworkResult() *RealUserEndpointTestNetworkResult`

NewRealUserEndpointTestNetworkResult instantiates a new RealUserEndpointTestNetworkResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestNetworkResultWithDefaults

`func NewRealUserEndpointTestNetworkResultWithDefaults() *RealUserEndpointTestNetworkResult`

NewRealUserEndpointTestNetworkResultWithDefaults instantiates a new RealUserEndpointTestNetworkResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *RealUserEndpointTestNetworkResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *RealUserEndpointTestNetworkResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *RealUserEndpointTestNetworkResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *RealUserEndpointTestNetworkResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetDate

`func (o *RealUserEndpointTestNetworkResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *RealUserEndpointTestNetworkResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *RealUserEndpointTestNetworkResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *RealUserEndpointTestNetworkResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetId

`func (o *RealUserEndpointTestNetworkResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RealUserEndpointTestNetworkResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RealUserEndpointTestNetworkResult) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RealUserEndpointTestNetworkResult) HasId() bool`

HasId returns a boolean if a field has been set.


### GetRoundId

`func (o *RealUserEndpointTestNetworkResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *RealUserEndpointTestNetworkResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *RealUserEndpointTestNetworkResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *RealUserEndpointTestNetworkResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetDestination

`func (o *RealUserEndpointTestNetworkResult) GetDestination() NetworkMetrics`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *RealUserEndpointTestNetworkResult) GetDestinationOk() (*NetworkMetrics, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *RealUserEndpointTestNetworkResult) SetDestination(v NetworkMetrics)`

SetDestination sets Destination field to given value.

### HasDestination

`func (o *RealUserEndpointTestNetworkResult) HasDestination() bool`

HasDestination returns a boolean if a field has been set.


### GetVpn

`func (o *RealUserEndpointTestNetworkResult) GetVpn() NetworkMetrics`

GetVpn returns the Vpn field if non-nil, zero value otherwise.

### GetVpnOk

`func (o *RealUserEndpointTestNetworkResult) GetVpnOk() (*NetworkMetrics, bool)`

GetVpnOk returns a tuple with the Vpn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpn

`func (o *RealUserEndpointTestNetworkResult) SetVpn(v NetworkMetrics)`

SetVpn sets Vpn field to given value.

### HasVpn

`func (o *RealUserEndpointTestNetworkResult) HasVpn() bool`

HasVpn returns a boolean if a field has been set.


### GetProxy

`func (o *RealUserEndpointTestNetworkResult) GetProxy() NetworkMetrics`

GetProxy returns the Proxy field if non-nil, zero value otherwise.

### GetProxyOk

`func (o *RealUserEndpointTestNetworkResult) GetProxyOk() (*NetworkMetrics, bool)`

GetProxyOk returns a tuple with the Proxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxy

`func (o *RealUserEndpointTestNetworkResult) SetProxy(v NetworkMetrics)`

SetProxy sets Proxy field to given value.

### HasProxy

`func (o *RealUserEndpointTestNetworkResult) HasProxy() bool`

HasProxy returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *RealUserEndpointTestNetworkResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *RealUserEndpointTestNetworkResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *RealUserEndpointTestNetworkResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *RealUserEndpointTestNetworkResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


