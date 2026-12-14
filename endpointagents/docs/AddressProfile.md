# AddressProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AddressType** | Pointer to [**AddressType**](AddressType.md) |  | [optional] 
**IpAddress** | Pointer to **string** | IP address of this interface in the network it&#39;s currently connected to. | [optional] 
**PrefixLength** | Pointer to **int32** | The number of bits representing the network part of the &#x60;ipAddress&#x60;. | [optional] 
**Gateway** | Pointer to **string** | The default gateway for this interface. | [optional] 
**RouterHardwareAddress** | Pointer to **string** | The router&#39;s MAC address resolved from an ARP request. | [optional] 

## Methods

### NewAddressProfile

`func NewAddressProfile() *AddressProfile`

NewAddressProfile instantiates a new AddressProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAddressProfileWithDefaults

`func NewAddressProfileWithDefaults() *AddressProfile`

NewAddressProfileWithDefaults instantiates a new AddressProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAddressType

`func (o *AddressProfile) GetAddressType() AddressType`

GetAddressType returns the AddressType field if non-nil, zero value otherwise.

### GetAddressTypeOk

`func (o *AddressProfile) GetAddressTypeOk() (*AddressType, bool)`

GetAddressTypeOk returns a tuple with the AddressType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressType

`func (o *AddressProfile) SetAddressType(v AddressType)`

SetAddressType sets AddressType field to given value.

### HasAddressType

`func (o *AddressProfile) HasAddressType() bool`

HasAddressType returns a boolean if a field has been set.


### GetIpAddress

`func (o *AddressProfile) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *AddressProfile) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *AddressProfile) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *AddressProfile) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetPrefixLength

`func (o *AddressProfile) GetPrefixLength() int32`

GetPrefixLength returns the PrefixLength field if non-nil, zero value otherwise.

### GetPrefixLengthOk

`func (o *AddressProfile) GetPrefixLengthOk() (*int32, bool)`

GetPrefixLengthOk returns a tuple with the PrefixLength field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefixLength

`func (o *AddressProfile) SetPrefixLength(v int32)`

SetPrefixLength sets PrefixLength field to given value.

### HasPrefixLength

`func (o *AddressProfile) HasPrefixLength() bool`

HasPrefixLength returns a boolean if a field has been set.


### GetGateway

`func (o *AddressProfile) GetGateway() string`

GetGateway returns the Gateway field if non-nil, zero value otherwise.

### GetGatewayOk

`func (o *AddressProfile) GetGatewayOk() (*string, bool)`

GetGatewayOk returns a tuple with the Gateway field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGateway

`func (o *AddressProfile) SetGateway(v string)`

SetGateway sets Gateway field to given value.

### HasGateway

`func (o *AddressProfile) HasGateway() bool`

HasGateway returns a boolean if a field has been set.


### GetRouterHardwareAddress

`func (o *AddressProfile) GetRouterHardwareAddress() string`

GetRouterHardwareAddress returns the RouterHardwareAddress field if non-nil, zero value otherwise.

### GetRouterHardwareAddressOk

`func (o *AddressProfile) GetRouterHardwareAddressOk() (*string, bool)`

GetRouterHardwareAddressOk returns a tuple with the RouterHardwareAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRouterHardwareAddress

`func (o *AddressProfile) SetRouterHardwareAddress(v string)`

SetRouterHardwareAddress sets RouterHardwareAddress field to given value.

### HasRouterHardwareAddress

`func (o *AddressProfile) HasRouterHardwareAddress() bool`

HasRouterHardwareAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


