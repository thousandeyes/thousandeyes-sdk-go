# SystemMetricDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TopCpuApplications** | Pointer to [**[]ApplicationMetrics**](ApplicationMetrics.md) | A list of applications that consume more than 2% of the CPU. | [optional] [readonly] 
**TopMemoryApplications** | Pointer to [**[]ApplicationMetrics**](ApplicationMetrics.md) | A list of applications that consume more than 2% of the RAM. | [optional] [readonly] 

## Methods

### NewSystemMetricDetails

`func NewSystemMetricDetails() *SystemMetricDetails`

NewSystemMetricDetails instantiates a new SystemMetricDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSystemMetricDetailsWithDefaults

`func NewSystemMetricDetailsWithDefaults() *SystemMetricDetails`

NewSystemMetricDetailsWithDefaults instantiates a new SystemMetricDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTopCpuApplications

`func (o *SystemMetricDetails) GetTopCpuApplications() []ApplicationMetrics`

GetTopCpuApplications returns the TopCpuApplications field if non-nil, zero value otherwise.

### GetTopCpuApplicationsOk

`func (o *SystemMetricDetails) GetTopCpuApplicationsOk() ([]ApplicationMetrics, bool)`

GetTopCpuApplicationsOk returns a tuple with the TopCpuApplications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopCpuApplications

`func (o *SystemMetricDetails) SetTopCpuApplications(v []ApplicationMetrics)`

SetTopCpuApplications sets TopCpuApplications field to given value.

### HasTopCpuApplications

`func (o *SystemMetricDetails) HasTopCpuApplications() bool`

HasTopCpuApplications returns a boolean if a field has been set.


### GetTopMemoryApplications

`func (o *SystemMetricDetails) GetTopMemoryApplications() []ApplicationMetrics`

GetTopMemoryApplications returns the TopMemoryApplications field if non-nil, zero value otherwise.

### GetTopMemoryApplicationsOk

`func (o *SystemMetricDetails) GetTopMemoryApplicationsOk() ([]ApplicationMetrics, bool)`

GetTopMemoryApplicationsOk returns a tuple with the TopMemoryApplications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTopMemoryApplications

`func (o *SystemMetricDetails) SetTopMemoryApplications(v []ApplicationMetrics)`

SetTopMemoryApplications sets TopMemoryApplications field to given value.

### HasTopMemoryApplications

`func (o *SystemMetricDetails) HasTopMemoryApplications() bool`

HasTopMemoryApplications returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


