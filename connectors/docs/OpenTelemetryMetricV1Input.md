# OpenTelemetryMetricV1Input

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Sources** | [**[]OpenTelemetryMetricV1Source**](OpenTelemetryMetricV1Source.md) | The sources to export. An empty list exports no data. test-result requires at least one test ID or tag ID in either test selector group. Requests without that selection return &#x60;400 Bad Request&#x60;. |
**Selectors** | Pointer to [**NullableOpenTelemetryMetricV1Selectors**](OpenTelemetryMetricV1Selectors.md) |  | [optional]

## Methods

### NewOpenTelemetryMetricV1Input

`func NewOpenTelemetryMetricV1Input(sources []OpenTelemetryMetricV1Source) *OpenTelemetryMetricV1Input`

NewOpenTelemetryMetricV1Input instantiates a new OpenTelemetryMetricV1Input object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryMetricV1InputWithDefaults

`func NewOpenTelemetryMetricV1InputWithDefaults() *OpenTelemetryMetricV1Input`

NewOpenTelemetryMetricV1InputWithDefaults instantiates a new OpenTelemetryMetricV1Input object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSources

`func (o *OpenTelemetryMetricV1Input) GetSources() []OpenTelemetryMetricV1Source`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *OpenTelemetryMetricV1Input) GetSourcesOk() ([]OpenTelemetryMetricV1Source, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *OpenTelemetryMetricV1Input) SetSources(v []OpenTelemetryMetricV1Source)`

SetSources sets Sources field to given value.


### GetSelectors

`func (o *OpenTelemetryMetricV1Input) GetSelectors() OpenTelemetryMetricV1Selectors`

GetSelectors returns the Selectors field if non-nil, zero value otherwise.

### GetSelectorsOk

`func (o *OpenTelemetryMetricV1Input) GetSelectorsOk() (*OpenTelemetryMetricV1Selectors, bool)`

GetSelectorsOk returns a tuple with the Selectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectors

`func (o *OpenTelemetryMetricV1Input) SetSelectors(v OpenTelemetryMetricV1Selectors)`

SetSelectors sets Selectors field to given value.

### HasSelectors

`func (o *OpenTelemetryMetricV1Input) HasSelectors() bool`

HasSelectors returns a boolean if a field has been set.

### SetSelectorsNil

`func (o *OpenTelemetryMetricV1Input) SetSelectorsNil()`

SetSelectorsNil sets the value for Selectors to be an explicit nil

### UnsetSelectors

`func (o *OpenTelemetryMetricV1Input) UnsetSelectors()`

UnsetSelectors ensures that no value is present for Selectors, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
