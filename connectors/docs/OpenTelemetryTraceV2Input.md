# OpenTelemetryTraceV2Input

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Sources** | [**[]OpenTelemetryTraceV2Source**](OpenTelemetryTraceV2Source.md) | The sources to export. An empty list exports no data. har and netpath use networkAppSyntheticsTests. Nonempty test selections require either source. |
**Selectors** | Pointer to [**NullableOpenTelemetryTraceV2Selectors**](OpenTelemetryTraceV2Selectors.md) |  | [optional]

## Methods

### NewOpenTelemetryTraceV2Input

`func NewOpenTelemetryTraceV2Input(sources []OpenTelemetryTraceV2Source) *OpenTelemetryTraceV2Input`

NewOpenTelemetryTraceV2Input instantiates a new OpenTelemetryTraceV2Input object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryTraceV2InputWithDefaults

`func NewOpenTelemetryTraceV2InputWithDefaults() *OpenTelemetryTraceV2Input`

NewOpenTelemetryTraceV2InputWithDefaults instantiates a new OpenTelemetryTraceV2Input object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSources

`func (o *OpenTelemetryTraceV2Input) GetSources() []OpenTelemetryTraceV2Source`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *OpenTelemetryTraceV2Input) GetSourcesOk() ([]OpenTelemetryTraceV2Source, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *OpenTelemetryTraceV2Input) SetSources(v []OpenTelemetryTraceV2Source)`

SetSources sets Sources field to given value.


### GetSelectors

`func (o *OpenTelemetryTraceV2Input) GetSelectors() OpenTelemetryTraceV2Selectors`

GetSelectors returns the Selectors field if non-nil, zero value otherwise.

### GetSelectorsOk

`func (o *OpenTelemetryTraceV2Input) GetSelectorsOk() (*OpenTelemetryTraceV2Selectors, bool)`

GetSelectorsOk returns a tuple with the Selectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectors

`func (o *OpenTelemetryTraceV2Input) SetSelectors(v OpenTelemetryTraceV2Selectors)`

SetSelectors sets Selectors field to given value.

### HasSelectors

`func (o *OpenTelemetryTraceV2Input) HasSelectors() bool`

HasSelectors returns a boolean if a field has been set.

### SetSelectorsNil

`func (o *OpenTelemetryTraceV2Input) SetSelectorsNil()`

SetSelectorsNil sets the value for Selectors to be an explicit nil

### UnsetSelectors

`func (o *OpenTelemetryTraceV2Input) UnsetSelectors()`

UnsetSelectors ensures that no value is present for Selectors, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
