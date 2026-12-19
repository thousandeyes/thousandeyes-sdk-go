# OpenTelemetryMetricV2Input

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Sources** | [**[]OpenTelemetryMetricV2Source**](OpenTelemetryMetricV2Source.md) | The sources to export. An empty list exports no data. web-rtc and connected-device use account-group scope and are not restricted by selectors. test-result requires at least one test ID or tag ID in either test selector group; local-network requires at least one endpointAgents.tagIds value. Each selected source must meet these requirements, including in mixed-source requests; otherwise, the request returns &#x60;400 Bad Request&#x60;. |
**Selectors** | Pointer to [**NullableOpenTelemetryMetricV2Selectors**](OpenTelemetryMetricV2Selectors.md) |  | [optional]

## Methods

### NewOpenTelemetryMetricV2Input

`func NewOpenTelemetryMetricV2Input(sources []OpenTelemetryMetricV2Source) *OpenTelemetryMetricV2Input`

NewOpenTelemetryMetricV2Input instantiates a new OpenTelemetryMetricV2Input object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryMetricV2InputWithDefaults

`func NewOpenTelemetryMetricV2InputWithDefaults() *OpenTelemetryMetricV2Input`

NewOpenTelemetryMetricV2InputWithDefaults instantiates a new OpenTelemetryMetricV2Input object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSources

`func (o *OpenTelemetryMetricV2Input) GetSources() []OpenTelemetryMetricV2Source`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *OpenTelemetryMetricV2Input) GetSourcesOk() ([]OpenTelemetryMetricV2Source, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *OpenTelemetryMetricV2Input) SetSources(v []OpenTelemetryMetricV2Source)`

SetSources sets Sources field to given value.


### GetSelectors

`func (o *OpenTelemetryMetricV2Input) GetSelectors() OpenTelemetryMetricV2Selectors`

GetSelectors returns the Selectors field if non-nil, zero value otherwise.

### GetSelectorsOk

`func (o *OpenTelemetryMetricV2Input) GetSelectorsOk() (*OpenTelemetryMetricV2Selectors, bool)`

GetSelectorsOk returns a tuple with the Selectors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectors

`func (o *OpenTelemetryMetricV2Input) SetSelectors(v OpenTelemetryMetricV2Selectors)`

SetSelectors sets Selectors field to given value.

### HasSelectors

`func (o *OpenTelemetryMetricV2Input) HasSelectors() bool`

HasSelectors returns a boolean if a field has been set.

### SetSelectorsNil

`func (o *OpenTelemetryMetricV2Input) SetSelectorsNil()`

SetSelectorsNil sets the value for Selectors to be an explicit nil

### UnsetSelectors

`func (o *OpenTelemetryMetricV2Input) UnsetSelectors()`

UnsetSelectors ensures that no value is present for Selectors, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
