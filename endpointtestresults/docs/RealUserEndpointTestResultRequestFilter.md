# RealUserEndpointTestResultRequestFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Location** | Pointer to **[]string** | Location of the endpoint agent. | [optional] 
**Connection** | Pointer to [**[]InterfaceHardwareType**](InterfaceHardwareType.md) |  | [optional] 
**Platform** | Pointer to [**[]Platform**](Platform.md) |  | [optional] 
**Gateway** | Pointer to **[]string** | Endpoint agent default gateway IP address. | [optional] 
**ProxyTarget** | Pointer to **[]string** | Endpoint agent proxy IP address. | [optional] 
**VpnTarget** | Pointer to **[]string** | Endpoint agent VPN endpoint IP address. | [optional] 
**AgentId** | Pointer to **[]string** | Endpoint agent ID. | [optional] 
**NetworkId** | Pointer to **[]string** | Network ID. | [optional] 
**Ssid** | Pointer to **[]string** | WiFi SSID. | [optional] 
**Bssid** | Pointer to **[]string** | WiFi BSSID. | [optional] 
**NicModel** | Pointer to **[]string** | Filters results to NIC models that exactly match one of the provided values. Matching is case-sensitive. | [optional] 
**NicDriverVersion** | Pointer to **[]string** | Filters results to NIC driver versions that exactly match one of the provided values. Matching is case-sensitive. | [optional] 
**DestinationIp** | Pointer to **[]string** | Web site destination IP address. | [optional] 
**Domain** | Pointer to **[]string** | Web site base domain visited during the session. | [optional] 
**Trigger** | Pointer to [**[]Trigger**](Trigger.md) | Real user test trigger. | [optional] 
**VisitedSite** | Pointer to **[]string** | Web site domain visited during the session. | [optional] 

## Methods

### NewRealUserEndpointTestResultRequestFilter

`func NewRealUserEndpointTestResultRequestFilter() *RealUserEndpointTestResultRequestFilter`

NewRealUserEndpointTestResultRequestFilter instantiates a new RealUserEndpointTestResultRequestFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestResultRequestFilterWithDefaults

`func NewRealUserEndpointTestResultRequestFilterWithDefaults() *RealUserEndpointTestResultRequestFilter`

NewRealUserEndpointTestResultRequestFilterWithDefaults instantiates a new RealUserEndpointTestResultRequestFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *RealUserEndpointTestResultRequestFilter) GetLocation() []string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *RealUserEndpointTestResultRequestFilter) GetLocationOk() ([]string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *RealUserEndpointTestResultRequestFilter) SetLocation(v []string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *RealUserEndpointTestResultRequestFilter) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetConnection

`func (o *RealUserEndpointTestResultRequestFilter) GetConnection() []InterfaceHardwareType`

GetConnection returns the Connection field if non-nil, zero value otherwise.

### GetConnectionOk

`func (o *RealUserEndpointTestResultRequestFilter) GetConnectionOk() ([]InterfaceHardwareType, bool)`

GetConnectionOk returns a tuple with the Connection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnection

`func (o *RealUserEndpointTestResultRequestFilter) SetConnection(v []InterfaceHardwareType)`

SetConnection sets Connection field to given value.

### HasConnection

`func (o *RealUserEndpointTestResultRequestFilter) HasConnection() bool`

HasConnection returns a boolean if a field has been set.


### GetPlatform

