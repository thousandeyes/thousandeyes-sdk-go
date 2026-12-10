# NetworkMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Jitter** | Pointer to **int32** | Network jitter. | [optional] [readonly] 
**Latency** | Pointer to **int32** | Network latency. | [optional] [readonly] 
**Loss** | Pointer to **float64** | Network loss. | [optional] [readonly] 
**Target** | Pointer to **string** | Network target IP address. | [optional] [readonly] 

## Methods

### NewNetworkMetrics

`func NewNetworkMetrics() *NetworkMetrics`

NewNetworkMetrics instantiates a new NetworkMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkMetricsWithDefaults

`func NewNetworkMetricsWithDefaults() *NetworkMetrics`

NewNetworkMetricsWithDefaults instantiates a new NetworkMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetJitter

`func (o *NetworkMetrics) GetJitter() int32`

GetJitter returns the Jitter field if non-nil, zero value otherwise.

### GetJitterOk

`func (o *NetworkMetrics) GetJitterOk() (*int32, bool)`

GetJitterOk returns a tuple with the Jitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitter

`func (o *NetworkMetrics) SetJitter(v int32)`

SetJitter sets Jitter field to given value.

### HasJitter

`func (o *NetworkMetrics) HasJitter() bool`

HasJitter returns a boolean if a field has been set.


### GetLatency

`func (o *NetworkMetrics) GetLatency() int32`

GetLatency returns the Latency field if non-nil, zero value otherwise.

### GetLatencyOk

`func (o *NetworkMetrics) GetLatencyOk() (*int32, bool)`

GetLatencyOk returns a tuple with the Latency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatency

`func (o *NetworkMetrics) SetLatency(v int32)`

SetLatency sets Latency field to given value.

### HasLatency

`func (o *NetworkMetrics) HasLatency() bool`

HasLatency returns a boolean if a field has been set.


### GetLoss

`func (o *NetworkMetrics) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *NetworkMetrics) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *NetworkMetrics) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *NetworkMetrics) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetTarget

`func (o *NetworkMetrics) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *NetworkMetrics) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *NetworkMetrics) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *NetworkMetrics) HasTarget() bool`

HasTarget returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


