# EndpointAgentLogItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique ID of the log item. | [optional] [readonly] 
**AgentLogItemType** | Pointer to [**EndpointAgentLogItemType**](EndpointAgentLogItemType.md) |  | [optional] 
**TimestampMs** | Pointer to **int64** | Time when the log item was recorded, in milliseconds since the Unix epoch. | [optional] [readonly] 
**WifiLogItem** | Pointer to [**NullableEndpointWifiLogItem**](EndpointWifiLogItem.md) |  | [optional] 
**VpnLogItem** | Pointer to [**NullableEndpointVpnLogItem**](EndpointVpnLogItem.md) |  | [optional] 
**OnlineOfflineLogItem** | Pointer to [**NullableEndpointOnlineOfflineLogItem**](EndpointOnlineOfflineLogItem.md) |  | [optional] 
**StateChangesLogItem** | Pointer to [**NullableEndpointStateChangesLogItem**](EndpointStateChangesLogItem.md) |  | [optional] 

## Methods

### NewEndpointAgentLogItem

`func NewEndpointAgentLogItem() *EndpointAgentLogItem`

NewEndpointAgentLogItem instantiates a new EndpointAgentLogItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentLogItemWithDefaults

`func NewEndpointAgentLogItemWithDefaults() *EndpointAgentLogItem`

NewEndpointAgentLogItemWithDefaults instantiates a new EndpointAgentLogItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EndpointAgentLogItem) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EndpointAgentLogItem) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EndpointAgentLogItem) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EndpointAgentLogItem) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAgentLogItemType

`func (o *EndpointAgentLogItem) GetAgentLogItemType() EndpointAgentLogItemType`

GetAgentLogItemType returns the AgentLogItemType field if non-nil, zero value otherwise.

### GetAgentLogItemTypeOk

`func (o *EndpointAgentLogItem) GetAgentLogItemTypeOk() (*EndpointAgentLogItemType, bool)`

GetAgentLogItemTypeOk returns a tuple with the AgentLogItemType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentLogItemType

`func (o *EndpointAgentLogItem) SetAgentLogItemType(v EndpointAgentLogItemType)`

SetAgentLogItemType sets AgentLogItemType field to given value.

### HasAgentLogItemType

`func (o *EndpointAgentLogItem) HasAgentLogItemType() bool`

HasAgentLogItemType returns a boolean if a field has been set.


### GetTimestampMs

`func (o *EndpointAgentLogItem) GetTimestampMs() int64`

GetTimestampMs returns the TimestampMs field if non-nil, zero value otherwise.

### GetTimestampMsOk

`func (o *EndpointAgentLogItem) GetTimestampMsOk() (*int64, bool)`

GetTimestampMsOk returns a tuple with the TimestampMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestampMs

`func (o *EndpointAgentLogItem) SetTimestampMs(v int64)`

SetTimestampMs sets TimestampMs field to given value.

### HasTimestampMs

`func (o *EndpointAgentLogItem) HasTimestampMs() bool`

HasTimestampMs returns a boolean if a field has been set.


### GetWifiLogItem

`func (o *EndpointAgentLogItem) GetWifiLogItem() EndpointWifiLogItem`

GetWifiLogItem returns the WifiLogItem field if non-nil, zero value otherwise.

### GetWifiLogItemOk

`func (o *EndpointAgentLogItem) GetWifiLogItemOk() (*EndpointWifiLogItem, bool)`

GetWifiLogItemOk returns a tuple with the WifiLogItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWifiLogItem

`func (o *EndpointAgentLogItem) SetWifiLogItem(v EndpointWifiLogItem)`

SetWifiLogItem sets WifiLogItem field to given value.

### HasWifiLogItem

`func (o *EndpointAgentLogItem) HasWifiLogItem() bool`

HasWifiLogItem returns a boolean if a field has been set.

### SetWifiLogItemNil

`func (o *EndpointAgentLogItem) SetWifiLogItemNil()`

SetWifiLogItemNil sets the value for WifiLogItem to be an explicit nil

### UnsetWifiLogItem

`func (o *EndpointAgentLogItem) UnsetWifiLogItem()`

