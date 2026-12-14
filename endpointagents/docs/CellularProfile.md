# CellularProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CarrierName** | Pointer to **string** | Carrier name | [optional] 
**NetworkGen** | Pointer to **string** | Cellular network generation. | [optional] 
**NetworkSubtype** | Pointer to **string** | A real network subtype. It may be different from an advertised network type. | [optional] 
**AdvertisedNetworkGen** | Pointer to **string** | Cellular network generation. | [optional] 
**AdvertisedNetworkSubtype** | Pointer to **string** | Advertised Network subtype | [optional] 
**Rssi** | Pointer to **float64** | Received Signal Strength Indicator in dBm. Values are always negative. | [optional] 
**Rsrp** | Pointer to **float64** | Reference Signal Received Power in dBm. Values are always negative. | [optional] 
**Rscp** | Pointer to **float64** | Received Signal Code Power in dBm. Values are always negative or zero. | [optional] 
**Rsrq** | Pointer to **float64** | Reference Signal Received Quality in dBm. Values are always negative. | [optional] 
**Sinr** | Pointer to **float64** | Signal to Interference and Noise Ratio in dBm. It can be negative or positive. | [optional] 

## Methods

### NewCellularProfile

`func NewCellularProfile() *CellularProfile`

NewCellularProfile instantiates a new CellularProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCellularProfileWithDefaults

`func NewCellularProfileWithDefaults() *CellularProfile`

NewCellularProfileWithDefaults instantiates a new CellularProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCarrierName

`func (o *CellularProfile) GetCarrierName() string`

GetCarrierName returns the CarrierName field if non-nil, zero value otherwise.

### GetCarrierNameOk

`func (o *CellularProfile) GetCarrierNameOk() (*string, bool)`

GetCarrierNameOk returns a tuple with the CarrierName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCarrierName

`func (o *CellularProfile) SetCarrierName(v string)`

SetCarrierName sets CarrierName field to given value.

### HasCarrierName

`func (o *CellularProfile) HasCarrierName() bool`

HasCarrierName returns a boolean if a field has been set.


### GetNetworkGen

`func (o *CellularProfile) GetNetworkGen() string`

GetNetworkGen returns the NetworkGen field if non-nil, zero value otherwise.

### GetNetworkGenOk

`func (o *CellularProfile) GetNetworkGenOk() (*string, bool)`

GetNetworkGenOk returns a tuple with the NetworkGen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkGen

`func (o *CellularProfile) SetNetworkGen(v string)`

SetNetworkGen sets NetworkGen field to given value.

### HasNetworkGen

`func (o *CellularProfile) HasNetworkGen() bool`

HasNetworkGen returns a boolean if a field has been set.


### GetNetworkSubtype

`func (o *CellularProfile) GetNetworkSubtype() string`

GetNetworkSubtype returns the NetworkSubtype field if non-nil, zero value otherwise.

### GetNetworkSubtypeOk

`func (o *CellularProfile) GetNetworkSubtypeOk() (*string, bool)`

GetNetworkSubtypeOk returns a tuple with the NetworkSubtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkSubtype

`func (o *CellularProfile) SetNetworkSubtype(v string)`

SetNetworkSubtype sets NetworkSubtype field to given value.

### HasNetworkSubtype

`func (o *CellularProfile) HasNetworkSubtype() bool`

HasNetworkSubtype returns a boolean if a field has been set.


### GetAdvertisedNetworkGen

`func (o *CellularProfile) GetAdvertisedNetworkGen() string`

GetAdvertisedNetworkGen returns the AdvertisedNetworkGen field if non-nil, zero value otherwise.

### GetAdvertisedNetworkGenOk

`func (o *CellularProfile) GetAdvertisedNetworkGenOk() (*string, bool)`

GetAdvertisedNetworkGenOk returns a tuple with the AdvertisedNetworkGen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvertisedNetworkGen

`func (o *CellularProfile) SetAdvertisedNetworkGen(v string)`

