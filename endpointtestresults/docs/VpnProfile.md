# VpnProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VpnClientAddresses** | Pointer to **[]string** | A list of private IP addresses assigned to the device by the VPN server. | [optional] [readonly] 
**VpnClientNetworkRange** | Pointer to **[]string** | A list of private networks assigned to the device by the VPN server. | [optional] [readonly] 
**VpnGatewayAddress** | Pointer to **string** | IP address of the VPN gateway. | [optional] [readonly] 
**VpnType** | Pointer to [**VpnType**](VpnType.md) |  | [optional] 

## Methods

### NewVpnProfile

`func NewVpnProfile() *VpnProfile`

NewVpnProfile instantiates a new VpnProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVpnProfileWithDefaults

`func NewVpnProfileWithDefaults() *VpnProfile`

NewVpnProfileWithDefaults instantiates a new VpnProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVpnClientAddresses

`func (o *VpnProfile) GetVpnClientAddresses() []string`

GetVpnClientAddresses returns the VpnClientAddresses field if non-nil, zero value otherwise.

### GetVpnClientAddressesOk

`func (o *VpnProfile) GetVpnClientAddressesOk() ([]string, bool)`

GetVpnClientAddressesOk returns a tuple with the VpnClientAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnClientAddresses

`func (o *VpnProfile) SetVpnClientAddresses(v []string)`

SetVpnClientAddresses sets VpnClientAddresses field to given value.

### HasVpnClientAddresses

`func (o *VpnProfile) HasVpnClientAddresses() bool`

HasVpnClientAddresses returns a boolean if a field has been set.


### GetVpnClientNetworkRange

`func (o *VpnProfile) GetVpnClientNetworkRange() []string`

GetVpnClientNetworkRange returns the VpnClientNetworkRange field if non-nil, zero value otherwise.

### GetVpnClientNetworkRangeOk

`func (o *VpnProfile) GetVpnClientNetworkRangeOk() ([]string, bool)`

GetVpnClientNetworkRangeOk returns a tuple with the VpnClientNetworkRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnClientNetworkRange

`func (o *VpnProfile) SetVpnClientNetworkRange(v []string)`

SetVpnClientNetworkRange sets VpnClientNetworkRange field to given value.

### HasVpnClientNetworkRange

`func (o *VpnProfile) HasVpnClientNetworkRange() bool`

HasVpnClientNetworkRange returns a boolean if a field has been set.


### GetVpnGatewayAddress

`func (o *VpnProfile) GetVpnGatewayAddress() string`

GetVpnGatewayAddress returns the VpnGatewayAddress field if non-nil, zero value otherwise.

### GetVpnGatewayAddressOk

`func (o *VpnProfile) GetVpnGatewayAddressOk() (*string, bool)`

GetVpnGatewayAddressOk returns a tuple with the VpnGatewayAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnGatewayAddress

`func (o *VpnProfile) SetVpnGatewayAddress(v string)`

SetVpnGatewayAddress sets VpnGatewayAddress field to given value.

### HasVpnGatewayAddress

`func (o *VpnProfile) HasVpnGatewayAddress() bool`

HasVpnGatewayAddress returns a boolean if a field has been set.


### GetVpnType

`func (o *VpnProfile) GetVpnType() VpnType`

GetVpnType returns the VpnType field if non-nil, zero value otherwise.

### GetVpnTypeOk

`func (o *VpnProfile) GetVpnTypeOk() (*VpnType, bool)`

GetVpnTypeOk returns a tuple with the VpnType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnType

`func (o *VpnProfile) SetVpnType(v VpnType)`

SetVpnType sets VpnType field to given value.

### HasVpnType

`func (o *VpnProfile) HasVpnType() bool`

HasVpnType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


