# OpenTelemetryLogV2Input

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Sources** | [**[]OpenTelemetryLogV2Source**](OpenTelemetryLogV2Source.md) | The sources to export. At least one source is required. activity-log uses account-group scope and does not use selectors. Exporting &#x60;activity-log&#x60; requires the *View activity log for all users in account group* permission (&#x60;AUDIT_USER_EVENTS_READ_ALL_USERS_IN_ACCOUNT&#x60;). |

## Methods

### NewOpenTelemetryLogV2Input

`func NewOpenTelemetryLogV2Input(sources []OpenTelemetryLogV2Source) *OpenTelemetryLogV2Input`

NewOpenTelemetryLogV2Input instantiates a new OpenTelemetryLogV2Input object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryLogV2InputWithDefaults

`func NewOpenTelemetryLogV2InputWithDefaults() *OpenTelemetryLogV2Input`

NewOpenTelemetryLogV2InputWithDefaults instantiates a new OpenTelemetryLogV2Input object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSources

`func (o *OpenTelemetryLogV2Input) GetSources() []OpenTelemetryLogV2Source`

GetSources returns the Sources field if non-nil, zero value otherwise.

### GetSourcesOk

`func (o *OpenTelemetryLogV2Input) GetSourcesOk() ([]OpenTelemetryLogV2Source, bool)`

GetSourcesOk returns a tuple with the Sources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSources

`func (o *OpenTelemetryLogV2Input) SetSources(v []OpenTelemetryLogV2Source)`

SetSources sets Sources field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
