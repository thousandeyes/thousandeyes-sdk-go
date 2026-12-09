# NetworkWirelessProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Ssid** | Pointer to **string** | Wireless network SSID. | [optional] [readonly] 
**Bssid** | Pointer to **string** | Wireless network BSSID. | [optional] [readonly] 
**Channel** | Pointer to **int32** | Wireless network channel. | [optional] [readonly] 
**PhyMode** | Pointer to **string** | Wireless network PHY mode. | [optional] [readonly] 
**Rssi** | Pointer to **int32** | Wireless network RSSI. | [optional] [readonly] 
**Noise** | Pointer to **int32** | Wireless network noise. | [optional] [readonly] 
**Snr** | Pointer to **int32** | Wireless network signal-to-noise ratio (SNR), in dB. | [optional] [readonly] 
**Quality** | Pointer to **int32** | Wireless network quality. | [optional] [readonly] 
**TxRate** | Pointer to **int32** | Wireless network transmitted rate. | [optional] [readonly] 
**Vendor** | Pointer to **string** | Wireless network device vendor. | [optional] [readonly] 

## Methods

### NewNetworkWirelessProfile

`func NewNetworkWirelessProfile() *NetworkWirelessProfile`

NewNetworkWirelessProfile instantiates a new NetworkWirelessProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkWirelessProfileWithDefaults

`func NewNetworkWirelessProfileWithDefaults() *NetworkWirelessProfile`

NewNetworkWirelessProfileWithDefaults instantiates a new NetworkWirelessProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSsid

`func (o *NetworkWirelessProfile) GetSsid() string`

GetSsid returns the Ssid field if non-nil, zero value otherwise.

### GetSsidOk

`func (o *NetworkWirelessProfile) GetSsidOk() (*string, bool)`

GetSsidOk returns a tuple with the Ssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSsid

`func (o *NetworkWirelessProfile) SetSsid(v string)`

SetSsid sets Ssid field to given value.

### HasSsid

`func (o *NetworkWirelessProfile) HasSsid() bool`

HasSsid returns a boolean if a field has been set.


### GetBssid

`func (o *NetworkWirelessProfile) GetBssid() string`

GetBssid returns the Bssid field if non-nil, zero value otherwise.

### GetBssidOk

`func (o *NetworkWirelessProfile) GetBssidOk() (*string, bool)`

GetBssidOk returns a tuple with the Bssid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBssid

`func (o *NetworkWirelessProfile) SetBssid(v string)`

SetBssid sets Bssid field to given value.

### HasBssid

`func (o *NetworkWirelessProfile) HasBssid() bool`

HasBssid returns a boolean if a field has been set.


### GetChannel

`func (o *NetworkWirelessProfile) GetChannel() int32`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *NetworkWirelessProfile) GetChannelOk() (*int32, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *NetworkWirelessProfile) SetChannel(v int32)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *NetworkWirelessProfile) HasChannel() bool`

HasChannel returns a boolean if a field has been set.


### GetPhyMode

`func (o *NetworkWirelessProfile) GetPhyMode() string`

GetPhyMode returns the PhyMode field if non-nil, zero value otherwise.

### GetPhyModeOk

`func (o *NetworkWirelessProfile) GetPhyModeOk() (*string, bool)`

GetPhyModeOk returns a tuple with the PhyMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhyMode

`func (o *NetworkWirelessProfile) SetPhyMode(v string)`

SetPhyMode sets PhyMode field to given value.

### HasPhyMode

`func (o *NetworkWirelessProfile) HasPhyMode() bool`

HasPhyMode returns a boolean if a field has been set.


### GetRssi

`func (o *NetworkWirelessProfile) GetRssi() int32`

GetRssi returns the Rssi field if non-nil, zero value otherwise.

### GetRssiOk

`func (o *NetworkWirelessProfile) GetRssiOk() (*int32, bool)`

GetRssiOk returns a tuple with the Rssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssi

`func (o *NetworkWirelessProfile) SetRssi(v int32)`

SetRssi sets Rssi field to given value.

### HasRssi

`func (o *NetworkWirelessProfile) HasRssi() bool`

HasRssi returns a boolean if a field has been set.


### GetNoise

`func (o *NetworkWirelessProfile) GetNoise() int32`

GetNoise returns the Noise field if non-nil, zero value otherwise.

### GetNoiseOk

`func (o *NetworkWirelessProfile) GetNoiseOk() (*int32, bool)`

GetNoiseOk returns a tuple with the Noise field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNoise

`func (o *NetworkWirelessProfile) SetNoise(v int32)`

SetNoise sets Noise field to given value.

### HasNoise

`func (o *NetworkWirelessProfile) HasNoise() bool`

HasNoise returns a boolean if a field has been set.


### GetSnr

`func (o *NetworkWirelessProfile) GetSnr() int32`

GetSnr returns the Snr field if non-nil, zero value otherwise.

### GetSnrOk

`func (o *NetworkWirelessProfile) GetSnrOk() (*int32, bool)`

GetSnrOk returns a tuple with the Snr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnr

`func (o *NetworkWirelessProfile) SetSnr(v int32)`

SetSnr sets Snr field to given value.

### HasSnr

`func (o *NetworkWirelessProfile) HasSnr() bool`

HasSnr returns a boolean if a field has been set.


### GetQuality

`func (o *NetworkWirelessProfile) GetQuality() int32`

GetQuality returns the Quality field if non-nil, zero value otherwise.

### GetQualityOk

`func (o *NetworkWirelessProfile) GetQualityOk() (*int32, bool)`

GetQualityOk returns a tuple with the Quality field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuality

`func (o *NetworkWirelessProfile) SetQuality(v int32)`

SetQuality sets Quality field to given value.

### HasQuality

`func (o *NetworkWirelessProfile) HasQuality() bool`

HasQuality returns a boolean if a field has been set.


### GetTxRate

`func (o *NetworkWirelessProfile) GetTxRate() int32`

GetTxRate returns the TxRate field if non-nil, zero value otherwise.

### GetTxRateOk

`func (o *NetworkWirelessProfile) GetTxRateOk() (*int32, bool)`

GetTxRateOk returns a tuple with the TxRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTxRate

`func (o *NetworkWirelessProfile) SetTxRate(v int32)`

SetTxRate sets TxRate field to given value.

### HasTxRate

`func (o *NetworkWirelessProfile) HasTxRate() bool`

HasTxRate returns a boolean if a field has been set.


### GetVendor

`func (o *NetworkWirelessProfile) GetVendor() string`

GetVendor returns the Vendor field if non-nil, zero value otherwise.

### GetVendorOk

`func (o *NetworkWirelessProfile) GetVendorOk() (*string, bool)`

GetVendorOk returns a tuple with the Vendor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendor

`func (o *NetworkWirelessProfile) SetVendor(v string)`

SetVendor sets Vendor field to given value.

### HasVendor

`func (o *NetworkWirelessProfile) HasVendor() bool`

HasVendor returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


