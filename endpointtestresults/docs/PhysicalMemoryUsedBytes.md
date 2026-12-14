# PhysicalMemoryUsedBytes

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Min** | Pointer to **float64** | The minimum sampled memory usage value recorded during the monitored period. | [optional] [readonly] 
**Max** | Pointer to **float64** | The maximum sampled memory usage value recorded during the monitored period. | [optional] [readonly] 
**Mean** | Pointer to **float64** | The mean (average) value of memory usage sampled over the monitored period. | [optional] [readonly] 
**Median** | Pointer to **float64** | The median value of memory usage sampled over the monitored period. | [optional] [readonly] 
**StdDev** | Pointer to **float64** | The standard deviation of memory usage sampled during the monitored period. | [optional] [readonly] 
**Count** | Pointer to **int32** | The total number of samples collected during the monitored period. | [optional] [readonly] 

## Methods

### NewPhysicalMemoryUsedBytes

`func NewPhysicalMemoryUsedBytes() *PhysicalMemoryUsedBytes`

NewPhysicalMemoryUsedBytes instantiates a new PhysicalMemoryUsedBytes object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPhysicalMemoryUsedBytesWithDefaults

`func NewPhysicalMemoryUsedBytesWithDefaults() *PhysicalMemoryUsedBytes`

NewPhysicalMemoryUsedBytesWithDefaults instantiates a new PhysicalMemoryUsedBytes object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMin

`func (o *PhysicalMemoryUsedBytes) GetMin() float64`

GetMin returns the Min field if non-nil, zero value otherwise.

### GetMinOk

`func (o *PhysicalMemoryUsedBytes) GetMinOk() (*float64, bool)`

GetMinOk returns a tuple with the Min field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMin

`func (o *PhysicalMemoryUsedBytes) SetMin(v float64)`

SetMin sets Min field to given value.

### HasMin

`func (o *PhysicalMemoryUsedBytes) HasMin() bool`

HasMin returns a boolean if a field has been set.


### GetMax

`func (o *PhysicalMemoryUsedBytes) GetMax() float64`

GetMax returns the Max field if non-nil, zero value otherwise.

### GetMaxOk

`func (o *PhysicalMemoryUsedBytes) GetMaxOk() (*float64, bool)`

GetMaxOk returns a tuple with the Max field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMax

`func (o *PhysicalMemoryUsedBytes) SetMax(v float64)`

SetMax sets Max field to given value.

### HasMax

`func (o *PhysicalMemoryUsedBytes) HasMax() bool`

HasMax returns a boolean if a field has been set.


### GetMean

`func (o *PhysicalMemoryUsedBytes) GetMean() float64`

GetMean returns the Mean field if non-nil, zero value otherwise.

### GetMeanOk

`func (o *PhysicalMemoryUsedBytes) GetMeanOk() (*float64, bool)`

GetMeanOk returns a tuple with the Mean field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMean

`func (o *PhysicalMemoryUsedBytes) SetMean(v float64)`

SetMean sets Mean field to given value.

### HasMean

`func (o *PhysicalMemoryUsedBytes) HasMean() bool`

HasMean returns a boolean if a field has been set.


### GetMedian

`func (o *PhysicalMemoryUsedBytes) GetMedian() float64`

GetMedian returns the Median field if non-nil, zero value otherwise.

### GetMedianOk

`func (o *PhysicalMemoryUsedBytes) GetMedianOk() (*float64, bool)`

GetMedianOk returns a tuple with the Median field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedian

`func (o *PhysicalMemoryUsedBytes) SetMedian(v float64)`

SetMedian sets Median field to given value.

### HasMedian

`func (o *PhysicalMemoryUsedBytes) HasMedian() bool`

HasMedian returns a boolean if a field has been set.


### GetStdDev

`func (o *PhysicalMemoryUsedBytes) GetStdDev() float64`

GetStdDev returns the StdDev field if non-nil, zero value otherwise.

### GetStdDevOk

`func (o *PhysicalMemoryUsedBytes) GetStdDevOk() (*float64, bool)`

GetStdDevOk returns a tuple with the StdDev field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStdDev

`func (o *PhysicalMemoryUsedBytes) SetStdDev(v float64)`

SetStdDev sets StdDev field to given value.

### HasStdDev

`func (o *PhysicalMemoryUsedBytes) HasStdDev() bool`

HasStdDev returns a boolean if a field has been set.


### GetCount

`func (o *PhysicalMemoryUsedBytes) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *PhysicalMemoryUsedBytes) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *PhysicalMemoryUsedBytes) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *PhysicalMemoryUsedBytes) HasCount() bool`

HasCount returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


