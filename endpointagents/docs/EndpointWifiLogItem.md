# EndpointWifiLogItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LogItemType** | Pointer to [**EndpointWifiLogItemType**](EndpointWifiLogItemType.md) |  | [optional] 
**Ssid** | Pointer to **NullableString** | Wireless network SSID. | [optional] [readonly] 
**Bssid** | Pointer to **NullableString** | Wireless access point BSSID. | [optional] [readonly] 
**BssidFrom** | Pointer to **NullableString** | Previous wireless access point BSSID. | [optional] [readonly] 
**Channel** | Pointer to **NullableString** | Wireless channel. | [optional] [readonly] 
**ChannelFrom** | Pointer to **NullableString** | Previous wireless channel. | [optional] [readonly] 
**PhysicalMode** | Pointer to **NullableString** | Wireless physical mode. | [optional] [readonly] 
**PhysicalModeFrom** | Pointer to **NullableString** | Previous wireless physical mode. | [optional] [readonly] 
**Failure** | Pointer to [**NullableEndpointWirelessConnectionFailure**](EndpointWirelessConnectionFailure.md) |  | [optional] 

## Methods

### NewEndpointWifiLogItem

`func NewEndpointWifiLogItem() *EndpointWifiLogItem`

NewEndpointWifiLogItem instantiates a new EndpointWifiLogItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointWifiLogItemWithDefaults

`func NewEndpointWifiLogItemWithDefaults() *EndpointWifiLogItem`

NewEndpointWifiLogItemWithDefaults instantiates a new EndpointWifiLogItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLogItemType

`func (o *EndpointWifiLogItem) GetLogItemType() EndpointWifiLogItemType`

GetLogItemType returns the LogItemType field if non-nil, zero value otherwise.

### GetLogItemTypeOk

`func (o *EndpointWifiLogItem) GetLogItemTypeOk() (*EndpointWifiLogItemType, bool)`

GetLogItemTypeOk returns a tuple with the LogItemType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogItemType

`func (o *EndpointWifiLogItem) SetLogItemType(v EndpointWifiLogItemType)`

SetLogItemType sets LogItemType field to given value.

### HasLogItemType

`func (o *EndpointWifiLogItem) HasLogItemType() bool`

HasLogItemType returns a boolean if a field has been set.


### GetSsid

`func (o *EndpointWifiLogItem) GetSsid() string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *EndpointWifiLogItem) GetSsidOk() (*string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *EndpointWifiLogItem) SetSsid(v string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *EndpointWifiLogItem) HasSsid() bool`

HasSsid returns a boolean if a field has been set.

### SetSsidNil

`func (o *EndpointWifiLogItem) SetSsidNil()`

SetSsidNil sets the value for Ssid to be an explicit nil

### UnsetSsid

`func (o *EndpointWifiLogItem) UnsetSsid()`

UnsetSsid ensures that no value is present for Ssid, not even an explicit nil

### GetBssid

`func (o *EndpointWifiLogItem) GetBssid() string`

GetBssid returns the Bssid field if non-nil, zero value otherwise.

### GetBssidOk

`func (o *EndpointWifiLogItem) GetBssidOk() (*string, bool)`

GetBssidOk returns a tuple with the Bssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssid

`func (o *EndpointWifiLogItem) SetBssid(v string)`

SetBssid sets Bssid field to given value.

### HasBssid

`func (o *EndpointWifiLogItem) HasBssid() bool`

HasBssid returns a boolean if a field has been set.

### SetBssidNil

`func (o *EndpointWifiLogItem) SetBssidNil()`

SetBssidNil sets the value for Bssid to be an explicit nil

### UnsetBssid

`func (o *EndpointWifiLogItem) UnsetBssid()`

UnsetBssid ensures that no value is present for Bssid, not even an explicit nil

### GetBssidFrom

`func (o *EndpointWifiLogItem) GetBssidFrom() string`

GetBssidFrom returns the BssidFrom field if non-nil, zero value otherwise.

### GetBssidFromOk

`func (o *EndpointWifiLogItem) GetBssidFromOk() (*string, bool)`

GetBssidFromOk returns a tuple with the BssidFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssidFrom

`func (o *EndpointWifiLogItem) SetBssidFrom(v string)`

SetBssidFrom sets BssidFrom field to given value.

### HasBssidFrom

`func (o *EndpointWifiLogItem) HasBssidFrom() bool`

HasBssidFrom returns a boolean if a field has been set.

### SetBssidFromNil

`func (o *EndpointWifiLogItem) SetBssidFromNil()`

SetBssidFromNil sets the value for BssidFrom to be an explicit nil

### UnsetBssidFrom

`func (o *EndpointWifiLogItem) UnsetBssidFrom()`

UnsetBssidFrom ensures that no value is present for BssidFrom, not even an explicit nil

### GetChannel

