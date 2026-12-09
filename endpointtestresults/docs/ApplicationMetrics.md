# ApplicationMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | The name of the application. | [optional] 
**TotalCpu** | Pointer to **float64** | The total CPU usage by all application processes. | [optional] 
**TotalMemoryPercentage** | Pointer to **float64** | The total percentage of memory used by all application processes. | [optional] 
**TotalMemoryBytes** | Pointer to **int64** | The total memory in bytes used by all application processes. | [optional] 
**Processes** | Pointer to [**[]ProcessMetrics**](ProcessMetrics.md) | A list of application processes. | [optional] 

## Methods

### NewApplicationMetrics

`func NewApplicationMetrics() *ApplicationMetrics`

NewApplicationMetrics instantiates a new ApplicationMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApplicationMetricsWithDefaults

`func NewApplicationMetricsWithDefaults() *ApplicationMetrics`

NewApplicationMetricsWithDefaults instantiates a new ApplicationMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApplicationMetrics) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApplicationMetrics) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApplicationMetrics) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApplicationMetrics) HasName() bool`

HasName returns a boolean if a field has been set.


### GetTotalCpu

`func (o *ApplicationMetrics) GetTotalCpu() float64`

GetTotalCpu returns the TotalCpu field if non-nil, zero value otherwise.

### GetTotalCpuOk

`func (o *ApplicationMetrics) GetTotalCpuOk() (*float64, bool)`

GetTotalCpuOk returns a tuple with the TotalCpu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalCpu

`func (o *ApplicationMetrics) SetTotalCpu(v float64)`

SetTotalCpu sets TotalCpu field to given value.

### HasTotalCpu

`func (o *ApplicationMetrics) HasTotalCpu() bool`

HasTotalCpu returns a boolean if a field has been set.


### GetTotalMemoryPercentage

`func (o *ApplicationMetrics) GetTotalMemoryPercentage() float64`

GetTotalMemoryPercentage returns the TotalMemoryPercentage field if non-nil, zero value otherwise.

### GetTotalMemoryPercentageOk

`func (o *ApplicationMetrics) GetTotalMemoryPercentageOk() (*float64, bool)`

GetTotalMemoryPercentageOk returns a tuple with the TotalMemoryPercentage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalMemoryPercentage

`func (o *ApplicationMetrics) SetTotalMemoryPercentage(v float64)`

SetTotalMemoryPercentage sets TotalMemoryPercentage field to given value.

### HasTotalMemoryPercentage

`func (o *ApplicationMetrics) HasTotalMemoryPercentage() bool`

HasTotalMemoryPercentage returns a boolean if a field has been set.


### GetTotalMemoryBytes

`func (o *ApplicationMetrics) GetTotalMemoryBytes() int64`

GetTotalMemoryBytes returns the TotalMemoryBytes field if non-nil, zero value otherwise.

### GetTotalMemoryBytesOk

`func (o *ApplicationMetrics) GetTotalMemoryBytesOk() (*int64, bool)`

GetTotalMemoryBytesOk returns a tuple with the TotalMemoryBytes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalMemoryBytes

`func (o *ApplicationMetrics) SetTotalMemoryBytes(v int64)`

SetTotalMemoryBytes sets TotalMemoryBytes field to given value.

### HasTotalMemoryBytes

`func (o *ApplicationMetrics) HasTotalMemoryBytes() bool`

HasTotalMemoryBytes returns a boolean if a field has been set.


### GetProcesses

`func (o *ApplicationMetrics) GetProcesses() []ProcessMetrics`

GetProcesses returns the Processes field if non-nil, zero value otherwise.

### GetProcessesOk

`func (o *ApplicationMetrics) GetProcessesOk() ([]ProcessMetrics, bool)`

GetProcessesOk returns a tuple with the Processes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcesses

`func (o *ApplicationMetrics) SetProcesses(v []ProcessMetrics)`

SetProcesses sets Processes field to given value.

### HasProcesses

`func (o *ApplicationMetrics) HasProcesses() bool`

HasProcesses returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


