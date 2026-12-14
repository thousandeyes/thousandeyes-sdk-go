# EndpointMonitoringSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MonitoringSettingsId** | Pointer to **NullableString** | Unique ID of the monitoring settings. | [optional] [readonly] 
**MonitoringSettingsType** | [**EndpointMonitoringSettingsType**](EndpointMonitoringSettingsType.md) |  | 
**AgentIds** | Pointer to **[]string** | Endpoint Agent IDs selected by the monitoring settings. | [optional] 
**TagIds** | Pointer to **[]string** | Endpoint Agent tag IDs selected by the monitoring settings. | [optional] 
**LabelIds** | Pointer to **[]string** | Legacy Endpoint Agent label IDs selected by the monitoring settings. | [optional] 

## Methods

### NewEndpointMonitoringSettings

`func NewEndpointMonitoringSettings(monitoringSettingsType EndpointMonitoringSettingsType) *EndpointMonitoringSettings`

NewEndpointMonitoringSettings instantiates a new EndpointMonitoringSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointMonitoringSettingsWithDefaults

`func NewEndpointMonitoringSettingsWithDefaults() *EndpointMonitoringSettings`

NewEndpointMonitoringSettingsWithDefaults instantiates a new EndpointMonitoringSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonitoringSettingsId

`func (o *EndpointMonitoringSettings) GetMonitoringSettingsId() string`

GetMonitoringSettingsId returns the MonitoringSettingsId field if non-nil, zero value otherwise.

### GetMonitoringSettingsIdOk

`func (o *EndpointMonitoringSettings) GetMonitoringSettingsIdOk() (*string, bool)`

GetMonitoringSettingsIdOk returns a tuple with the MonitoringSettingsId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoringSettingsId

`func (o *EndpointMonitoringSettings) SetMonitoringSettingsId(v string)`

SetMonitoringSettingsId sets MonitoringSettingsId field to given value.

### HasMonitoringSettingsId

`func (o *EndpointMonitoringSettings) HasMonitoringSettingsId() bool`

HasMonitoringSettingsId returns a boolean if a field has been set.

### SetMonitoringSettingsIdNil

`func (o *EndpointMonitoringSettings) SetMonitoringSettingsIdNil()`

SetMonitoringSettingsIdNil sets the value for MonitoringSettingsId to be an explicit nil

### UnsetMonitoringSettingsId

`func (o *EndpointMonitoringSettings) UnsetMonitoringSettingsId()`

UnsetMonitoringSettingsId ensures that no value is present for MonitoringSettingsId, not even an explicit nil

### GetMonitoringSettingsType

`func (o *EndpointMonitoringSettings) GetMonitoringSettingsType() EndpointMonitoringSettingsType`

GetMonitoringSettingsType returns the MonitoringSettingsType field if non-nil, zero value otherwise.

### GetMonitoringSettingsTypeOk

`func (o *EndpointMonitoringSettings) GetMonitoringSettingsTypeOk() (*EndpointMonitoringSettingsType, bool)`

GetMonitoringSettingsTypeOk returns a tuple with the MonitoringSettingsType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoringSettingsType

`func (o *EndpointMonitoringSettings) SetMonitoringSettingsType(v EndpointMonitoringSettingsType)`

SetMonitoringSettingsType sets MonitoringSettingsType field to given value.


### GetAgentIds

`func (o *EndpointMonitoringSettings) GetAgentIds() []string`

GetAgentIds returns the AgentIds field if non-nil, zero value otherwise.

### GetAgentIdsOk

`func (o *EndpointMonitoringSettings) GetAgentIdsOk() ([]string, bool)`

GetAgentIdsOk returns a tuple with the AgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentIds

`func (o *EndpointMonitoringSettings) SetAgentIds(v []string)`

SetAgentIds sets AgentIds field to given value.

### HasAgentIds

`func (o *EndpointMonitoringSettings) HasAgentIds() bool`

HasAgentIds returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointMonitoringSettings) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointMonitoringSettings) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointMonitoringSettings) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointMonitoringSettings) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetLabelIds

`func (o *EndpointMonitoringSettings) GetLabelIds() []string`

GetLabelIds returns the LabelIds field if non-nil, zero value otherwise.

### GetLabelIdsOk

`func (o *EndpointMonitoringSettings) GetLabelIdsOk() ([]string, bool)`

GetLabelIdsOk returns a tuple with the LabelIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabelIds

`func (o *EndpointMonitoringSettings) SetLabelIds(v []string)`

SetLabelIds sets LabelIds field to given value.

### HasLabelIds

`func (o *EndpointMonitoringSettings) HasLabelIds() bool`

HasLabelIds returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


