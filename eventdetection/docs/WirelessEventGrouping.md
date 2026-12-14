# WirelessEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ssid** | Pointer to **string** | Wireless network SSID (for wireless events). | [optional] [readonly] 
**Bssid** | Pointer to **string** | Wireless network BSSID (for wireless events). | [optional] [readonly] 

## Methods

### NewWirelessEventGrouping

`func NewWirelessEventGrouping() *WirelessEventGrouping`

NewWirelessEventGrouping instantiates a new WirelessEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWirelessEventGroupingWithDefaults

`func NewWirelessEventGroupingWithDefaults() *WirelessEventGrouping`

NewWirelessEventGroupingWithDefaults instantiates a new WirelessEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSsid

`func (o *WirelessEventGrouping) GetSsid() string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *WirelessEventGrouping) GetSsidOk() (*string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *WirelessEventGrouping) SetSsid(v string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *WirelessEventGrouping) HasSsid() bool`

HasSsid returns a boolean if a field has been set.


### GetBssid

`func (o *WirelessEventGrouping) GetBssid() string`

GetBssid returns the Bssid field if non-nil, zero value otherwise.

### GetBssidOk

`func (o *WirelessEventGrouping) GetBssidOk() (*string, bool)`

GetBssidOk returns a tuple with the Bssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssid

`func (o *WirelessEventGrouping) SetBssid(v string)`

SetBssid sets Bssid field to given value.

### HasBssid

`func (o *WirelessEventGrouping) HasBssid() bool`

HasBssid returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