`func (o *RealUserEndpointTestResultRequestFilter) GetPlatform() []Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *RealUserEndpointTestResultRequestFilter) GetPlatformOk() ([]Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *RealUserEndpointTestResultRequestFilter) SetPlatform(v []Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *RealUserEndpointTestResultRequestFilter) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetGateway

`func (o *RealUserEndpointTestResultRequestFilter) GetGateway() []string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *RealUserEndpointTestResultRequestFilter) GetGatewayOk() ([]string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *RealUserEndpointTestResultRequestFilter) SetGateway(v []string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *RealUserEndpointTestResultRequestFilter) HasGateway() bool`

HasGateway returns a boolean if a field has been set.


### GetProxyTarget

`func (o *RealUserEndpointTestResultRequestFilter) GetProxyTarget() []string`

GetProxyTarget returns the ProxyTarget field if non-nil, zero value otherwise.

### GetProxyTargetOk

`func (o *RealUserEndpointTestResultRequestFilter) GetProxyTargetOk() ([]string, bool)`

GetProxyTargetOk returns a tuple with the ProxyTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyTarget

`func (o *RealUserEndpointTestResultRequestFilter) SetProxyTarget(v []string)`

SetProxyTarget sets ProxyTarget field to given value.

### HasProxyTarget

`func (o *RealUserEndpointTestResultRequestFilter) HasProxyTarget() bool`

HasProxyTarget returns a boolean if a field has been set.


### GetVpnTarget

`func (o *RealUserEndpointTestResultRequestFilter) GetVpnTarget() []string`

GetVpnTarget returns the VpnTarget field if non-nil, zero value otherwise.

### GetVpnTargetOk

`func (o *RealUserEndpointTestResultRequestFilter) GetVpnTargetOk() ([]string, bool)`

GetVpnTargetOk returns a tuple with the VpnTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnTarget

`func (o *RealUserEndpointTestResultRequestFilter) SetVpnTarget(v []string)`

SetVpnTarget sets VpnTarget field to given value.

### HasVpnTarget

`func (o *RealUserEndpointTestResultRequestFilter) HasVpnTarget() bool`

HasVpnTarget returns a boolean if a field has been set.


### GetAgentId

`func (o *RealUserEndpointTestResultRequestFilter) GetAgentId() []string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *RealUserEndpointTestResultRequestFilter) GetAgentIdOk() ([]string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *RealUserEndpointTestResultRequestFilter) SetAgentId(v []string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *RealUserEndpointTestResultRequestFilter) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetNetworkId

`func (o *RealUserEndpointTestResultRequestFilter) GetNetworkId() []string`

GetNetworkId returns the NetworkId field if non-nil, zero value otherwise.

### GetNetworkIdOk

`func (o *RealUserEndpointTestResultRequestFilter) GetNetworkIdOk() ([]string, bool)`

GetNetworkIdOk returns a tuple with the NetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkId

`func (o *RealUserEndpointTestResultRequestFilter) SetNetworkId(v []string)`

SetNetworkId sets NetworkId field to given value.

### HasNetworkId

`func (o *RealUserEndpointTestResultRequestFilter) HasNetworkId() bool`

HasNetworkId returns a boolean if a field has been set.


### GetSsid

`func (o *RealUserEndpointTestResultRequestFilter) GetSsid() []string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *RealUserEndpointTestResultRequestFilter) GetSsidOk() ([]string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *RealUserEndpointTestResultRequestFilter) SetSsid(v []string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *RealUserEndpointTestResultRequestFilter) HasSsid() bool`

HasSsid returns a boolean if a field has been set.


### GetBssid

`func (o *RealUserEndpointTestResultRequestFilter) GetBssid() []string`

GetBssid returns the Bssid field if non-nil, zero value otherwise.

### GetBssidOk

`func (o *RealUserEndpointTestResultRequestFilter) GetBssidOk() ([]string, bool)`

GetBssidOk returns a tuple with the Bssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssid

`func (o *RealUserEndpointTestResultRequestFilter) SetBssid(v []string)`

SetBssid sets Bssid field to given value.

### HasBssid

`func (o *RealUserEndpointTestResultRequestFilter) HasBssid() bool`

HasBssid returns a boolean if a field has been set.


### GetNicModel

`func (o *RealUserEndpointTestResultRequestFilter) GetNicModel() []string`

GetNicModel returns the NicModel field if non-nil, zero value otherwise.

### GetNicModelOk

