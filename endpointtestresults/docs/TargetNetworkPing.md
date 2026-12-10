# TargetNetworkPing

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

### NewTargetNetworkPing

`func NewTargetNetworkPing() *TargetNetworkPing`

NewTargetNetworkPing instantiates a new TargetNetworkPing object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTargetNetworkPingWithDefaults

`func NewTargetNetworkPingWithDefaults() *TargetNetworkPing`

NewTargetNetworkPingWithDefaults instantiates a new TargetNetworkPing object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvgRtt

`func (o *TargetNetworkPing) GetAvgRtt() int32`

GetAvgRtt returns the AvgRtt field if non-nil, zero value otherwise.

### GetAvgRttOk

`func (o *TargetNetworkPing) GetAvgRttOk() (*int32, bool)`

GetAvgRttOk returns a tuple with the AvgRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgRtt

`func (o *TargetNetworkPing) SetAvgRtt(v int32)`

SetAvgRtt sets AvgRtt field to given value.

### HasAvgRtt

`func (o *TargetNetworkPing) HasAvgRtt() bool`

HasAvgRtt returns a boolean if a field has been set.


### GetMaxRtt

`func (o *TargetNetworkPing) GetMaxRtt() int32`

GetMaxRtt returns the MaxRtt field if non-nil, zero value otherwise.

### GetMaxRttOk

`func (o *TargetNetworkPing) GetMaxRttOk() (*int32, bool)`

GetMaxRttOk returns a tuple with the MaxRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRtt

`func (o *TargetNetworkPing) SetMaxRtt(v int32)`

SetMaxRtt sets MaxRtt field to given value.

### HasMaxRtt

`func (o *TargetNetworkPing) HasMaxRtt() bool`

HasMaxRtt returns a boolean if a field has been set.


### GetLoss

`func (o *TargetNetworkPing) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *TargetNetworkPing) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *TargetNetworkPing) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *TargetNetworkPing) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetMeanDevRtt

`func (o *TargetNetworkPing) GetMeanDevRtt() int32`

GetMeanDevRtt returns the MeanDevRtt field if non-nil, zero value otherwise.

### GetMeanDevRttOk

`func (o *TargetNetworkPing) GetMeanDevRttOk() (*int32, bool)`

GetMeanDevRttOk returns a tuple with the MeanDevRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeanDevRtt

`func (o *TargetNetworkPing) SetMeanDevRtt(v int32)`

SetMeanDevRtt sets MeanDevRtt field to given value.

### HasMeanDevRtt

`func (o *TargetNetworkPing) HasMeanDevRtt() bool`

HasMeanDevRtt returns a boolean if a field has been set.


### GetMinRtt

`func (o *TargetNetworkPing) GetMinRtt() int32`

GetMinRtt returns the MinRtt field if non-nil, zero value otherwise.

### GetMinRttOk

`func (o *TargetNetworkPing) GetMinRttOk() (*int32, bool)`

GetMinRttOk returns a tuple with the MinRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinRtt

`func (o *TargetNetworkPing) SetMinRtt(v int32)`

SetMinRtt sets MinRtt field to given value.

### HasMinRtt

`func (o *TargetNetworkPing) HasMinRtt() bool`

HasMinRtt returns a boolean if a field has been set.


### GetPktsReceived

`func (o *TargetNetworkPing) GetPktsReceived() int32`

GetPktsReceived returns the PktsReceived field if non-nil, zero value otherwise.

### GetPktsReceivedOk

`func (o *TargetNetworkPing) GetPktsReceivedOk() (*int32, bool)`

GetPktsReceivedOk returns a tuple with the PktsReceived field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktsReceived

`func (o *TargetNetworkPing) SetPktsReceived(v int32)`

SetPktsReceived sets PktsReceived field to given value.

### HasPktsReceived

`func (o *TargetNetworkPing) HasPktsReceived() bool`

HasPktsReceived returns a boolean if a field has been set.


### GetPktsSent

`func (o *TargetNetworkPing) GetPktsSent() int32`

GetPktsSent returns the PktsSent field if non-nil, zero value otherwise.

### GetPktsSentOk

`func (o *TargetNetworkPing) GetPktsSentOk() (*int32, bool)`

GetPktsSentOk returns a tuple with the PktsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktsSent

`func (o *TargetNetworkPing) SetPktsSent(v int32)`

SetPktsSent sets PktsSent field to given value.

### HasPktsSent

`func (o *TargetNetworkPing) HasPktsSent() bool`

HasPktsSent returns a boolean if a field has been set.


### GetError

`func (o *TargetNetworkPing) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *TargetNetworkPing) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *TargetNetworkPing) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *TargetNetworkPing) HasError() bool`

HasError returns a boolean if a field has been set.


### GetInfoFlags

`func (o *TargetNetworkPing) GetInfoFlags() []string`

GetInfoFlags returns the InfoFlags field if non-nil, zero value otherwise.

### GetInfoFlagsOk

`func (o *TargetNetworkPing) GetInfoFlagsOk() ([]string, bool)`

GetInfoFlagsOk returns a tuple with the InfoFlags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfoFlags

`func (o *TargetNetworkPing) SetInfoFlags(v []string)`

SetInfoFlags sets InfoFlags field to given value.

### HasInfoFlags

`func (o *TargetNetworkPing) HasInfoFlags() bool`

HasInfoFlags returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