SetAdvertisedNetworkGen sets AdvertisedNetworkGen field to given value.

### HasAdvertisedNetworkGen

`func (o *CellularProfile) HasAdvertisedNetworkGen() bool`

HasAdvertisedNetworkGen returns a boolean if a field has been set.


### GetAdvertisedNetworkSubtype

`func (o *CellularProfile) GetAdvertisedNetworkSubtype() string`

GetAdvertisedNetworkSubtype returns the AdvertisedNetworkSubtype field if non-nil, zero value otherwise.

### GetAdvertisedNetworkSubtypeOk

`func (o *CellularProfile) GetAdvertisedNetworkSubtypeOk() (*string, bool)`

GetAdvertisedNetworkSubtypeOk returns a tuple with the AdvertisedNetworkSubtype field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdvertisedNetworkSubtype

`func (o *CellularProfile) SetAdvertisedNetworkSubtype(v string)`

SetAdvertisedNetworkSubtype sets AdvertisedNetworkSubtype field to given value.

### HasAdvertisedNetworkSubtype

`func (o *CellularProfile) HasAdvertisedNetworkSubtype() bool`

HasAdvertisedNetworkSubtype returns a boolean if a field has been set.


### GetRssi

`func (o *CellularProfile) GetRssi() float64`

GetRssi returns the Rssi field if non-nil, zero value otherwise.

### GetRssiOk

`func (o *CellularProfile) GetRssiOk() (*float64, bool)`

GetRssiOk returns a tuple with the Rssi field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRssi

`func (o *CellularProfile) SetRssi(v float64)`

SetRssi sets Rssi field to given value.

### HasRssi

`func (o *CellularProfile) HasRssi() bool`

HasRssi returns a boolean if a field has been set.


### GetRsrp

`func (o *CellularProfile) GetRsrp() float64`

GetRsrp returns the Rsrp field if non-nil, zero value otherwise.

### GetRsrpOk

`func (o *CellularProfile) GetRsrpOk() (*float64, bool)`

GetRsrpOk returns a tuple with the Rsrp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRsrp

`func (o *CellularProfile) SetRsrp(v float64)`

SetRsrp sets Rsrp field to given value.

### HasRsrp

`func (o *CellularProfile) HasRsrp() bool`

HasRsrp returns a boolean if a field has been set.


### GetRscp

`func (o *CellularProfile) GetRscp() float64`

GetRscp returns the Rscp field if non-nil, zero value otherwise.

### GetRscpOk

`func (o *CellularProfile) GetRscpOk() (*float64, bool)`

GetRscpOk returns a tuple with the Rscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRscp

`func (o *CellularProfile) SetRscp(v float64)`

SetRscp sets Rscp field to given value.

### HasRscp

`func (o *CellularProfile) HasRscp() bool`

HasRscp returns a boolean if a field has been set.


### GetRsrq

`func (o *CellularProfile) GetRsrq() float64`

GetRsrq returns the Rsrq field if non-nil, zero value otherwise.

### GetRsrqOk

`func (o *CellularProfile) GetRsrqOk() (*float64, bool)`

GetRsrqOk returns a tuple with the Rsrq field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRsrq

`func (o *CellularProfile) SetRsrq(v float64)`

SetRsrq sets Rsrq field to given value.

### HasRsrq

`func (o *CellularProfile) HasRsrq() bool`

HasRsrq returns a boolean if a field has been set.


### GetSinr

`func (o *CellularProfile) GetSinr() float64`

GetSinr returns the Sinr field if non-nil, zero value otherwise.

### GetSinrOk

`func (o *CellularProfile) GetSinrOk() (*float64, bool)`

GetSinrOk returns a tuple with the Sinr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSinr

`func (o *CellularProfile) SetSinr(v float64)`

SetSinr sets Sinr field to given value.

### HasSinr

`func (o *CellularProfile) HasSinr() bool`

HasSinr returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


