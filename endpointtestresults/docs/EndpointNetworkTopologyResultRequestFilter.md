# EndpointNetworkTopologyResultRequestFilter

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
**Type** | Pointer to [**[]NetworkTopologyType**](NetworkTopologyType.md) | Web site base domain visited during the session. | [optional] 

## Methods

### NewEndpointNetworkTopologyResultRequestFilter

`func NewEndpointNetworkTopologyResultRequestFilter() *EndpointNetworkTopologyResultRequestFilter`

NewEndpointNetworkTopologyResultRequestFilter instantiates a new EndpointNetworkTopologyResultRequestFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointNetworkTopologyResultRequestFilterWithDefaults

`func NewEndpointNetworkTopologyResultRequestFilterWithDefaults() *EndpointNetworkTopologyResultRequestFilter`

NewEndpointNetworkTopologyResultRequestFilterWithDefaults instantiates a new EndpointNetworkTopologyResultRequestFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *EndpointNetworkTopologyResultRequestFilter) GetLocation() []string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetLocationOk() ([]string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *EndpointNetworkTopologyResultRequestFilter) SetLocation(v []string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *EndpointNetworkTopologyResultRequestFilter) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetConnection

`func (o *EndpointNetworkTopologyResultRequestFilter) GetConnection() []InterfaceHardwareType`

GetConnection returns the Connection field if non-nil, zero value otherwise.

### GetConnectionOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetConnectionOk() ([]InterfaceHardwareType, bool)`

GetConnectionOk returns a tuple with the Connection field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnection

`func (o *EndpointNetworkTopologyResultRequestFilter) SetConnection(v []InterfaceHardwareType)`

SetConnection sets Connection field to given value.

### HasConnection

`func (o *EndpointNetworkTopologyResultRequestFilter) HasConnection() bool`

HasConnection returns a boolean if a field has been set.


### GetPlatform

`func (o *EndpointNetworkTopologyResultRequestFilter) GetPlatform() []Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetPlatformOk() ([]Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *EndpointNetworkTopologyResultRequestFilter) SetPlatform(v []Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *EndpointNetworkTopologyResultRequestFilter) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetGateway

`func (o *EndpointNetworkTopologyResultRequestFilter) GetGateway() []string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetGatewayOk() ([]string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *EndpointNetworkTopologyResultRequestFilter) SetGateway(v []string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *EndpointNetworkTopologyResultRequestFilter) HasGateway() bool`

HasGateway returns a boolean if a field has been set.


### GetProxyTarget

`func (o *EndpointNetworkTopologyResultRequestFilter) GetProxyTarget() []string`

GetProxyTarget returns the ProxyTarget field if non-nil, zero value otherwise.

### GetProxyTargetOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetProxyTargetOk() ([]string, bool)`

GetProxyTargetOk returns a tuple with the ProxyTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyTarget

`func (o *EndpointNetworkTopologyResultRequestFilter) SetProxyTarget(v []string)`

SetProxyTarget sets ProxyTarget field to given value.

### HasProxyTarget

`func (o *EndpointNetworkTopologyResultRequestFilter) HasProxyTarget() bool`

HasProxyTarget returns a boolean if a field has been set.


### GetVpnTarget

`func (o *EndpointNetworkTopologyResultRequestFilter) GetVpnTarget() []string`

GetVpnTarget returns the VpnTarget field if non-nil, zero value otherwise.

### GetVpnTargetOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetVpnTargetOk() ([]string, bool)`

GetVpnTargetOk returns a tuple with the VpnTarget field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnTarget

`func (o *EndpointNetworkTopologyResultRequestFilter) SetVpnTarget(v []string)`

SetVpnTarget sets VpnTarget field to given value.

### HasVpnTarget

`func (o *EndpointNetworkTopologyResultRequestFilter) HasVpnTarget() bool`

HasVpnTarget returns a boolean if a field has been set.


### GetAgentId

`func (o *EndpointNetworkTopologyResultRequestFilter) GetAgentId() []string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetAgentIdOk() ([]string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EndpointNetworkTopologyResultRequestFilter) SetAgentId(v []string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *EndpointNetworkTopologyResultRequestFilter) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetNetworkId

`func (o *EndpointNetworkTopologyResultRequestFilter) GetNetworkId() []string`

GetNetworkId returns the NetworkId field if non-nil, zero value otherwise.

### GetNetworkIdOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetNetworkIdOk() ([]string, bool)`

GetNetworkIdOk returns a tuple with the NetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkId

`func (o *EndpointNetworkTopologyResultRequestFilter) SetNetworkId(v []string)`

SetNetworkId sets NetworkId field to given value.

### HasNetworkId

`func (o *EndpointNetworkTopologyResultRequestFilter) HasNetworkId() bool`

HasNetworkId returns a boolean if a field has been set.


### GetSsid

`func (o *EndpointNetworkTopologyResultRequestFilter) GetSsid() []string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetSsidOk() ([]string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *EndpointNetworkTopologyResultRequestFilter) SetSsid(v []string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *EndpointNetworkTopologyResultRequestFilter) HasSsid() bool`

HasSsid returns a boolean if a field has been set.


### GetBssid

`func (o *EndpointNetworkTopologyResultRequestFilter) GetBssid() []string`

GetBssid returns the Bssid field if non-nil, zero value otherwise.

### GetBssidOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetBssidOk() ([]string, bool)`

GetBssidOk returns a tuple with the Bssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssid

`func (o *EndpointNetworkTopologyResultRequestFilter) SetBssid(v []string)`

SetBssid sets Bssid field to given value.

### HasBssid

`func (o *EndpointNetworkTopologyResultRequestFilter) HasBssid() bool`

HasBssid returns a boolean if a field has been set.


### GetNicModel

`func (o *EndpointNetworkTopologyResultRequestFilter) GetNicModel() []string`

GetNicModel returns the NicModel field if non-nil, zero value otherwise.

### GetNicModelOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetNicModelOk() ([]string, bool)`

GetNicModelOk returns a tuple with the NicModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicModel

`func (o *EndpointNetworkTopologyResultRequestFilter) SetNicModel(v []string)`

SetNicModel sets NicModel field to given value.

### HasNicModel

`func (o *EndpointNetworkTopologyResultRequestFilter) HasNicModel() bool`

HasNicModel returns a boolean if a field has been set.


### GetNicDriverVersion

`func (o *EndpointNetworkTopologyResultRequestFilter) GetNicDriverVersion() []string`

GetNicDriverVersion returns the NicDriverVersion field if non-nil, zero value otherwise.

### GetNicDriverVersionOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetNicDriverVersionOk() ([]string, bool)`

GetNicDriverVersionOk returns a tuple with the NicDriverVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicDriverVersion

`func (o *EndpointNetworkTopologyResultRequestFilter) SetNicDriverVersion(v []string)`

SetNicDriverVersion sets NicDriverVersion field to given value.

### HasNicDriverVersion

`func (o *EndpointNetworkTopologyResultRequestFilter) HasNicDriverVersion() bool`

HasNicDriverVersion returns a boolean if a field has been set.


### GetType

`func (o *EndpointNetworkTopologyResultRequestFilter) GetType() []NetworkTopologyType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointNetworkTopologyResultRequestFilter) GetTypeOk() ([]NetworkTopologyType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointNetworkTopologyResultRequestFilter) SetType(v []NetworkTopologyType)`

SetType sets Type field to given value.

### HasType

`func (o *EndpointNetworkTopologyResultRequestFilter) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


