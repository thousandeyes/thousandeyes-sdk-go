# DashboardScheduleCronSpec

## Composed model

`DashboardScheduleCronSpec` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[DashboardScheduleNonCustomCronSpec](DashboardScheduleNonCustomCronSpec.md) | `DashboardScheduleNonCustomCronSpec`
[DashboardScheduleCustomCronSpec](DashboardScheduleCustomCronSpec.md) | `DashboardScheduleCustomCronSpec`

The `repeat` property determines which type is used.

## Methods

### DashboardScheduleNonCustomCronSpecAsDashboardScheduleCronSpec

`func DashboardScheduleNonCustomCronSpecAsDashboardScheduleCronSpec(v *DashboardScheduleNonCustomCronSpec) DashboardScheduleCronSpec`

DashboardScheduleNonCustomCronSpecAsDashboardScheduleCronSpec wraps a DashboardScheduleNonCustomCronSpec in DashboardScheduleCronSpec.

### DashboardScheduleCustomCronSpecAsDashboardScheduleCronSpec

`func DashboardScheduleCustomCronSpecAsDashboardScheduleCronSpec(v *DashboardScheduleCustomCronSpec) DashboardScheduleCronSpec`

DashboardScheduleCustomCronSpecAsDashboardScheduleCronSpec wraps a DashboardScheduleCustomCronSpec in DashboardScheduleCronSpec.

### GetActualInstance

`func (obj *DashboardScheduleCronSpec) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


