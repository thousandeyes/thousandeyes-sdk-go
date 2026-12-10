# NetworkProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IpAddress** | Pointer to **string** | Network IP address. | [optional] [readonly] 
**SubnetMask** | Pointer to **string** | Network subnet mask - only for IPv4. | [optional] [readonly] 
**PrefixLength** | Pointer to **int32** | Number of bits in the network prefix, for IPv4 and IPv6. | [optional] [readonly] 
**PublicIpAddress** | Pointer to **string** | Network public IP address. | [optional] [readonly] 
**LocalPrefix** | Pointer to **string** | Network local prefix. | [optional] [readonly] 
**PublicIpRange** | Pointer to **string** | Network public IP range. | [optional] [readonly] 
**DnsServers** | Pointer to **[]string** | Network DNS servers. | [optional] [readonly] 
**HardwareType** | Pointer to [**InterfaceHardwareType**](InterfaceHardwareType.md) |  | [optional] 
**InterfaceName** | Pointer to **string** | Network interface name. | [optional] [readonly] 
**Error** | Pointer to **string** | Only present when there is an error | [optional] [readonly] 
**Gateway** | Pointer to **string** | Network gateway address. | [optional] [readonly] 
**WirelessProfile** | Pointer to [**NetworkWirelessProfile**](NetworkWirelessProfile.md) |  | [optional] 
**ProxyProfile** | Pointer to [**NetworkProxyProfile**](NetworkProxyProfile.md) |  | [optional] 
**EthernetProfile** | Pointer to [**EndpointTestEthernetProfile**](EndpointTestEthernetProfile.md) |  | [optional] 
**PreviousInterface** | Pointer to [**NetworkInterface**](NetworkInterface.md) |  | [optional] 

## Methods

### NewNetworkProfile

`func NewNetworkProfile() *NetworkProfile`

NewNetworkProfile instantiates a new NetworkProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkProfileWithDefaults

`func NewNetworkProfileWithDefaults() *NetworkProfile`

NewNetworkProfileWithDefaults instantiates a new NetworkProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddress

`func (o *NetworkProfile) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *NetworkProfile) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *NetworkProfile) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *NetworkProfile) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetSubnetMask

`func (o *NetworkProfile) GetSubnetMask() string`

GetSubnetMask returns the SubnetMask field if non-nil, zero value otherwise.

### GetSubnetMaskOk

`func (o *NetworkProfile) GetSubnetMaskOk() (*string, bool)`

GetSubnetMaskOk returns a tuple with the SubnetMask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubnetMask

`func (o *NetworkProfile) SetSubnetMask(v string)`

SetSubnetMask sets SubnetMask field to given value.

### HasSubnetMask

`func (o *NetworkProfile) HasSubnetMask() bool`

HasSubnetMask returns a boolean if a field has been set.


### GetPrefixLength

`func (o *NetworkProfile) GetPrefixLength() int32`

GetPrefixLength returns the PrefixLength field if non-nil, zero value otherwise.

### GetPrefixLengthOk

`func (o *NetworkProfile) GetPrefixLengthOk() (*int32, bool)`

GetPrefixLengthOk returns a tuple with the PrefixLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefixLength

`func (o *NetworkProfile) SetPrefixLength(v int32)`

SetPrefixLength sets PrefixLength field to given value.

### HasPrefixLength

`func (o *NetworkProfile) HasPrefixLength() bool`

HasPrefixLength returns a boolean if a field has been set.


### GetPublicIpAddress

`func (o *NetworkProfile) GetPublicIpAddress() string`

GetPublicIpAddress returns the PublicIpAddress field if non-nil, zero value otherwise.

### GetPublicIpAddressOk

`func (o *NetworkProfile) GetPublicIpAddressOk() (*string, bool)`

GetPublicIpAddressOk returns a tuple with the PublicIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddress

`func (o *NetworkProfile) SetPublicIpAddress(v string)`

SetPublicIpAddress sets PublicIpAddress field to given value.

### HasPublicIpAddress

`func (o *NetworkProfile) HasPublicIpAddress() bool`

HasPublicIpAddress returns a boolean if a field has been set.


### GetLocalPrefix

`func (o *NetworkProfile) GetLocalPrefix() string`

GetLocalPrefix returns the LocalPrefix field if non-nil, zero value otherwise.

### GetLocalPrefixOk

`func (o *NetworkProfile) GetLocalPrefixOk() (*string, bool)`

GetLocalPrefixOk returns a tuple with the LocalPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalPrefix

`func (o *NetworkProfile) SetLocalPrefix(v string)`

SetLocalPrefix sets LocalPrefix field to given value.

### HasLocalPrefix

`func (o *NetworkProfile) HasLocalPrefix() bool`

HasLocalPrefix returns a boolean if a field has been set.


### GetPublicIpRange

`func (o *NetworkProfile) GetPublicIpRange() string`

GetPublicIpRange returns the PublicIpRange field if non-nil, zero value otherwise.

### GetPublicIpRangeOk

`func (o *NetworkProfile) GetPublicIpRangeOk() (*string, bool)`

GetPublicIpRangeOk returns a tuple with the PublicIpRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpRange

`func (o *NetworkProfile) SetPublicIpRange(v string)`

SetPublicIpRange sets PublicIpRange field to given value.

### HasPublicIpRange

`func (o *NetworkProfile) HasPublicIpRange() bool`

HasPublicIpRange returns a boolean if a field has been set.


### GetDnsServers

`func (o *NetworkProfile) GetDnsServers() []string`

GetDnsServers returns the DnsServers field if non-nil, zero value otherwise.

### GetDnsServersOk

`func (o *NetworkProfile) GetDnsServersOk() ([]string, bool)`

GetDnsServersOk returns a tuple with the DnsServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServers

`func (o *NetworkProfile) SetDnsServers(v []string)`

SetDnsServers sets DnsServers field to given value.

### HasDnsServers

`func (o *NetworkProfile) HasDnsServers() bool`

HasDnsServers returns a boolean if a field has been set.


### GetHardwareType

`func (o *NetworkProfile) GetHardwareType() InterfaceHardwareType`

GetHardwareType returns the HardwareType field if non-nil, zero value otherwise.

### GetHardwareTypeOk

`func (o *NetworkProfile) GetHardwareTypeOk() (*InterfaceHardwareType, bool)`

GetHardwareTypeOk returns a tuple with the HardwareType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHardwareType

`func (o *NetworkProfile) SetHardwareType(v InterfaceHardwareType)`

SetHardwareType sets HardwareType field to given value.

### HasHardwareType

`func (o *NetworkProfile) HasHardwareType() bool`

HasHardwareType returns a boolean if a field has been set.


### GetInterfaceName

`func (o *NetworkProfile) GetInterfaceName() string`

GetInterfaceName returns the InterfaceName field if non-nil, zero value otherwise.

### GetInterfaceNameOk

`func (o *NetworkProfile) GetInterfaceNameOk() (*string, bool)`

GetInterfaceNameOk returns a tuple with the InterfaceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceName

`func (o *NetworkProfile) SetInterfaceName(v string)`

SetInterfaceName sets InterfaceName field to given value.

### HasInterfaceName

`func (o *NetworkProfile) HasInterfaceName() bool`

HasInterfaceName returns a boolean if a field has been set.


### GetError

`func (o *NetworkProfile) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *NetworkProfile) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *NetworkProfile) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *NetworkProfile) HasError() bool`

HasError returns a boolean if a field has been set.


### GetGateway

`func (o *NetworkProfile) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *NetworkProfile) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *NetworkProfile) SetGateway(v string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *NetworkProfile) HasGateway() bool`

HasGateway returns a boolean if a field has been set.


### GetWirelessProfile

`func (o *NetworkProfile) GetWirelessProfile() NetworkWirelessProfile`

GetWirelessProfile returns the WirelessProfile field if non-nil, zero value otherwise.

### GetWirelessProfileOk

`func (o *NetworkProfile) GetWirelessProfileOk() (*NetworkWirelessProfile, bool)`

GetWirelessProfileOk returns a tuple with the WirelessProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessProfile

`func (o *NetworkProfile) SetWirelessProfile(v NetworkWirelessProfile)`

SetWirelessProfile sets WirelessProfile field to given value.

### HasWirelessProfile

`func (o *NetworkProfile) HasWirelessProfile() bool`

HasWirelessProfile returns a boolean if a field has been set.


### GetProxyProfile

`func (o *NetworkProfile) GetProxyProfile() NetworkProxyProfile`

GetProxyProfile returns the ProxyProfile field if non-nil, zero value otherwise.

### GetProxyProfileOk

`func (o *NetworkProfile) GetProxyProfileOk() (*NetworkProxyProfile, bool)`

GetProxyProfileOk returns a tuple with the ProxyProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProxyProfile

`func (o *NetworkProfile) SetProxyProfile(v NetworkProxyProfile)`

SetProxyProfile sets ProxyProfile field to given value.

### HasProxyProfile

`func (o *NetworkProfile) HasProxyProfile() bool`

HasProxyProfile returns a boolean if a field has been set.


### GetEthernetProfile

`func (o *NetworkProfile) GetEthernetProfile() EndpointTestEthernetProfile`

GetEthernetProfile returns the EthernetProfile field if non-nil, zero value otherwise.

### GetEthernetProfileOk

`func (o *NetworkProfile) GetEthernetProfileOk() (*EndpointTestEthernetProfile, bool)`

GetEthernetProfileOk returns a tuple with the EthernetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEthernetProfile

`func (o *NetworkProfile) SetEthernetProfile(v EndpointTestEthernetProfile)`

SetEthernetProfile sets EthernetProfile field to given value.

### HasEthernetProfile

`func (o *NetworkProfile) HasEthernetProfile() bool`

HasEthernetProfile returns a boolean if a field has been set.


### GetPreviousInterface

`func (o *NetworkProfile) GetPreviousInterface() NetworkInterface`

GetPreviousInterface returns the PreviousInterface field if non-nil, zero value otherwise.

### GetPreviousInterfaceOk

`func (o *NetworkProfile) GetPreviousInterfaceOk() (*NetworkInterface, bool)`

GetPreviousInterfaceOk returns a tuple with the PreviousInterface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousInterface

`func (o *NetworkProfile) SetPreviousInterface(v NetworkInterface)`

SetPreviousInterface sets PreviousInterface field to given value.

### HasPreviousInterface

`func (o *NetworkProfile) HasPreviousInterface() bool`

HasPreviousInterface returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


