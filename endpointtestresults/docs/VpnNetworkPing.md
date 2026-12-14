# VpnNetworkPing

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AvgRtt** | Pointer to **int32** | Ping average response time. | [optional] [readonly] 
**MaxRtt** | Pointer to **int32** | Ping maximum response time. | [optional] [readonly] 
**Loss** | Pointer to **float64** | Network loss. | [optional] [readonly] 
**MeanDevRtt** | Pointer to **int32** | Ping mean standard deviation response time. | [optional] [readonly] 
**MinRtt** | Pointer to **int32** | Ping minimum response time. | [optional] [readonly] 
**PktsReceived** | Pointer to **int32** | Ping packets received. | [optional] [readonly] 
**PktsSent** | Pointer to **int32** | Ping packets sent. | [optional] [readonly] 
**Error** | Pointer to **string** | Only present when there is an error. | [optional] [readonly] 
**InfoFlags** | Pointer to **[]string** |  | [optional] [readonly] 

## Methods

### NewVpnNetworkPing

`func NewVpnNetworkPing() *VpnNetworkPing`

NewVpnNetworkPing instantiates a new VpnNetworkPing object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVpnNetworkPingWithDefaults

`func NewVpnNetworkPingWithDefaults() *VpnNetworkPing`

NewVpnNetworkPingWithDefaults instantiates a new VpnNetworkPing object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvgRtt

`func (o *VpnNetworkPing) GetAvgRtt() int32`

GetAvgRtt returns the AvgRtt field if non-nil, zero value otherwise.

### GetAvgRttOk

`func (o *VpnNetworkPing) GetAvgRttOk() (*int32, bool)`

GetAvgRttOk returns a tuple with the AvgRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgRtt

`func (o *VpnNetworkPing) SetAvgRtt(v int32)`

SetAvgRtt sets AvgRtt field to given value.

### HasAvgRtt

`func (o *VpnNetworkPing) HasAvgRtt() bool`

HasAvgRtt returns a boolean if a field has been set.


### GetMaxRtt

`func (o *VpnNetworkPing) GetMaxRtt() int32`

GetMaxRtt returns the MaxRtt field if non-nil, zero value otherwise.

### GetMaxRttOk

`func (o *VpnNetworkPing) GetMaxRttOk() (*int32, bool)`

GetMaxRttOk returns a tuple with the MaxRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRtt

`func (o *VpnNetworkPing) SetMaxRtt(v int32)`

SetMaxRtt sets MaxRtt field to given value.

### HasMaxRtt

`func (o *VpnNetworkPing) HasMaxRtt() bool`

HasMaxRtt returns a boolean if a field has been set.


### GetLoss

`func (o *VpnNetworkPing) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *VpnNetworkPing) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *VpnNetworkPing) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *VpnNetworkPing) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetMeanDevRtt

`func (o *VpnNetworkPing) GetMeanDevRtt() int32`

GetMeanDevRtt returns the MeanDevRtt field if non-nil, zero value otherwise.

### GetMeanDevRttOk

`func (o *VpnNetworkPing) GetMeanDevRttOk() (*int32, bool)`

GetMeanDevRttOk returns a tuple with the MeanDevRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeanDevRtt

`func (o *VpnNetworkPing) SetMeanDevRtt(v int32)`

SetMeanDevRtt sets MeanDevRtt field to given value.

### HasMeanDevRtt

`func (o *VpnNetworkPing) HasMeanDevRtt() bool`

HasMeanDevRtt returns a boolean if a field has been set.


### GetMinRtt

`func (o *VpnNetworkPing) GetMinRtt() int32`

GetMinRtt returns the MinRtt field if non-nil, zero value otherwise.

### GetMinRttOk

`func (o *VpnNetworkPing) GetMinRttOk() (*int32, bool)`

GetMinRttOk returns a tuple with the MinRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinRtt

`func (o *VpnNetworkPing) SetMinRtt(v int32)`

SetMinRtt sets MinRtt field to given value.

### HasMinRtt

`func (o *VpnNetworkPing) HasMinRtt() bool`

HasMinRtt returns a boolean if a field has been set.


### GetPktsReceived

`func (o *VpnNetworkPing) GetPktsReceived() int32`

GetPktsReceived returns the PktsReceived field if non-nil, zero value otherwise.

### GetPktsReceivedOk

`func (o *VpnNetworkPing) GetPktsReceivedOk() (*int32, bool)`

GetPktsReceivedOk returns a tuple with the PktsReceived field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktsReceived

`func (o *VpnNetworkPing) SetPktsReceived(v int32)`

SetPktsReceived sets PktsReceived field to given value.

### HasPktsReceived

`func (o *VpnNetworkPing) HasPktsReceived() bool`

HasPktsReceived returns a boolean if a field has been set.


### GetPktsSent

`func (o *VpnNetworkPing) GetPktsSent() int32`

GetPktsSent returns the PktsSent field if non-nil, zero value otherwise.

### GetPktsSentOk

`func (o *VpnNetworkPing) GetPktsSentOk() (*int32, bool)`

GetPktsSentOk returns a tuple with the PktsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktsSent

`func (o *VpnNetworkPing) SetPktsSent(v int32)`

SetPktsSent sets PktsSent field to given value.

### HasPktsSent

`func (o *VpnNetworkPing) HasPktsSent() bool`

HasPktsSent returns a boolean if a field has been set.


### GetError

`func (o *VpnNetworkPing) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *VpnNetworkPing) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *VpnNetworkPing) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *VpnNetworkPing) HasError() bool`

HasError returns a boolean if a field has been set.


### GetInfoFlags

`func (o *VpnNetworkPing) GetInfoFlags() []string`

GetInfoFlags returns the InfoFlags field if non-nil, zero value otherwise.

### GetInfoFlagsOk

`func (o *VpnNetworkPing) GetInfoFlagsOk() ([]string, bool)`

GetInfoFlagsOk returns a tuple with the InfoFlags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfoFlags

`func (o *VpnNetworkPing) SetInfoFlags(v []string)`

SetInfoFlags sets InfoFlags field to given value.

### HasInfoFlags

`func (o *VpnNetworkPing) HasInfoFlags() bool`

HasInfoFlags returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


