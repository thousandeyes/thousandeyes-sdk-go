# DashboardScheduleEndCondition

## Composed model

`DashboardScheduleEndCondition` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[DashboardScheduleNeverEndCondition](DashboardScheduleNeverEndCondition.md) | `DashboardScheduleNeverEndCondition`
[DashboardScheduleAfterEndCondition](DashboardScheduleAfterEndCondition.md) | `DashboardScheduleAfterEndCondition`
[DashboardScheduleDateEndCondition](DashboardScheduleDateEndCondition.md) | `DashboardScheduleDateEndCondition`

The `endConditionType` property determines which type is used.

## Methods

### DashboardScheduleNeverEndConditionAsDashboardScheduleEndCondition

`func DashboardScheduleNeverEndConditionAsDashboardScheduleEndCondition(v *DashboardScheduleNeverEndCondition) DashboardScheduleEndCondition`

DashboardScheduleNeverEndConditionAsDashboardScheduleEndCondition wraps a DashboardScheduleNeverEndCondition in DashboardScheduleEndCondition.

### DashboardScheduleAfterEndConditionAsDashboardScheduleEndCondition

`func DashboardScheduleAfterEndConditionAsDashboardScheduleEndCondition(v *DashboardScheduleAfterEndCondition) DashboardScheduleEndCondition`

DashboardScheduleAfterEndConditionAsDashboardScheduleEndCondition wraps a DashboardScheduleAfterEndCondition in DashboardScheduleEndCondition.

### DashboardScheduleDateEndConditionAsDashboardScheduleEndCondition

`func DashboardScheduleDateEndConditionAsDashboardScheduleEndCondition(v *DashboardScheduleDateEndCondition) DashboardScheduleEndCondition`

DashboardScheduleDateEndConditionAsDashboardScheduleEndCondition wraps a DashboardScheduleDateEndCondition in DashboardScheduleEndCondition.

### GetActualInstance

`func (obj *DashboardScheduleEndCondition) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


