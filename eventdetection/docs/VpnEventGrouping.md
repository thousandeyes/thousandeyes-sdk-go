# VpnEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VpnType** | Pointer to **string** | VPN type (for vpn events). | [optional] [readonly] 
**VpnServerIpAddress** | Pointer to **string** | VPN server IP address (for vpn events). | [optional] [readonly] 

## Methods

### NewVpnEventGrouping

`func NewVpnEventGrouping() *VpnEventGrouping`

NewVpnEventGrouping instantiates a new VpnEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVpnEventGroupingWithDefaults

`func NewVpnEventGroupingWithDefaults() *VpnEventGrouping`

NewVpnEventGroupingWithDefaults instantiates a new VpnEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVpnType

`func (o *VpnEventGrouping) GetVpnType() string`

GetVpnType returns the VpnType field if non-nil, zero value otherwise.

### GetVpnTypeOk

`func (o *VpnEventGrouping) GetVpnTypeOk() (*string, bool)`

GetVpnTypeOk returns a tuple with the VpnType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnType

`func (o *VpnEventGrouping) SetVpnType(v string)`

SetVpnType sets VpnType field to given value.

### HasVpnType

`func (o *VpnEventGrouping) HasVpnType() bool`

HasVpnType returns a boolean if a field has been set.


### GetVpnServerIpAddress

`func (o *VpnEventGrouping) GetVpnServerIpAddress() string`

GetVpnServerIpAddress returns the VpnServerIpAddress field if non-nil, zero value otherwise.

### GetVpnServerIpAddressOk

`func (o *VpnEventGrouping) GetVpnServerIpAddressOk() (*string, bool)`

GetVpnServerIpAddressOk returns a tuple with the VpnServerIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnServerIpAddress

`func (o *VpnEventGrouping) SetVpnServerIpAddress(v string)`

SetVpnServerIpAddress sets VpnServerIpAddress field to given value.

### HasVpnServerIpAddress

`func (o *VpnEventGrouping) HasVpnServerIpAddress() bool`

HasVpnServerIpAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


