# NetworkInterface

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

## Methods

### NewNetworkInterface

`func NewNetworkInterface() *NetworkInterface`

NewNetworkInterface instantiates a new NetworkInterface object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkInterfaceWithDefaults

`func NewNetworkInterfaceWithDefaults() *NetworkInterface`

NewNetworkInterfaceWithDefaults instantiates a new NetworkInterface object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddress

`func (o *NetworkInterface) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *NetworkInterface) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *NetworkInterface) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *NetworkInterface) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetSubnetMask

`func (o *NetworkInterface) GetSubnetMask() string`

GetSubnetMask returns the SubnetMask field if non-nil, zero value otherwise.

### GetSubnetMaskOk

`func (o *NetworkInterface) GetSubnetMaskOk() (*string, bool)`

GetSubnetMaskOk returns a tuple with the SubnetMask field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubnetMask

`func (o *NetworkInterface) SetSubnetMask(v string)`

SetSubnetMask sets SubnetMask field to given value.

### HasSubnetMask

`func (o *NetworkInterface) HasSubnetMask() bool`

HasSubnetMask returns a boolean if a field has been set.


### GetPrefixLength

`func (o *NetworkInterface) GetPrefixLength() int32`

GetPrefixLength returns the PrefixLength field if non-nil, zero value otherwise.

### GetPrefixLengthOk

`func (o *NetworkInterface) GetPrefixLengthOk() (*int32, bool)`

GetPrefixLengthOk returns a tuple with the PrefixLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefixLength

`func (o *NetworkInterface) SetPrefixLength(v int32)`

SetPrefixLength sets PrefixLength field to given value.

### HasPrefixLength

`func (o *NetworkInterface) HasPrefixLength() bool`

HasPrefixLength returns a boolean if a field has been set.


### GetPublicIpAddress

`func (o *NetworkInterface) GetPublicIpAddress() string`

GetPublicIpAddress returns the PublicIpAddress field if non-nil, zero value otherwise.

### GetPublicIpAddressOk

`func (o *NetworkInterface) GetPublicIpAddressOk() (*string, bool)`

GetPublicIpAddressOk returns a tuple with the PublicIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddress

`func (o *NetworkInterface) SetPublicIpAddress(v string)`

SetPublicIpAddress sets PublicIpAddress field to given value.

### HasPublicIpAddress

`func (o *NetworkInterface) HasPublicIpAddress() bool`

HasPublicIpAddress returns a boolean if a field has been set.


### GetLocalPrefix

`func (o *NetworkInterface) GetLocalPrefix() string`

GetLocalPrefix returns the LocalPrefix field if non-nil, zero value otherwise.

### GetLocalPrefixOk

`func (o *NetworkInterface) GetLocalPrefixOk() (*string, bool)`

GetLocalPrefixOk returns a tuple with the LocalPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalPrefix

`func (o *NetworkInterface) SetLocalPrefix(v string)`

SetLocalPrefix sets LocalPrefix field to given value.

### HasLocalPrefix

`func (o *NetworkInterface) HasLocalPrefix() bool`

HasLocalPrefix returns a boolean if a field has been set.


### GetPublicIpRange

`func (o *NetworkInterface) GetPublicIpRange() string`

GetPublicIpRange returns the PublicIpRange field if non-nil, zero value otherwise.

### GetPublicIpRangeOk

`func (o *NetworkInterface) GetPublicIpRangeOk() (*string, bool)`

GetPublicIpRangeOk returns a tuple with the PublicIpRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpRange

`func (o *NetworkInterface) SetPublicIpRange(v string)`

SetPublicIpRange sets PublicIpRange field to given value.

### HasPublicIpRange

`func (o *NetworkInterface) HasPublicIpRange() bool`

HasPublicIpRange returns a boolean if a field has been set.


### GetDnsServers

`func (o *NetworkInterface) GetDnsServers() []string`

GetDnsServers returns the DnsServers field if non-nil, zero value otherwise.

### GetDnsServersOk

`func (o *NetworkInterface) GetDnsServersOk() ([]string, bool)`

GetDnsServersOk returns a tuple with the DnsServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServers

`func (o *NetworkInterface) SetDnsServers(v []string)`

SetDnsServers sets DnsServers field to given value.

### HasDnsServers

`func (o *NetworkInterface) HasDnsServers() bool`

HasDnsServers returns a boolean if a field has been set.


### GetHardwareType

`func (o *NetworkInterface) GetHardwareType() InterfaceHardwareType`

GetHardwareType returns the HardwareType field if non-nil, zero value otherwise.

### GetHardwareTypeOk

`func (o *NetworkInterface) GetHardwareTypeOk() (*InterfaceHardwareType, bool)`

GetHardwareTypeOk returns a tuple with the HardwareType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHardwareType

`func (o *NetworkInterface) SetHardwareType(v InterfaceHardwareType)`

SetHardwareType sets HardwareType field to given value.

### HasHardwareType

`func (o *NetworkInterface) HasHardwareType() bool`

HasHardwareType returns a boolean if a field has been set.


### GetInterfaceName

`func (o *NetworkInterface) GetInterfaceName() string`

GetInterfaceName returns the InterfaceName field if non-nil, zero value otherwise.

### GetInterfaceNameOk

`func (o *NetworkInterface) GetInterfaceNameOk() (*string, bool)`

GetInterfaceNameOk returns a tuple with the InterfaceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceName

`func (o *NetworkInterface) SetInterfaceName(v string)`

SetInterfaceName sets InterfaceName field to given value.

### HasInterfaceName

`func (o *NetworkInterface) HasInterfaceName() bool`

HasInterfaceName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


