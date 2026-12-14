# InterfaceProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**InterfaceName** | Pointer to **string** |  | [optional] 
**AddressProfiles** | Pointer to [**[]AddressProfile**](AddressProfile.md) |  | [optional] 
**HardwareType** | Pointer to [**InterfaceHardwareType**](InterfaceHardwareType.md) |  | [optional] 
**EthernetProfile** | Pointer to [**EndpointAgentEthernetProfile**](EndpointAgentEthernetProfile.md) |  | [optional] 
**WirelessProfile** | Pointer to [**WirelessProfile**](WirelessProfile.md) |  | [optional] 

## Methods

### NewInterfaceProfile

`func NewInterfaceProfile() *InterfaceProfile`

NewInterfaceProfile instantiates a new InterfaceProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInterfaceProfileWithDefaults

`func NewInterfaceProfileWithDefaults() *InterfaceProfile`

NewInterfaceProfileWithDefaults instantiates a new InterfaceProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterfaceName

`func (o *InterfaceProfile) GetInterfaceName() string`

GetInterfaceName returns the InterfaceName field if non-nil, zero value otherwise.

### GetInterfaceNameOk

`func (o *InterfaceProfile) GetInterfaceNameOk() (*string, bool)`

GetInterfaceNameOk returns a tuple with the InterfaceName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceName

`func (o *InterfaceProfile) SetInterfaceName(v string)`

SetInterfaceName sets InterfaceName field to given value.

### HasInterfaceName

`func (o *InterfaceProfile) HasInterfaceName() bool`

HasInterfaceName returns a boolean if a field has been set.


### GetAddressProfiles

`func (o *InterfaceProfile) GetAddressProfiles() []AddressProfile`

GetAddressProfiles returns the AddressProfiles field if non-nil, zero value otherwise.

### GetAddressProfilesOk

`func (o *InterfaceProfile) GetAddressProfilesOk() ([]AddressProfile, bool)`

GetAddressProfilesOk returns a tuple with the AddressProfiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddressProfiles

`func (o *InterfaceProfile) SetAddressProfiles(v []AddressProfile)`

SetAddressProfiles sets AddressProfiles field to given value.

### HasAddressProfiles

`func (o *InterfaceProfile) HasAddressProfiles() bool`

HasAddressProfiles returns a boolean if a field has been set.


### GetHardwareType

`func (o *InterfaceProfile) GetHardwareType() InterfaceHardwareType`

GetHardwareType returns the HardwareType field if non-nil, zero value otherwise.

### GetHardwareTypeOk

`func (o *InterfaceProfile) GetHardwareTypeOk() (*InterfaceHardwareType, bool)`

GetHardwareTypeOk returns a tuple with the HardwareType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHardwareType

`func (o *InterfaceProfile) SetHardwareType(v InterfaceHardwareType)`

SetHardwareType sets HardwareType field to given value.

### HasHardwareType

`func (o *InterfaceProfile) HasHardwareType() bool`

HasHardwareType returns a boolean if a field has been set.


### GetEthernetProfile

`func (o *InterfaceProfile) GetEthernetProfile() EndpointAgentEthernetProfile`

GetEthernetProfile returns the EthernetProfile field if non-nil, zero value otherwise.

### GetEthernetProfileOk

`func (o *InterfaceProfile) GetEthernetProfileOk() (*EndpointAgentEthernetProfile, bool)`

GetEthernetProfileOk returns a tuple with the EthernetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEthernetProfile

`func (o *InterfaceProfile) SetEthernetProfile(v EndpointAgentEthernetProfile)`

SetEthernetProfile sets EthernetProfile field to given value.

### HasEthernetProfile

`func (o *InterfaceProfile) HasEthernetProfile() bool`

HasEthernetProfile returns a boolean if a field has been set.


### GetWirelessProfile

`func (o *InterfaceProfile) GetWirelessProfile() WirelessProfile`

GetWirelessProfile returns the WirelessProfile field if non-nil, zero value otherwise.

### GetWirelessProfileOk

`func (o *InterfaceProfile) GetWirelessProfileOk() (*WirelessProfile, bool)`

GetWirelessProfileOk returns a tuple with the WirelessProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWirelessProfile

`func (o *InterfaceProfile) SetWirelessProfile(v WirelessProfile)`

SetWirelessProfile sets WirelessProfile field to given value.

### HasWirelessProfile

`func (o *InterfaceProfile) HasWirelessProfile() bool`

HasWirelessProfile returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


