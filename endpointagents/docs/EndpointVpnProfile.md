# EndpointVpnProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InterfaceName** | Pointer to **string** | Interface name associated with &#x60;interfaceProfile&#x60;. | [optional] 
**VpnType** | Pointer to [**VpnType**](VpnType.md) |  | [optional] 
**VpnGatewayAddress** | Pointer to **string** | IP address of the VPN gateway. | [optional] 
**VpnClientAddresses** | **[]string** | List of private IP addresses assigned to the device, by the VPN server. | 
**VpnClientNetworkRange** | **[]string** | List of private networks assigned to the device, by the VPN server. | 

## Methods

### NewEndpointVpnProfile

`func NewEndpointVpnProfile(vpnClientAddresses []string, vpnClientNetworkRange []string) *EndpointVpnProfile`

NewEndpointVpnProfile instantiates a new EndpointVpnProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointVpnProfileWithDefaults

`func NewEndpointVpnProfileWithDefaults() *EndpointVpnProfile`

NewEndpointVpnProfileWithDefaults instantiates a new EndpointVpnProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterfaceName

`func (o *EndpointVpnProfile) GetInterfaceName() string`

GetInterfaceName returns the InterfaceName field if non-nil, zero value otherwise.

### GetInterfaceNameOk

`func (o *EndpointVpnProfile) GetInterfaceNameOk() (*string, bool)`

GetInterfaceNameOk returns a tuple with the InterfaceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceName

`func (o *EndpointVpnProfile) SetInterfaceName(v string)`

SetInterfaceName sets InterfaceName field to given value.

### HasInterfaceName

`func (o *EndpointVpnProfile) HasInterfaceName() bool`

HasInterfaceName returns a boolean if a field has been set.


### GetVpnType

`func (o *EndpointVpnProfile) GetVpnType() VpnType`

GetVpnType returns the VpnType field if non-nil, zero value otherwise.

### GetVpnTypeOk

`func (o *EndpointVpnProfile) GetVpnTypeOk() (*VpnType, bool)`

GetVpnTypeOk returns a tuple with the VpnType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnType

`func (o *EndpointVpnProfile) SetVpnType(v VpnType)`

SetVpnType sets VpnType field to given value.

### HasVpnType

`func (o *EndpointVpnProfile) HasVpnType() bool`

HasVpnType returns a boolean if a field has been set.


### GetVpnGatewayAddress

`func (o *EndpointVpnProfile) GetVpnGatewayAddress() string`

GetVpnGatewayAddress returns the VpnGatewayAddress field if non-nil, zero value otherwise.

### GetVpnGatewayAddressOk

`func (o *EndpointVpnProfile) GetVpnGatewayAddressOk() (*string, bool)`

GetVpnGatewayAddressOk returns a tuple with the VpnGatewayAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnGatewayAddress

`func (o *EndpointVpnProfile) SetVpnGatewayAddress(v string)`

SetVpnGatewayAddress sets VpnGatewayAddress field to given value.

### HasVpnGatewayAddress

`func (o *EndpointVpnProfile) HasVpnGatewayAddress() bool`

HasVpnGatewayAddress returns a boolean if a field has been set.


### GetVpnClientAddresses

`func (o *EndpointVpnProfile) GetVpnClientAddresses() []string`

GetVpnClientAddresses returns the VpnClientAddresses field if non-nil, zero value otherwise.

### GetVpnClientAddressesOk

`func (o *EndpointVpnProfile) GetVpnClientAddressesOk() ([]string, bool)`

GetVpnClientAddressesOk returns a tuple with the VpnClientAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnClientAddresses

`func (o *EndpointVpnProfile) SetVpnClientAddresses(v []string)`

SetVpnClientAddresses sets VpnClientAddresses field to given value.


### GetVpnClientNetworkRange

`func (o *EndpointVpnProfile) GetVpnClientNetworkRange() []string`

GetVpnClientNetworkRange returns the VpnClientNetworkRange field if non-nil, zero value otherwise.

### GetVpnClientNetworkRangeOk

`func (o *EndpointVpnProfile) GetVpnClientNetworkRangeOk() ([]string, bool)`

GetVpnClientNetworkRangeOk returns a tuple with the VpnClientNetworkRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnClientNetworkRange

`func (o *EndpointVpnProfile) SetVpnClientNetworkRange(v []string)`

SetVpnClientNetworkRange sets VpnClientNetworkRange field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


