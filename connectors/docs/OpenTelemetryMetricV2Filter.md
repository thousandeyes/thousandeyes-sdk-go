# OpenTelemetryMetricV2Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**NullableOpenTelemetryMetricV2AttributesFilter**](OpenTelemetryMetricV2AttributesFilter.md) |  | [optional]
**TestTypes** | Pointer to [**NullableOpenTelemetryTestTypesFilter**](OpenTelemetryTestTypesFilter.md) |  | [optional]
**Metrics** | Pointer to [**NullableOpenTelemetryMetricV2MetricsFilter**](OpenTelemetryMetricV2MetricsFilter.md) |  | [optional]

## Methods

### NewOpenTelemetryMetricV2Filter

`func NewOpenTelemetryMetricV2Filter() *OpenTelemetryMetricV2Filter`

NewOpenTelemetryMetricV2Filter instantiates a new OpenTelemetryMetricV2Filter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryMetricV2FilterWithDefaults

`func NewOpenTelemetryMetricV2FilterWithDefaults() *OpenTelemetryMetricV2Filter`

NewOpenTelemetryMetricV2FilterWithDefaults instantiates a new OpenTelemetryMetricV2Filter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OpenTelemetryMetricV2Filter) GetAttributes() OpenTelemetryMetricV2AttributesFilter`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OpenTelemetryMetricV2Filter) GetAttributesOk() (*OpenTelemetryMetricV2AttributesFilter, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OpenTelemetryMetricV2Filter) SetAttributes(v OpenTelemetryMetricV2AttributesFilter)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OpenTelemetryMetricV2Filter) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### SetAttributesNil

`func (o *OpenTelemetryMetricV2Filter) SetAttributesNil()`

SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes

`func (o *OpenTelemetryMetricV2Filter) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil

### GetTestTypes

`func (o *OpenTelemetryMetricV2Filter) GetTestTypes() OpenTelemetryTestTypesFilter`

GetTestTypes returns the TestTypes field if non-nil, zero value otherwise.

### GetTestTypesOk

`func (o *OpenTelemetryMetricV2Filter) GetTestTypesOk() (*OpenTelemetryTestTypesFilter, bool)`

GetTestTypesOk returns a tuple with the TestTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTypes

`func (o *OpenTelemetryMetricV2Filter) SetTestTypes(v OpenTelemetryTestTypesFilter)`

SetTestTypes sets TestTypes field to given value.

### HasTestTypes

`func (o *OpenTelemetryMetricV2Filter) HasTestTypes() bool`

HasTestTypes returns a boolean if a field has been set.

### SetTestTypesNil

`func (o *OpenTelemetryMetricV2Filter) SetTestTypesNil()`

SetTestTypesNil sets the value for TestTypes to be an explicit nil

### UnsetTestTypes

`func (o *OpenTelemetryMetricV2Filter) UnsetTestTypes()`

UnsetTestTypes ensures that no value is present for TestTypes, not even an explicit nil

### GetMetrics

`func (o *OpenTelemetryMetricV2Filter) GetMetrics() OpenTelemetryMetricV2MetricsFilter`

GetMetrics returns the Metrics field if non-nil, zero value otherwise.

### GetMetricsOk

`func (o *OpenTelemetryMetricV2Filter) GetMetricsOk() (*OpenTelemetryMetricV2MetricsFilter, bool)`

GetMetricsOk returns a tuple with the Metrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetrics

`func (o *OpenTelemetryMetricV2Filter) SetMetrics(v OpenTelemetryMetricV2MetricsFilter)`

SetMetrics sets Metrics field to given value.

### HasMetrics

`func (o *OpenTelemetryMetricV2Filter) HasMetrics() bool`

HasMetrics returns a boolean if a field has been set.

### SetMetricsNil

`func (o *OpenTelemetryMetricV2Filter) SetMetricsNil()`

SetMetricsNil sets the value for Metrics to be an explicit nil

### UnsetMetrics

`func (o *OpenTelemetryMetricV2Filter) UnsetMetrics()`

UnsetMetrics ensures that no value is present for Metrics, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
