# OpenTelemetryMetricOperation

## Composed model

`OpenTelemetryMetricOperation` holds exactly one of the following types. Set the field for the type you need, or
use the matching wrapper function.

Type | Field
------------ | -------------
[OpenTelemetryMetricV1Operation](OpenTelemetryMetricV1Operation.md) | `OpenTelemetryMetricV1Operation`
[OpenTelemetryMetricV2Operation](OpenTelemetryMetricV2Operation.md) | `OpenTelemetryMetricV2Operation`

The `dataModelVersion` property determines which type is used.

## Methods

### OpenTelemetryMetricV1OperationAsOpenTelemetryMetricOperation

`func OpenTelemetryMetricV1OperationAsOpenTelemetryMetricOperation(v *OpenTelemetryMetricV1Operation) OpenTelemetryMetricOperation`

OpenTelemetryMetricV1OperationAsOpenTelemetryMetricOperation wraps a OpenTelemetryMetricV1Operation in OpenTelemetryMetricOperation.

### OpenTelemetryMetricV2OperationAsOpenTelemetryMetricOperation

`func OpenTelemetryMetricV2OperationAsOpenTelemetryMetricOperation(v *OpenTelemetryMetricV2Operation) OpenTelemetryMetricOperation`

OpenTelemetryMetricV2OperationAsOpenTelemetryMetricOperation wraps a OpenTelemetryMetricV2Operation in OpenTelemetryMetricOperation.

### GetActualInstance

`func (obj *OpenTelemetryMetricOperation) GetActualInstance() (interface{})`

GetActualInstance returns the value of the field that is set, or nil if no field is set.

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
