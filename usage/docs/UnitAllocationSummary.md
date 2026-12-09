# UnitAllocationSummary

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Used** | Pointer to **int64** | The total number of allocation units used. | [optional] 
**Projected** | Pointer to **int64** | The total number of projected allocation units. | [optional] 
**Allocations** | Pointer to [**[]AllocationUnitUsageBreakdown**](AllocationUnitUsageBreakdown.md) |  | [optional] 

## Methods

### NewUnitAllocationSummary

`func NewUnitAllocationSummary() *UnitAllocationSummary`

NewUnitAllocationSummary instantiates a new UnitAllocationSummary object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnitAllocationSummaryWithDefaults

`func NewUnitAllocationSummaryWithDefaults() *UnitAllocationSummary`

NewUnitAllocationSummaryWithDefaults instantiates a new UnitAllocationSummary object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsed

`func (o *UnitAllocationSummary) GetUsed() int64`

GetUsed returns the Used field if non-nil, zero value otherwise.

### GetUsedOk

`func (o *UnitAllocationSummary) GetUsedOk() (*int64, bool)`

GetUsedOk returns a tuple with the Used field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsed

`func (o *UnitAllocationSummary) SetUsed(v int64)`

SetUsed sets Used field to given value.

### HasUsed

`func (o *UnitAllocationSummary) HasUsed() bool`

HasUsed returns a boolean if a field has been set.


### GetProjected

`func (o *UnitAllocationSummary) GetProjected() int64`

GetProjected returns the Projected field if non-nil, zero value otherwise.

### GetProjectedOk

`func (o *UnitAllocationSummary) GetProjectedOk() (*int64, bool)`

GetProjectedOk returns a tuple with the Projected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProjected

`func (o *UnitAllocationSummary) SetProjected(v int64)`

SetProjected sets Projected field to given value.

### HasProjected

`func (o *UnitAllocationSummary) HasProjected() bool`

HasProjected returns a boolean if a field has been set.


### GetAllocations

`func (o *UnitAllocationSummary) GetAllocations() []AllocationUnitUsageBreakdown`

GetAllocations returns the Allocations field if non-nil, zero value otherwise.

### GetAllocationsOk

`func (o *UnitAllocationSummary) GetAllocationsOk() ([]AllocationUnitUsageBreakdown, bool)`

GetAllocationsOk returns a tuple with the Allocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllocations

`func (o *UnitAllocationSummary) SetAllocations(v []AllocationUnitUsageBreakdown)`

SetAllocations sets Allocations field to given value.

### HasAllocations

`func (o *UnitAllocationSummary) HasAllocations() bool`

HasAllocations returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


