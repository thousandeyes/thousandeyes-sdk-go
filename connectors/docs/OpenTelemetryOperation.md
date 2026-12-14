# OpenTelemetryOperation

## Composed model

`OpenTelemetryOperation` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[OpenTelemetryMetricOperation](OpenTelemetryMetricOperation.md) | `OpenTelemetryMetricOperation`
[OpenTelemetryLogOperation](OpenTelemetryLogOperation.md) | `OpenTelemetryLogOperation`
[OpenTelemetryTraceOperation](OpenTelemetryTraceOperation.md) | `OpenTelemetryTraceOperation`

The `signal` property determines which type is used.

## Methods

### OpenTelemetryMetricOperationAsOpenTelemetryOperation

`func OpenTelemetryMetricOperationAsOpenTelemetryOperation(v *OpenTelemetryMetricOperation) OpenTelemetryOperation`

OpenTelemetryMetricOperationAsOpenTelemetryOperation wraps a OpenTelemetryMetricOperation in OpenTelemetryOperation.

### OpenTelemetryLogOperationAsOpenTelemetryOperation

`func OpenTelemetryLogOperationAsOpenTelemetryOperation(v *OpenTelemetryLogOperation) OpenTelemetryOperation`

OpenTelemetryLogOperationAsOpenTelemetryOperation wraps a OpenTelemetryLogOperation in OpenTelemetryOperation.

### OpenTelemetryTraceOperationAsOpenTelemetryOperation

`func OpenTelemetryTraceOperationAsOpenTelemetryOperation(v *OpenTelemetryTraceOperation) OpenTelemetryOperation`

OpenTelemetryTraceOperationAsOpenTelemetryOperation wraps a OpenTelemetryTraceOperation in OpenTelemetryOperation.

### GetActualInstance

`func (obj *OpenTelemetryOperation) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
