# OpenTelemetryTraceV2Filter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**NullableOpenTelemetryTraceV2AttributesFilter**](OpenTelemetryTraceV2AttributesFilter.md) |  | [optional]
**TestTypes** | Pointer to [**NullableOpenTelemetryTestTypesFilter**](OpenTelemetryTestTypesFilter.md) |  | [optional]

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

### GetAttributes

`func (o *OpenTelemetryTraceV2Filter) GetAttributes() OpenTelemetryTraceV2AttributesFilter`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OpenTelemetryTraceV2Filter) GetAttributesOk() (*OpenTelemetryTraceV2AttributesFilter, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OpenTelemetryTraceV2Filter) SetAttributes(v OpenTelemetryTraceV2AttributesFilter)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OpenTelemetryTraceV2Filter) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### SetAttributesNil

`func (o *OpenTelemetryTraceV2Filter) SetAttributesNil()`

SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes

`func (o *OpenTelemetryTraceV2Filter) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil

### GetTestTypes

`func (o *OpenTelemetryTraceV2Filter) GetTestTypes() OpenTelemetryTestTypesFilter`

GetTestTypes returns the TestTypes field if non-nil, zero value otherwise.

### GetTestTypesOk

`func (o *OpenTelemetryTraceV2Filter) GetTestTypesOk() (*OpenTelemetryTestTypesFilter, bool)`

GetTestTypesOk returns a tuple with the TestTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestTypes

`func (o *OpenTelemetryTraceV2Filter) SetTestTypes(v OpenTelemetryTestTypesFilter)`

SetTestTypes sets TestTypes field to given value.

### HasTestTypes

`func (o *OpenTelemetryTraceV2Filter) HasTestTypes() bool`

HasTestTypes returns a boolean if a field has been set.

### SetTestTypesNil

`func (o *OpenTelemetryTraceV2Filter) SetTestTypesNil()`

SetTestTypesNil sets the value for TestTypes to be an explicit nil

### UnsetTestTypes

`func (o *OpenTelemetryTraceV2Filter) UnsetTestTypes()`

UnsetTestTypes ensures that no value is present for TestTypes, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
