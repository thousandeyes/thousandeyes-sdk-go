# ProcessMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The name of the process. | [optional] 
**Pid** | Pointer to **int32** | The process ID. | [optional] 
**Cpu** | Pointer to **float64** | The CPU usage by the process as a percentage (e.g., 0.5 for 50% CPU usage). | [optional] 
**MemoryPercentage** | Pointer to **float64** | The memory usage by the process as a percentage (e.g., 0.22 for 22%). | [optional] 
**MemoryBytes** | Pointer to **int64** | The memory usage by the process in bytes. | [optional] 

## Methods

### NewProcessMetrics

`func NewProcessMetrics() *ProcessMetrics`

NewProcessMetrics instantiates a new ProcessMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProcessMetricsWithDefaults

`func NewProcessMetricsWithDefaults() *ProcessMetrics`

NewProcessMetricsWithDefaults instantiates a new ProcessMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ProcessMetrics) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ProcessMetrics) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ProcessMetrics) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ProcessMetrics) HasName() bool`

HasName returns a boolean if a field has been set.


### GetPid

`func (o *ProcessMetrics) GetPid() int32`

GetPid returns the Pid field if non-nil, zero value otherwise.

### GetPidOk

`func (o *ProcessMetrics) GetPidOk() (*int32, bool)`

GetPidOk returns a tuple with the Pid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPid

`func (o *ProcessMetrics) SetPid(v int32)`

SetPid sets Pid field to given value.

### HasPid

`func (o *ProcessMetrics) HasPid() bool`

HasPid returns a boolean if a field has been set.


### GetCpu

`func (o *ProcessMetrics) GetCpu() float64`

GetCpu returns the Cpu field if non-nil, zero value otherwise.

### GetCpuOk

`func (o *ProcessMetrics) GetCpuOk() (*float64, bool)`

GetCpuOk returns a tuple with the Cpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCpu

`func (o *ProcessMetrics) SetCpu(v float64)`

SetCpu sets Cpu field to given value.

### HasCpu

`func (o *ProcessMetrics) HasCpu() bool`

HasCpu returns a boolean if a field has been set.


### GetMemoryPercentage

`func (o *ProcessMetrics) GetMemoryPercentage() float64`

GetMemoryPercentage returns the MemoryPercentage field if non-nil, zero value otherwise.

### GetMemoryPercentageOk

`func (o *ProcessMetrics) GetMemoryPercentageOk() (*float64, bool)`

GetMemoryPercentageOk returns a tuple with the MemoryPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemoryPercentage

`func (o *ProcessMetrics) SetMemoryPercentage(v float64)`

SetMemoryPercentage sets MemoryPercentage field to given value.

### HasMemoryPercentage

`func (o *ProcessMetrics) HasMemoryPercentage() bool`

HasMemoryPercentage returns a boolean if a field has been set.


### GetMemoryBytes

`func (o *ProcessMetrics) GetMemoryBytes() int64`

GetMemoryBytes returns the MemoryBytes field if non-nil, zero value otherwise.

### GetMemoryBytesOk

`func (o *ProcessMetrics) GetMemoryBytesOk() (*int64, bool)`

GetMemoryBytesOk returns a tuple with the MemoryBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemoryBytes

`func (o *ProcessMetrics) SetMemoryBytes(v int64)`

SetMemoryBytes sets MemoryBytes field to given value.

### HasMemoryBytes

`func (o *ProcessMetrics) HasMemoryBytes() bool`

HasMemoryBytes returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


