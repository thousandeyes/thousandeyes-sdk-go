# OpenTelemetryMetricV1Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributesFilter** | Pointer to [**NullableOpenTelemetryMetricV1AttributeExclusions**](OpenTelemetryMetricV1AttributeExclusions.md) |  | [optional]
**TestTypesFilter** | Pointer to [**NullableOpenTelemetryTestTypesFilter**](OpenTelemetryTestTypesFilter.md) |  | [optional]
**MetricsFilter** | Pointer to [**NullableOpenTelemetryMetricV1MetricExclusions**](OpenTelemetryMetricV1MetricExclusions.md) |  | [optional]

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

### GetAttributesFilter

`func (o *OpenTelemetryMetricV1Filter) GetAttributesFilter() OpenTelemetryMetricV1AttributeExclusions`

GetAttributesFilter returns the AttributesFilter field if non-nil, zero value otherwise.

### GetAttributesFilterOk

`func (o *OpenTelemetryMetricV1Filter) GetAttributesFilterOk() (*OpenTelemetryMetricV1AttributeExclusions, bool)`

GetAttributesFilterOk returns a tuple with the AttributesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributesFilter

`func (o *OpenTelemetryMetricV1Filter) SetAttributesFilter(v OpenTelemetryMetricV1AttributeExclusions)`

SetAttributesFilter sets AttributesFilter field to given value.

### HasAttributesFilter

`func (o *OpenTelemetryMetricV1Filter) HasAttributesFilter() bool`

HasAttributesFilter returns a boolean if a field has been set.

### SetAttributesFilterNil

`func (o *OpenTelemetryMetricV1Filter) SetAttributesFilterNil()`

SetAttributesFilterNil sets the value for AttributesFilter to be an explicit nil

### UnsetAttributesFilter

`func (o *OpenTelemetryMetricV1Filter) UnsetAttributesFilter()`

UnsetAttributesFilter ensures that no value is present for AttributesFilter, not even an explicit nil

### GetTestTypesFilter

`func (o *OpenTelemetryMetricV1Filter) GetTestTypesFilter() OpenTelemetryTestTypesFilter`

GetTestTypesFilter returns the TestTypesFilter field if non-nil, zero value otherwise.

### GetTestTypesFilterOk

`func (o *OpenTelemetryMetricV1Filter) GetTestTypesFilterOk() (*OpenTelemetryTestTypesFilter, bool)`

GetTestTypesFilterOk returns a tuple with the TestTypesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTypesFilter

`func (o *OpenTelemetryMetricV1Filter) SetTestTypesFilter(v OpenTelemetryTestTypesFilter)`

SetTestTypesFilter sets TestTypesFilter field to given value.

### HasTestTypesFilter

`func (o *OpenTelemetryMetricV1Filter) HasTestTypesFilter() bool`

HasTestTypesFilter returns a boolean if a field has been set.

### SetTestTypesFilterNil

`func (o *OpenTelemetryMetricV1Filter) SetTestTypesFilterNil()`

SetTestTypesFilterNil sets the value for TestTypesFilter to be an explicit nil

### UnsetTestTypesFilter

`func (o *OpenTelemetryMetricV1Filter) UnsetTestTypesFilter()`

UnsetTestTypesFilter ensures that no value is present for TestTypesFilter, not even an explicit nil

### GetMetricsFilter

`func (o *OpenTelemetryMetricV1Filter) GetMetricsFilter() OpenTelemetryMetricV1MetricExclusions`

GetMetricsFilter returns the MetricsFilter field if non-nil, zero value otherwise.

### GetMetricsFilterOk

`func (o *OpenTelemetryMetricV1Filter) GetMetricsFilterOk() (*OpenTelemetryMetricV1MetricExclusions, bool)`

GetMetricsFilterOk returns a tuple with the MetricsFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetricsFilter

`func (o *OpenTelemetryMetricV1Filter) SetMetricsFilter(v OpenTelemetryMetricV1MetricExclusions)`

SetMetricsFilter sets MetricsFilter field to given value.

### HasMetricsFilter

`func (o *OpenTelemetryMetricV1Filter) HasMetricsFilter() bool`

HasMetricsFilter returns a boolean if a field has been set.

### SetMetricsFilterNil

`func (o *OpenTelemetryMetricV1Filter) SetMetricsFilterNil()`

SetMetricsFilterNil sets the value for MetricsFilter to be an explicit nil

### UnsetMetricsFilter

`func (o *OpenTelemetryMetricV1Filter) UnsetMetricsFilter()`

UnsetMetricsFilter ensures that no value is present for MetricsFilter, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
