# EndpointVpnLogItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LogItemType** | Pointer to [**EndpointVpnLogItemType**](EndpointVpnLogItemType.md) |  | [optional] 
**VpnType** | Pointer to [**EndpointVpnType**](EndpointVpnType.md) |  | [optional] 
**VpnServerName** | Pointer to **NullableString** | VPN server name. | [optional] [readonly] 
**VpnServerAddress** | Pointer to **NullableString** | VPN server address. | [optional] [readonly] 

## Methods

### NewEndpointVpnLogItem

`func NewEndpointVpnLogItem() *EndpointVpnLogItem`

NewEndpointVpnLogItem instantiates a new EndpointVpnLogItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointVpnLogItemWithDefaults

`func NewEndpointVpnLogItemWithDefaults() *EndpointVpnLogItem`

NewEndpointVpnLogItemWithDefaults instantiates a new EndpointVpnLogItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLogItemType

`func (o *EndpointVpnLogItem) GetLogItemType() EndpointVpnLogItemType`

GetLogItemType returns the LogItemType field if non-nil, zero value otherwise.

### GetLogItemTypeOk

`func (o *EndpointVpnLogItem) GetLogItemTypeOk() (*EndpointVpnLogItemType, bool)`

GetLogItemTypeOk returns a tuple with the LogItemType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLogItemType

`func (o *EndpointVpnLogItem) SetLogItemType(v EndpointVpnLogItemType)`

SetLogItemType sets LogItemType field to given value.

### HasLogItemType

`func (o *EndpointVpnLogItem) HasLogItemType() bool`

HasLogItemType returns a boolean if a field has been set.


### GetVpnType

`func (o *EndpointVpnLogItem) GetVpnType() EndpointVpnType`

GetVpnType returns the VpnType field if non-nil, zero value otherwise.

### GetVpnTypeOk

`func (o *EndpointVpnLogItem) GetVpnTypeOk() (*EndpointVpnType, bool)`

GetVpnTypeOk returns a tuple with the VpnType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnType

`func (o *EndpointVpnLogItem) SetVpnType(v EndpointVpnType)`

SetVpnType sets VpnType field to given value.

### HasVpnType

`func (o *EndpointVpnLogItem) HasVpnType() bool`

HasVpnType returns a boolean if a field has been set.


### GetVpnServerName

`func (o *EndpointVpnLogItem) GetVpnServerName() string`

GetVpnServerName returns the VpnServerName field if non-nil, zero value otherwise.

### GetVpnServerNameOk

`func (o *EndpointVpnLogItem) GetVpnServerNameOk() (*string, bool)`

GetVpnServerNameOk returns a tuple with the VpnServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnServerName

`func (o *EndpointVpnLogItem) SetVpnServerName(v string)`

SetVpnServerName sets VpnServerName field to given value.

### HasVpnServerName

`func (o *EndpointVpnLogItem) HasVpnServerName() bool`

HasVpnServerName returns a boolean if a field has been set.

### SetVpnServerNameNil

`func (o *EndpointVpnLogItem) SetVpnServerNameNil()`

SetVpnServerNameNil sets the value for VpnServerName to be an explicit nil

### UnsetVpnServerName

`func (o *EndpointVpnLogItem) UnsetVpnServerName()`

UnsetVpnServerName ensures that no value is present for VpnServerName, not even an explicit nil

### GetVpnServerAddress

`func (o *EndpointVpnLogItem) GetVpnServerAddress() string`

GetVpnServerAddress returns the VpnServerAddress field if non-nil, zero value otherwise.

### GetVpnServerAddressOk

`func (o *EndpointVpnLogItem) GetVpnServerAddressOk() (*string, bool)`

GetVpnServerAddressOk returns a tuple with the VpnServerAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnServerAddress

`func (o *EndpointVpnLogItem) SetVpnServerAddress(v string)`

SetVpnServerAddress sets VpnServerAddress field to given value.

### HasVpnServerAddress

`func (o *EndpointVpnLogItem) HasVpnServerAddress() bool`

HasVpnServerAddress returns a boolean if a field has been set.

### SetVpnServerAddressNil

`func (o *EndpointVpnLogItem) SetVpnServerAddressNil()`

SetVpnServerAddressNil sets the value for VpnServerAddress to be an explicit nil

### UnsetVpnServerAddress

`func (o *EndpointVpnLogItem) UnsetVpnServerAddress()`

UnsetVpnServerAddress ensures that no value is present for VpnServerAddress, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


