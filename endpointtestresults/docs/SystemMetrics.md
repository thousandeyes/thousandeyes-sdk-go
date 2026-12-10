# SystemMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartTimeMs** | Pointer to **int64** | The start time of metrics collection, expressed in milliseconds since the Epoch. | [optional] [readonly] 
**EndTimeMs** | Pointer to **int64** | The end time of metrics collection, expressed in milliseconds since the Epoch. | [optional] [readonly] 
**CpuUtilization** | Pointer to [**CpuUtilization**](CpuUtilization.md) |  | [optional] 
**PhysicalMemoryUsedBytes** | Pointer to [**PhysicalMemoryUsedBytes**](PhysicalMemoryUsedBytes.md) |  | [optional] 
**PhysicalMemoryTotalBytes** | Pointer to **int64** | Total physical memory of the system. | [optional] [readonly] 

## Methods

### NewSystemMetrics

`func NewSystemMetrics() *SystemMetrics`

NewSystemMetrics instantiates a new SystemMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSystemMetricsWithDefaults

`func NewSystemMetricsWithDefaults() *SystemMetrics`

NewSystemMetricsWithDefaults instantiates a new SystemMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartTimeMs

`func (o *SystemMetrics) GetStartTimeMs() int64`

GetStartTimeMs returns the StartTimeMs field if non-nil, zero value otherwise.

### GetStartTimeMsOk

`func (o *SystemMetrics) GetStartTimeMsOk() (*int64, bool)`

GetStartTimeMsOk returns a tuple with the StartTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeMs

`func (o *SystemMetrics) SetStartTimeMs(v int64)`

SetStartTimeMs sets StartTimeMs field to given value.

### HasStartTimeMs

`func (o *SystemMetrics) HasStartTimeMs() bool`

HasStartTimeMs returns a boolean if a field has been set.


### GetEndTimeMs

`func (o *SystemMetrics) GetEndTimeMs() int64`

GetEndTimeMs returns the EndTimeMs field if non-nil, zero value otherwise.

### GetEndTimeMsOk

`func (o *SystemMetrics) GetEndTimeMsOk() (*int64, bool)`

GetEndTimeMsOk returns a tuple with the EndTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTimeMs

`func (o *SystemMetrics) SetEndTimeMs(v int64)`

SetEndTimeMs sets EndTimeMs field to given value.

### HasEndTimeMs

`func (o *SystemMetrics) HasEndTimeMs() bool`

HasEndTimeMs returns a boolean if a field has been set.


### GetCpuUtilization

`func (o *SystemMetrics) GetCpuUtilization() CpuUtilization`

GetCpuUtilization returns the CpuUtilization field if non-nil, zero value otherwise.

### GetCpuUtilizationOk

`func (o *SystemMetrics) GetCpuUtilizationOk() (*CpuUtilization, bool)`

GetCpuUtilizationOk returns a tuple with the CpuUtilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpuUtilization

`func (o *SystemMetrics) SetCpuUtilization(v CpuUtilization)`

SetCpuUtilization sets CpuUtilization field to given value.

### HasCpuUtilization

`func (o *SystemMetrics) HasCpuUtilization() bool`

HasCpuUtilization returns a boolean if a field has been set.


### GetPhysicalMemoryUsedBytes

`func (o *SystemMetrics) GetPhysicalMemoryUsedBytes() PhysicalMemoryUsedBytes`

GetPhysicalMemoryUsedBytes returns the PhysicalMemoryUsedBytes field if non-nil, zero value otherwise.

### GetPhysicalMemoryUsedBytesOk

`func (o *SystemMetrics) GetPhysicalMemoryUsedBytesOk() (*PhysicalMemoryUsedBytes, bool)`

GetPhysicalMemoryUsedBytesOk returns a tuple with the PhysicalMemoryUsedBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalMemoryUsedBytes

`func (o *SystemMetrics) SetPhysicalMemoryUsedBytes(v PhysicalMemoryUsedBytes)`

SetPhysicalMemoryUsedBytes sets PhysicalMemoryUsedBytes field to given value.

### HasPhysicalMemoryUsedBytes

`func (o *SystemMetrics) HasPhysicalMemoryUsedBytes() bool`

HasPhysicalMemoryUsedBytes returns a boolean if a field has been set.


### GetPhysicalMemoryTotalBytes

`func (o *SystemMetrics) GetPhysicalMemoryTotalBytes() int64`

GetPhysicalMemoryTotalBytes returns the PhysicalMemoryTotalBytes field if non-nil, zero value otherwise.

### GetPhysicalMemoryTotalBytesOk

`func (o *SystemMetrics) GetPhysicalMemoryTotalBytesOk() (*int64, bool)`

GetPhysicalMemoryTotalBytesOk returns a tuple with the PhysicalMemoryTotalBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalMemoryTotalBytes

`func (o *SystemMetrics) SetPhysicalMemoryTotalBytes(v int64)`

SetPhysicalMemoryTotalBytes sets PhysicalMemoryTotalBytes field to given value.

### HasPhysicalMemoryTotalBytes

`func (o *SystemMetrics) HasPhysicalMemoryTotalBytes() bool`

HasPhysicalMemoryTotalBytes returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


