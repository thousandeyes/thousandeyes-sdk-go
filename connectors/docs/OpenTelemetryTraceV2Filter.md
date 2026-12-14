# OpenTelemetryTraceV2Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AttributesFilter** | Pointer to [**NullableOpenTelemetryTraceV2AttributeExclusions**](OpenTelemetryTraceV2AttributeExclusions.md) |  | [optional]
**TestTypesFilter** | Pointer to [**NullableOpenTelemetryTestTypesFilter**](OpenTelemetryTestTypesFilter.md) |  | [optional]

## Methods

### NewOpenTelemetryTraceV2Filter

`func NewOpenTelemetryTraceV2Filter() *OpenTelemetryTraceV2Filter`

NewOpenTelemetryTraceV2Filter instantiates a new OpenTelemetryTraceV2Filter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryTraceV2FilterWithDefaults

`func NewOpenTelemetryTraceV2FilterWithDefaults() *OpenTelemetryTraceV2Filter`

NewOpenTelemetryTraceV2FilterWithDefaults instantiates a new OpenTelemetryTraceV2Filter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributesFilter

`func (o *OpenTelemetryTraceV2Filter) GetAttributesFilter() OpenTelemetryTraceV2AttributeExclusions`

GetAttributesFilter returns the AttributesFilter field if non-nil, zero value otherwise.

### GetAttributesFilterOk

`func (o *OpenTelemetryTraceV2Filter) GetAttributesFilterOk() (*OpenTelemetryTraceV2AttributeExclusions, bool)`

GetAttributesFilterOk returns a tuple with the AttributesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributesFilter

`func (o *OpenTelemetryTraceV2Filter) SetAttributesFilter(v OpenTelemetryTraceV2AttributeExclusions)`

SetAttributesFilter sets AttributesFilter field to given value.

### HasAttributesFilter

`func (o *OpenTelemetryTraceV2Filter) HasAttributesFilter() bool`

HasAttributesFilter returns a boolean if a field has been set.

### SetAttributesFilterNil

`func (o *OpenTelemetryTraceV2Filter) SetAttributesFilterNil()`

SetAttributesFilterNil sets the value for AttributesFilter to be an explicit nil

### UnsetAttributesFilter

`func (o *OpenTelemetryTraceV2Filter) UnsetAttributesFilter()`

UnsetAttributesFilter ensures that no value is present for AttributesFilter, not even an explicit nil

### GetTestTypesFilter

`func (o *OpenTelemetryTraceV2Filter) GetTestTypesFilter() OpenTelemetryTestTypesFilter`

GetTestTypesFilter returns the TestTypesFilter field if non-nil, zero value otherwise.

### GetTestTypesFilterOk

`func (o *OpenTelemetryTraceV2Filter) GetTestTypesFilterOk() (*OpenTelemetryTestTypesFilter, bool)`

GetTestTypesFilterOk returns a tuple with the TestTypesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTypesFilter

`func (o *OpenTelemetryTraceV2Filter) SetTestTypesFilter(v OpenTelemetryTestTypesFilter)`

SetTestTypesFilter sets TestTypesFilter field to given value.

### HasTestTypesFilter

`func (o *OpenTelemetryTraceV2Filter) HasTestTypesFilter() bool`

HasTestTypesFilter returns a boolean if a field has been set.

### SetTestTypesFilterNil

`func (o *OpenTelemetryTraceV2Filter) SetTestTypesFilterNil()`

SetTestTypesFilterNil sets the value for TestTypesFilter to be an explicit nil

### UnsetTestTypesFilter

`func (o *OpenTelemetryTraceV2Filter) UnsetTestTypesFilter()`

UnsetTestTypesFilter ensures that no value is present for TestTypesFilter, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
