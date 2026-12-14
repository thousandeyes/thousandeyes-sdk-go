# GatewayNetworkPing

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

### NewGatewayNetworkPing

`func NewGatewayNetworkPing() *GatewayNetworkPing`

NewGatewayNetworkPing instantiates a new GatewayNetworkPing object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayNetworkPingWithDefaults

`func NewGatewayNetworkPingWithDefaults() *GatewayNetworkPing`

NewGatewayNetworkPingWithDefaults instantiates a new GatewayNetworkPing object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAvgRtt

`func (o *GatewayNetworkPing) GetAvgRtt() int32`

GetAvgRtt returns the AvgRtt field if non-nil, zero value otherwise.

### GetAvgRttOk

`func (o *GatewayNetworkPing) GetAvgRttOk() (*int32, bool)`

GetAvgRttOk returns a tuple with the AvgRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgRtt

`func (o *GatewayNetworkPing) SetAvgRtt(v int32)`

SetAvgRtt sets AvgRtt field to given value.

### HasAvgRtt

`func (o *GatewayNetworkPing) HasAvgRtt() bool`

HasAvgRtt returns a boolean if a field has been set.


### GetMaxRtt

`func (o *GatewayNetworkPing) GetMaxRtt() int32`

GetMaxRtt returns the MaxRtt field if non-nil, zero value otherwise.

### GetMaxRttOk

`func (o *GatewayNetworkPing) GetMaxRttOk() (*int32, bool)`

GetMaxRttOk returns a tuple with the MaxRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxRtt

`func (o *GatewayNetworkPing) SetMaxRtt(v int32)`

SetMaxRtt sets MaxRtt field to given value.

### HasMaxRtt

`func (o *GatewayNetworkPing) HasMaxRtt() bool`

HasMaxRtt returns a boolean if a field has been set.


### GetLoss

`func (o *GatewayNetworkPing) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *GatewayNetworkPing) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *GatewayNetworkPing) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *GatewayNetworkPing) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetMeanDevRtt

`func (o *GatewayNetworkPing) GetMeanDevRtt() int32`

GetMeanDevRtt returns the MeanDevRtt field if non-nil, zero value otherwise.

### GetMeanDevRttOk

`func (o *GatewayNetworkPing) GetMeanDevRttOk() (*int32, bool)`

GetMeanDevRttOk returns a tuple with the MeanDevRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeanDevRtt

`func (o *GatewayNetworkPing) SetMeanDevRtt(v int32)`

SetMeanDevRtt sets MeanDevRtt field to given value.

### HasMeanDevRtt

`func (o *GatewayNetworkPing) HasMeanDevRtt() bool`

HasMeanDevRtt returns a boolean if a field has been set.


### GetMinRtt

`func (o *GatewayNetworkPing) GetMinRtt() int32`

GetMinRtt returns the MinRtt field if non-nil, zero value otherwise.

### GetMinRttOk

`func (o *GatewayNetworkPing) GetMinRttOk() (*int32, bool)`

GetMinRttOk returns a tuple with the MinRtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinRtt

`func (o *GatewayNetworkPing) SetMinRtt(v int32)`

SetMinRtt sets MinRtt field to given value.

### HasMinRtt

`func (o *GatewayNetworkPing) HasMinRtt() bool`

HasMinRtt returns a boolean if a field has been set.


### GetPktsReceived

`func (o *GatewayNetworkPing) GetPktsReceived() int32`

GetPktsReceived returns the PktsReceived field if non-nil, zero value otherwise.

### GetPktsReceivedOk

`func (o *GatewayNetworkPing) GetPktsReceivedOk() (*int32, bool)`

GetPktsReceivedOk returns a tuple with the PktsReceived field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktsReceived

`func (o *GatewayNetworkPing) SetPktsReceived(v int32)`

SetPktsReceived sets PktsReceived field to given value.

### HasPktsReceived

`func (o *GatewayNetworkPing) HasPktsReceived() bool`

HasPktsReceived returns a boolean if a field has been set.


### GetPktsSent

`func (o *GatewayNetworkPing) GetPktsSent() int32`

GetPktsSent returns the PktsSent field if non-nil, zero value otherwise.

### GetPktsSentOk

`func (o *GatewayNetworkPing) GetPktsSentOk() (*int32, bool)`

GetPktsSentOk returns a tuple with the PktsSent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPktsSent

`func (o *GatewayNetworkPing) SetPktsSent(v int32)`

SetPktsSent sets PktsSent field to given value.

### HasPktsSent

`func (o *GatewayNetworkPing) HasPktsSent() bool`

HasPktsSent returns a boolean if a field has been set.


### GetError

`func (o *GatewayNetworkPing) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *GatewayNetworkPing) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *GatewayNetworkPing) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *GatewayNetworkPing) HasError() bool`

HasError returns a boolean if a field has been set.


### GetInfoFlags

`func (o *GatewayNetworkPing) GetInfoFlags() []string`

GetInfoFlags returns the InfoFlags field if non-nil, zero value otherwise.

### GetInfoFlagsOk

`func (o *GatewayNetworkPing) GetInfoFlagsOk() ([]string, bool)`

GetInfoFlagsOk returns a tuple with the InfoFlags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfoFlags

`func (o *GatewayNetworkPing) SetInfoFlags(v []string)`

SetInfoFlags sets InfoFlags field to given value.

### HasInfoFlags

`func (o *GatewayNetworkPing) HasInfoFlags() bool`

HasInfoFlags returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


