# OpenTelemetryMetricV1Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**NullableOpenTelemetryMetricV1AttributesFilter**](OpenTelemetryMetricV1AttributesFilter.md) |  | [optional]
**TestTypes** | Pointer to [**NullableOpenTelemetryTestTypesFilter**](OpenTelemetryTestTypesFilter.md) |  | [optional]
**Metrics** | Pointer to [**NullableOpenTelemetryMetricV1MetricsFilter**](OpenTelemetryMetricV1MetricsFilter.md) |  | [optional]

## Methods

### NewOpenTelemetryMetricV1Filter

`func NewOpenTelemetryMetricV1Filter() *OpenTelemetryMetricV1Filter`

NewOpenTelemetryMetricV1Filter instantiates a new OpenTelemetryMetricV1Filter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryMetricV1FilterWithDefaults

`func NewOpenTelemetryMetricV1FilterWithDefaults() *OpenTelemetryMetricV1Filter`

NewOpenTelemetryMetricV1FilterWithDefaults instantiates a new OpenTelemetryMetricV1Filter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OpenTelemetryMetricV1Filter) GetAttributes() OpenTelemetryMetricV1AttributesFilter`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OpenTelemetryMetricV1Filter) GetAttributesOk() (*OpenTelemetryMetricV1AttributesFilter, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OpenTelemetryMetricV1Filter) SetAttributes(v OpenTelemetryMetricV1AttributesFilter)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OpenTelemetryMetricV1Filter) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### SetAttributesNil

`func (o *OpenTelemetryMetricV1Filter) SetAttributesNil()`

SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes

`func (o *OpenTelemetryMetricV1Filter) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil

### GetTestTypes

`func (o *OpenTelemetryMetricV1Filter) GetTestTypes() OpenTelemetryTestTypesFilter`

GetTestTypes returns the TestTypes field if non-nil, zero value otherwise.

### GetTestTypesOk

`func (o *OpenTelemetryMetricV1Filter) GetTestTypesOk() (*OpenTelemetryTestTypesFilter, bool)`

GetTestTypesOk returns a tuple with the TestTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTypes

`func (o *OpenTelemetryMetricV1Filter) SetTestTypes(v OpenTelemetryTestTypesFilter)`

SetTestTypes sets TestTypes field to given value.

### HasTestTypes

`func (o *OpenTelemetryMetricV1Filter) HasTestTypes() bool`

HasTestTypes returns a boolean if a field has been set.

### SetTestTypesNil

`func (o *OpenTelemetryMetricV1Filter) SetTestTypesNil()`

SetTestTypesNil sets the value for TestTypes to be an explicit nil

### UnsetTestTypes

`func (o *OpenTelemetryMetricV1Filter) UnsetTestTypes()`

UnsetTestTypes ensures that no value is present for TestTypes, not even an explicit nil

### GetMetrics

`func (o *OpenTelemetryMetricV1Filter) GetMetrics() OpenTelemetryMetricV1MetricsFilter`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *OpenTelemetryMetricV1Filter) GetMetricsOk() (*OpenTelemetryMetricV1MetricsFilter, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *OpenTelemetryMetricV1Filter) SetMetrics(v OpenTelemetryMetricV1MetricsFilter)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *OpenTelemetryMetricV1Filter) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *OpenTelemetryMetricV1Filter) SetMetricsNil()`

SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics

`func (o *OpenTelemetryMetricV1Filter) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