`func (o *EndpointWifiLogItem) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *EndpointWifiLogItem) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *EndpointWifiLogItem) SetChannel(v string)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *EndpointWifiLogItem) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### SetChannelNil

`func (o *EndpointWifiLogItem) SetChannelNil()`

SetChannelNil sets the value for Channel to be an explicit nil

### UnsetChannel

`func (o *EndpointWifiLogItem) UnsetChannel()`

UnsetChannel ensures that no value is present for Channel, not even an explicit nil

### GetChannelFrom

`func (o *EndpointWifiLogItem) GetChannelFrom() string`

GetChannelFrom returns the ChannelFrom field if non-nil, zero value otherwise.

### GetChannelFromOk

`func (o *EndpointWifiLogItem) GetChannelFromOk() (*string, bool)`

GetChannelFromOk returns a tuple with the ChannelFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelFrom

`func (o *EndpointWifiLogItem) SetChannelFrom(v string)`

SetChannelFrom sets ChannelFrom field to given value.

### HasChannelFrom

`func (o *EndpointWifiLogItem) HasChannelFrom() bool`

HasChannelFrom returns a boolean if a field has been set.

### SetChannelFromNil

`func (o *EndpointWifiLogItem) SetChannelFromNil()`

SetChannelFromNil sets the value for ChannelFrom to be an explicit nil

### UnsetChannelFrom

`func (o *EndpointWifiLogItem) UnsetChannelFrom()`

UnsetChannelFrom ensures that no value is present for ChannelFrom, not even an explicit nil

### GetPhysicalMode

`func (o *EndpointWifiLogItem) GetPhysicalMode() string`

GetPhysicalMode returns the PhysicalMode field if non-nil, zero value otherwise.

### GetPhysicalModeOk

`func (o *EndpointWifiLogItem) GetPhysicalModeOk() (*string, bool)`

GetPhysicalModeOk returns a tuple with the PhysicalMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalMode

`func (o *EndpointWifiLogItem) SetPhysicalMode(v string)`

SetPhysicalMode sets PhysicalMode field to given value.

### HasPhysicalMode

`func (o *EndpointWifiLogItem) HasPhysicalMode() bool`

HasPhysicalMode returns a boolean if a field has been set.

### SetPhysicalModeNil

`func (o *EndpointWifiLogItem) SetPhysicalModeNil()`

SetPhysicalModeNil sets the value for PhysicalMode to be an explicit nil

### UnsetPhysicalMode

`func (o *EndpointWifiLogItem) UnsetPhysicalMode()`

UnsetPhysicalMode ensures that no value is present for PhysicalMode, not even an explicit nil

### GetPhysicalModeFrom

`func (o *EndpointWifiLogItem) GetPhysicalModeFrom() string`

GetPhysicalModeFrom returns the PhysicalModeFrom field if non-nil, zero value otherwise.

### GetPhysicalModeFromOk

`func (o *EndpointWifiLogItem) GetPhysicalModeFromOk() (*string, bool)`

GetPhysicalModeFromOk returns a tuple with the PhysicalModeFrom field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalModeFrom

`func (o *EndpointWifiLogItem) SetPhysicalModeFrom(v string)`

SetPhysicalModeFrom sets PhysicalModeFrom field to given value.

### HasPhysicalModeFrom

`func (o *EndpointWifiLogItem) HasPhysicalModeFrom() bool`

HasPhysicalModeFrom returns a boolean if a field has been set.

### SetPhysicalModeFromNil

`func (o *EndpointWifiLogItem) SetPhysicalModeFromNil()`

SetPhysicalModeFromNil sets the value for PhysicalModeFrom to be an explicit nil

### UnsetPhysicalModeFrom

`func (o *EndpointWifiLogItem) UnsetPhysicalModeFrom()`

UnsetPhysicalModeFrom ensures that no value is present for PhysicalModeFrom, not even an explicit nil

### GetFailure

`func (o *EndpointWifiLogItem) GetFailure() EndpointWirelessConnectionFailure`

GetFailure returns the Failure field if non-nil, zero value otherwise.

### GetFailureOk

`func (o *EndpointWifiLogItem) GetFailureOk() (*EndpointWirelessConnectionFailure, bool)`

GetFailureOk returns a tuple with the Failure field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFailure

`func (o *EndpointWifiLogItem) SetFailure(v EndpointWirelessConnectionFailure)`

SetFailure sets Failure field to given value.

### HasFailure

`func (o *EndpointWifiLogItem) HasFailure() bool`

HasFailure returns a boolean if a field has been set.

### SetFailureNil

`func (o *EndpointWifiLogItem) SetFailureNil()`

SetFailureNil sets the value for Failure to be an explicit nil

### UnsetFailure

`func (o *EndpointWifiLogItem) UnsetFailure()`

UnsetFailure ensures that no value is present for Failure, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


