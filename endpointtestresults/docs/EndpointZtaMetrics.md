# EndpointZtaMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Loss** | Pointer to **float64** | Percentage of packets that failed to reach the destination. | [optional] 
**AvgLatency** | Pointer to **int64** | Average latency in milliseconds. | [optional] 
**Jitter** | Pointer to **int64** | Standard deviation of latency in milliseconds. | [optional] 
**ErrorMessage** | Pointer to **string** | Error message if an error occurred. | [optional] 
**Type** | Pointer to [**EndpointZtaSegmentType**](EndpointZtaSegmentType.md) |  | [optional] 

## Methods

### NewEndpointZtaMetrics

`func NewEndpointZtaMetrics() *EndpointZtaMetrics`

NewEndpointZtaMetrics instantiates a new EndpointZtaMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointZtaMetricsWithDefaults

`func NewEndpointZtaMetricsWithDefaults() *EndpointZtaMetrics`

NewEndpointZtaMetricsWithDefaults instantiates a new EndpointZtaMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLoss

`func (o *EndpointZtaMetrics) GetLoss() float64`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *EndpointZtaMetrics) GetLossOk() (*float64, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *EndpointZtaMetrics) SetLoss(v float64)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *EndpointZtaMetrics) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetAvgLatency

`func (o *EndpointZtaMetrics) GetAvgLatency() int64`

GetAvgLatency returns the AvgLatency field if non-nil, zero value otherwise.

### GetAvgLatencyOk

`func (o *EndpointZtaMetrics) GetAvgLatencyOk() (*int64, bool)`

GetAvgLatencyOk returns a tuple with the AvgLatency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvgLatency

`func (o *EndpointZtaMetrics) SetAvgLatency(v int64)`

SetAvgLatency sets AvgLatency field to given value.

### HasAvgLatency

`func (o *EndpointZtaMetrics) HasAvgLatency() bool`

HasAvgLatency returns a boolean if a field has been set.


### GetJitter

`func (o *EndpointZtaMetrics) GetJitter() int64`

GetJitter returns the Jitter field if non-nil, zero value otherwise.

### GetJitterOk

`func (o *EndpointZtaMetrics) GetJitterOk() (*int64, bool)`

GetJitterOk returns a tuple with the Jitter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitter

`func (o *EndpointZtaMetrics) SetJitter(v int64)`

SetJitter sets Jitter field to given value.

### HasJitter

`func (o *EndpointZtaMetrics) HasJitter() bool`

HasJitter returns a boolean if a field has been set.


### GetErrorMessage

`func (o *EndpointZtaMetrics) GetErrorMessage() string`

GetErrorMessage returns the ErrorMessage field if non-nil, zero value otherwise.

### GetErrorMessageOk

`func (o *EndpointZtaMetrics) GetErrorMessageOk() (*string, bool)`

GetErrorMessageOk returns a tuple with the ErrorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorMessage

`func (o *EndpointZtaMetrics) SetErrorMessage(v string)`

SetErrorMessage sets ErrorMessage field to given value.

### HasErrorMessage

`func (o *EndpointZtaMetrics) HasErrorMessage() bool`

HasErrorMessage returns a boolean if a field has been set.


### GetType

`func (o *EndpointZtaMetrics) GetType() EndpointZtaSegmentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointZtaMetrics) GetTypeOk() (*EndpointZtaSegmentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointZtaMetrics) SetType(v EndpointZtaSegmentType)`

SetType sets Type field to given value.

### HasType

`func (o *EndpointZtaMetrics) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