UnsetWifiLogItem ensures that no value is present for WifiLogItem, not even an explicit nil

### GetVpnLogItem

`func (o *EndpointAgentLogItem) GetVpnLogItem() EndpointVpnLogItem`

GetVpnLogItem returns the VpnLogItem field if non-nil, zero value otherwise.

### GetVpnLogItemOk

`func (o *EndpointAgentLogItem) GetVpnLogItemOk() (*EndpointVpnLogItem, bool)`

GetVpnLogItemOk returns a tuple with the VpnLogItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnLogItem

`func (o *EndpointAgentLogItem) SetVpnLogItem(v EndpointVpnLogItem)`

SetVpnLogItem sets VpnLogItem field to given value.

### HasVpnLogItem

`func (o *EndpointAgentLogItem) HasVpnLogItem() bool`

HasVpnLogItem returns a boolean if a field has been set.

### SetVpnLogItemNil

`func (o *EndpointAgentLogItem) SetVpnLogItemNil()`

SetVpnLogItemNil sets the value for VpnLogItem to be an explicit nil

### UnsetVpnLogItem

`func (o *EndpointAgentLogItem) UnsetVpnLogItem()`

UnsetVpnLogItem ensures that no value is present for VpnLogItem, not even an explicit nil

### GetOnlineOfflineLogItem

`func (o *EndpointAgentLogItem) GetOnlineOfflineLogItem() EndpointOnlineOfflineLogItem`

GetOnlineOfflineLogItem returns the OnlineOfflineLogItem field if non-nil, zero value otherwise.

### GetOnlineOfflineLogItemOk

`func (o *EndpointAgentLogItem) GetOnlineOfflineLogItemOk() (*EndpointOnlineOfflineLogItem, bool)`

GetOnlineOfflineLogItemOk returns a tuple with the OnlineOfflineLogItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOnlineOfflineLogItem

`func (o *EndpointAgentLogItem) SetOnlineOfflineLogItem(v EndpointOnlineOfflineLogItem)`

SetOnlineOfflineLogItem sets OnlineOfflineLogItem field to given value.

### HasOnlineOfflineLogItem

`func (o *EndpointAgentLogItem) HasOnlineOfflineLogItem() bool`

HasOnlineOfflineLogItem returns a boolean if a field has been set.

### SetOnlineOfflineLogItemNil

`func (o *EndpointAgentLogItem) SetOnlineOfflineLogItemNil()`

SetOnlineOfflineLogItemNil sets the value for OnlineOfflineLogItem to be an explicit nil

### UnsetOnlineOfflineLogItem

`func (o *EndpointAgentLogItem) UnsetOnlineOfflineLogItem()`

UnsetOnlineOfflineLogItem ensures that no value is present for OnlineOfflineLogItem, not even an explicit nil

### GetStateChangesLogItem

`func (o *EndpointAgentLogItem) GetStateChangesLogItem() EndpointStateChangesLogItem`

GetStateChangesLogItem returns the StateChangesLogItem field if non-nil, zero value otherwise.

### GetStateChangesLogItemOk

`func (o *EndpointAgentLogItem) GetStateChangesLogItemOk() (*EndpointStateChangesLogItem, bool)`

GetStateChangesLogItemOk returns a tuple with the StateChangesLogItem field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStateChangesLogItem

`func (o *EndpointAgentLogItem) SetStateChangesLogItem(v EndpointStateChangesLogItem)`

SetStateChangesLogItem sets StateChangesLogItem field to given value.

### HasStateChangesLogItem

`func (o *EndpointAgentLogItem) HasStateChangesLogItem() bool`

HasStateChangesLogItem returns a boolean if a field has been set.

### SetStateChangesLogItemNil

`func (o *EndpointAgentLogItem) SetStateChangesLogItemNil()`

SetStateChangesLogItemNil sets the value for StateChangesLogItem to be an explicit nil

### UnsetStateChangesLogItem

`func (o *EndpointAgentLogItem) UnsetStateChangesLogItem()`

UnsetStateChangesLogItem ensures that no value is present for StateChangesLogItem, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


