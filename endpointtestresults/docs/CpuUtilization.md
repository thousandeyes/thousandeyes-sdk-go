# CpuUtilization

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Min** | Pointer to **float64** | The minimum sampled usage value recorded during the monitored period. | [optional] [readonly] 
**Max** | Pointer to **float64** | The maximum sampled usage value recorded during the monitored period. | [optional] [readonly] 
**Mean** | Pointer to **float64** | The mean (average) sampled usage value recorded during the monitored period. | [optional] [readonly] 
**Median** | Pointer to **float64** | The median sampled usage value recorded during the monitored period. | [optional] [readonly] 
**StdDev** | Pointer to **float64** | The standard deviation of sampled usage values recorded during the monitored period. | [optional] [readonly] 
**Count** | Pointer to **int32** | The total number of samples collected during the monitored period. | [optional] [readonly] 

## Methods

### NewCpuUtilization

`func NewCpuUtilization() *CpuUtilization`

NewCpuUtilization instantiates a new CpuUtilization object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCpuUtilizationWithDefaults

`func NewCpuUtilizationWithDefaults() *CpuUtilization`

NewCpuUtilizationWithDefaults instantiates a new CpuUtilization object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMin

`func (o *CpuUtilization) GetMin() float64`

GetMin returns the Min field if non-nil, zero value otherwise.

### GetMinOk

`func (o *CpuUtilization) GetMinOk() (*float64, bool)`

GetMinOk returns a tuple with the Min field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMin

`func (o *CpuUtilization) SetMin(v float64)`

SetMin sets Min field to given value.

### HasMin

`func (o *CpuUtilization) HasMin() bool`

HasMin returns a boolean if a field has been set.


### GetMax

`func (o *CpuUtilization) GetMax() float64`

GetMax returns the Max field if non-nil, zero value otherwise.

### GetMaxOk

`func (o *CpuUtilization) GetMaxOk() (*float64, bool)`

GetMaxOk returns a tuple with the Max field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMax

`func (o *CpuUtilization) SetMax(v float64)`

SetMax sets Max field to given value.

### HasMax

`func (o *CpuUtilization) HasMax() bool`

HasMax returns a boolean if a field has been set.


### GetMean

`func (o *CpuUtilization) GetMean() float64`

GetMean returns the Mean field if non-nil, zero value otherwise.

### GetMeanOk

`func (o *CpuUtilization) GetMeanOk() (*float64, bool)`

GetMeanOk returns a tuple with the Mean field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMean

`func (o *CpuUtilization) SetMean(v float64)`

SetMean sets Mean field to given value.

### HasMean

`func (o *CpuUtilization) HasMean() bool`

HasMean returns a boolean if a field has been set.


### GetMedian

`func (o *CpuUtilization) GetMedian() float64`

GetMedian returns the Median field if non-nil, zero value otherwise.

### GetMedianOk

`func (o *CpuUtilization) GetMedianOk() (*float64, bool)`

GetMedianOk returns a tuple with the Median field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMedian

`func (o *CpuUtilization) SetMedian(v float64)`

SetMedian sets Median field to given value.

### HasMedian

`func (o *CpuUtilization) HasMedian() bool`

HasMedian returns a boolean if a field has been set.


### GetStdDev

`func (o *CpuUtilization) GetStdDev() float64`

GetStdDev returns the StdDev field if non-nil, zero value otherwise.

### GetStdDevOk

`func (o *CpuUtilization) GetStdDevOk() (*float64, bool)`

GetStdDevOk returns a tuple with the StdDev field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStdDev

`func (o *CpuUtilization) SetStdDev(v float64)`

SetStdDev sets StdDev field to given value.

### HasStdDev

`func (o *CpuUtilization) HasStdDev() bool`

HasStdDev returns a boolean if a field has been set.


### GetCount

`func (o *CpuUtilization) GetCount() int32`

GetCount returns the Count field if non-nil, zero value otherwise.

### GetCountOk

`func (o *CpuUtilization) GetCountOk() (*int32, bool)`

GetCountOk returns a tuple with the Count field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCount

`func (o *CpuUtilization) SetCount(v int32)`

SetCount sets Count field to given value.

### HasCount

`func (o *CpuUtilization) HasCount() bool`

HasCount returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


