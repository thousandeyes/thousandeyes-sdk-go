# EventApiAffectedAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **string** | The ID of the virtual agent. | [optional] [readonly] 
**Type** | Pointer to [**EventAffectedAgentType**](EventAffectedAgentType.md) |  | [optional] 
**Name** | Pointer to **string** | The name of the agent as defined in settings. | [optional] [readonly] 
**Location** | Pointer to **string** | The name of the agent&#39;s location. | [optional] [readonly] 
**CountryCode** | Pointer to **string** | The country code of the agent&#39;s location . | [optional] [readonly] 
**AffectedTargetIds** | Pointer to **[]string** | An array of unique target IDs that contributed data points which generated the signal for the event. | [optional] 
**AffectedTestIds** | Pointer to **[]string** | An array of unique agent IDs that contributed data points which generated the signal for the event. | [optional] 
**Links** | Pointer to [**AgentLinks**](AgentLinks.md) |  | [optional] 

## Methods

### NewEventApiAffectedAgent

`func NewEventApiAffectedAgent() *EventApiAffectedAgent`

NewEventApiAffectedAgent instantiates a new EventApiAffectedAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventApiAffectedAgentWithDefaults

`func NewEventApiAffectedAgentWithDefaults() *EventApiAffectedAgent`

NewEventApiAffectedAgentWithDefaults instantiates a new EventApiAffectedAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *EventApiAffectedAgent) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EventApiAffectedAgent) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EventApiAffectedAgent) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *EventApiAffectedAgent) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetType

`func (o *EventApiAffectedAgent) GetType() EventAffectedAgentType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EventApiAffectedAgent) GetTypeOk() (*EventAffectedAgentType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EventApiAffectedAgent) SetType(v EventAffectedAgentType)`

SetType sets Type field to given value.

### HasType

`func (o *EventApiAffectedAgent) HasType() bool`

HasType returns a boolean if a field has been set.


### GetName

`func (o *EventApiAffectedAgent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EventApiAffectedAgent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EventApiAffectedAgent) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EventApiAffectedAgent) HasName() bool`

HasName returns a boolean if a field has been set.


### GetLocation

`func (o *EventApiAffectedAgent) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *EventApiAffectedAgent) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *EventApiAffectedAgent) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *EventApiAffectedAgent) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetCountryCode

`func (o *EventApiAffectedAgent) GetCountryCode() string`

GetCountryCode returns the CountryCode field if non-nil, zero value otherwise.

### GetCountryCodeOk

`func (o *EventApiAffectedAgent) GetCountryCodeOk() (*string, bool)`

GetCountryCodeOk returns a tuple with the CountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryCode

`func (o *EventApiAffectedAgent) SetCountryCode(v string)`

SetCountryCode sets CountryCode field to given value.

### HasCountryCode

`func (o *EventApiAffectedAgent) HasCountryCode() bool`

HasCountryCode returns a boolean if a field has been set.


### GetAffectedTargetIds

`func (o *EventApiAffectedAgent) GetAffectedTargetIds() []string`

GetAffectedTargetIds returns the AffectedTargetIds field if non-nil, zero value otherwise.

### GetAffectedTargetIdsOk

`func (o *EventApiAffectedAgent) GetAffectedTargetIdsOk() ([]string, bool)`

GetAffectedTargetIdsOk returns a tuple with the AffectedTargetIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTargetIds

`func (o *EventApiAffectedAgent) SetAffectedTargetIds(v []string)`

SetAffectedTargetIds sets AffectedTargetIds field to given value.

### HasAffectedTargetIds

`func (o *EventApiAffectedAgent) HasAffectedTargetIds() bool`

HasAffectedTargetIds returns a boolean if a field has been set.


### GetAffectedTestIds

`func (o *EventApiAffectedAgent) GetAffectedTestIds() []string`

GetAffectedTestIds returns the AffectedTestIds field if non-nil, zero value otherwise.

### GetAffectedTestIdsOk

`func (o *EventApiAffectedAgent) GetAffectedTestIdsOk() ([]string, bool)`

GetAffectedTestIdsOk returns a tuple with the AffectedTestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTestIds

`func (o *EventApiAffectedAgent) SetAffectedTestIds(v []string)`

SetAffectedTestIds sets AffectedTestIds field to given value.

### HasAffectedTestIds

`func (o *EventApiAffectedAgent) HasAffectedTestIds() bool`

HasAffectedTestIds returns a boolean if a field has been set.


### GetLinks

`func (o *EventApiAffectedAgent) GetLinks() AgentLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EventApiAffectedAgent) GetLinksOk() (*AgentLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EventApiAffectedAgent) SetLinks(v AgentLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EventApiAffectedAgent) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