`func (o *RealUserEndpointTestResultRequestFilter) GetNicModelOk() ([]string, bool)`

GetNicModelOk returns a tuple with the NicModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicModel

`func (o *RealUserEndpointTestResultRequestFilter) SetNicModel(v []string)`

SetNicModel sets NicModel field to given value.

### HasNicModel

`func (o *RealUserEndpointTestResultRequestFilter) HasNicModel() bool`

HasNicModel returns a boolean if a field has been set.


### GetNicDriverVersion

`func (o *RealUserEndpointTestResultRequestFilter) GetNicDriverVersion() []string`

GetNicDriverVersion returns the NicDriverVersion field if non-nil, zero value otherwise.

### GetNicDriverVersionOk

`func (o *RealUserEndpointTestResultRequestFilter) GetNicDriverVersionOk() ([]string, bool)`

GetNicDriverVersionOk returns a tuple with the NicDriverVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicDriverVersion

`func (o *RealUserEndpointTestResultRequestFilter) SetNicDriverVersion(v []string)`

SetNicDriverVersion sets NicDriverVersion field to given value.

### HasNicDriverVersion

`func (o *RealUserEndpointTestResultRequestFilter) HasNicDriverVersion() bool`

HasNicDriverVersion returns a boolean if a field has been set.


### GetDestinationIp

`func (o *RealUserEndpointTestResultRequestFilter) GetDestinationIp() []string`

GetDestinationIp returns the DestinationIp field if non-nil, zero value otherwise.

### GetDestinationIpOk

`func (o *RealUserEndpointTestResultRequestFilter) GetDestinationIpOk() ([]string, bool)`

GetDestinationIpOk returns a tuple with the DestinationIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestinationIp

`func (o *RealUserEndpointTestResultRequestFilter) SetDestinationIp(v []string)`

SetDestinationIp sets DestinationIp field to given value.

### HasDestinationIp

`func (o *RealUserEndpointTestResultRequestFilter) HasDestinationIp() bool`

HasDestinationIp returns a boolean if a field has been set.


### GetDomain

`func (o *RealUserEndpointTestResultRequestFilter) GetDomain() []string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *RealUserEndpointTestResultRequestFilter) GetDomainOk() ([]string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *RealUserEndpointTestResultRequestFilter) SetDomain(v []string)`

SetDomain sets Domain field to given value.

### HasDomain

`func (o *RealUserEndpointTestResultRequestFilter) HasDomain() bool`

HasDomain returns a boolean if a field has been set.


### GetTrigger

`func (o *RealUserEndpointTestResultRequestFilter) GetTrigger() []Trigger`

GetTrigger returns the Trigger field if non-nil, zero value otherwise.

### GetTriggerOk

`func (o *RealUserEndpointTestResultRequestFilter) GetTriggerOk() ([]Trigger, bool)`

GetTriggerOk returns a tuple with the Trigger field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrigger

`func (o *RealUserEndpointTestResultRequestFilter) SetTrigger(v []Trigger)`

SetTrigger sets Trigger field to given value.

### HasTrigger

`func (o *RealUserEndpointTestResultRequestFilter) HasTrigger() bool`

HasTrigger returns a boolean if a field has been set.


### GetVisitedSite

`func (o *RealUserEndpointTestResultRequestFilter) GetVisitedSite() []string`

GetVisitedSite returns the VisitedSite field if non-nil, zero value otherwise.

### GetVisitedSiteOk

`func (o *RealUserEndpointTestResultRequestFilter) GetVisitedSiteOk() ([]string, bool)`

GetVisitedSiteOk returns a tuple with the VisitedSite field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSite

`func (o *RealUserEndpointTestResultRequestFilter) SetVisitedSite(v []string)`

SetVisitedSite sets VisitedSite field to given value.

### HasVisitedSite

`func (o *RealUserEndpointTestResultRequestFilter) HasVisitedSite() bool`

HasVisitedSite returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


