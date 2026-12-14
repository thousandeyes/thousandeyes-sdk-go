# Event

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | A unique ID for each event. | [optional] [readonly] 
**TypeName** | Pointer to **string** | Event type name. Examples include, Local Agent Issue, Network Path Issue, Network Outage, DNS Issue, Server Issue, and Proxy Issue. | [optional] [readonly] 
**State** | Pointer to [**EventState**](EventState.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | The start date and time (in UTC, ISO 8601 format) when the event was first detected. | [optional] [readonly] 
**EndDate** | Pointer to **NullableTime** | The end date and time (in UTC, ISO 8601 format) when the event was resolved (due to timeout). This value is null for \&quot;ongoing\&quot; (active) events and is populated once the event is resolved. | [optional] [readonly] 
**Severity** | Pointer to [**EventAlertSeverity**](EventAlertSeverity.md) |  | [optional] 
**Title** | Pointer to **string** | Event title | [optional] [readonly] 
**Type** | Pointer to [**EventType**](EventType.md) |  | [optional] 
**AgentType** | Pointer to [**EventAgentType**](EventAgentType.md) |  | [optional] 
**AffectedTests** | Pointer to [**AffectedCount**](AffectedCount.md) |  | [optional] 
**AffectedTargets** | Pointer to [**AffectedCount**](AffectedCount.md) |  | [optional] 
**AffectedAgents** | Pointer to [**AffectedCount**](AffectedCount.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewEvent

`func NewEvent() *Event`

NewEvent instantiates a new Event object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventWithDefaults

`func NewEventWithDefaults() *Event`

NewEventWithDefaults instantiates a new Event object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Event) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Event) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Event) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Event) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTypeName

`func (o *Event) GetTypeName() string`

GetTypeName returns the TypeName field if non-nil, zero value otherwise.

### GetTypeNameOk

`func (o *Event) GetTypeNameOk() (*string, bool)`

GetTypeNameOk returns a tuple with the TypeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTypeName

`func (o *Event) SetTypeName(v string)`

SetTypeName sets TypeName field to given value.

### HasTypeName

`func (o *Event) HasTypeName() bool`

HasTypeName returns a boolean if a field has been set.


### GetState

`func (o *Event) GetState() EventState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *Event) GetStateOk() (*EventState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *Event) SetState(v EventState)`

SetState sets State field to given value.

### HasState

`func (o *Event) HasState() bool`

HasState returns a boolean if a field has been set.


### GetStartDate

`func (o *Event) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *Event) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *Event) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *Event) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *Event) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *Event) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *Event) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *Event) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### SetEndDateNil

`func (o *Event) SetEndDateNil()`

SetEndDateNil sets the value for EndDate to be an explicit nil

### UnsetEndDate

`func (o *Event) UnsetEndDate()`

UnsetEndDate ensures that no value is present for EndDate, not even an explicit nil

### GetSeverity

`func (o *Event) GetSeverity() EventAlertSeverity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *Event) GetSeverityOk() (*EventAlertSeverity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *Event) SetSeverity(v EventAlertSeverity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *Event) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetTitle

`func (o *Event) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Event) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Event) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Event) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetType

`func (o *Event) GetType() EventType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *Event) GetTypeOk() (*EventType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *Event) SetType(v EventType)`

SetType sets Type field to given value.

### HasType

`func (o *Event) HasType() bool`

HasType returns a boolean if a field has been set.


### GetAgentType

`func (o *Event) GetAgentType() EventAgentType`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *Event) GetAgentTypeOk() (*EventAgentType, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *Event) SetAgentType(v EventAgentType)`

SetAgentType sets AgentType field to given value.

### HasAgentType

`func (o *Event) HasAgentType() bool`

HasAgentType returns a boolean if a field has been set.


### GetAffectedTests

`func (o *Event) GetAffectedTests() AffectedCount`

GetAffectedTests returns the AffectedTests field if non-nil, zero value otherwise.

### GetAffectedTestsOk

`func (o *Event) GetAffectedTestsOk() (*AffectedCount, bool)`

GetAffectedTestsOk returns a tuple with the AffectedTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTests

`func (o *Event) SetAffectedTests(v AffectedCount)`

SetAffectedTests sets AffectedTests field to given value.

### HasAffectedTests

`func (o *Event) HasAffectedTests() bool`

HasAffectedTests returns a boolean if a field has been set.


### GetAffectedTargets

`func (o *Event) GetAffectedTargets() AffectedCount`

GetAffectedTargets returns the AffectedTargets field if non-nil, zero value otherwise.

### GetAffectedTargetsOk

`func (o *Event) GetAffectedTargetsOk() (*AffectedCount, bool)`

GetAffectedTargetsOk returns a tuple with the AffectedTargets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTargets

`func (o *Event) SetAffectedTargets(v AffectedCount)`

SetAffectedTargets sets AffectedTargets field to given value.

### HasAffectedTargets

`func (o *Event) HasAffectedTargets() bool`

HasAffectedTargets returns a boolean if a field has been set.


### GetAffectedAgents

`func (o *Event) GetAffectedAgents() AffectedCount`

GetAffectedAgents returns the AffectedAgents field if non-nil, zero value otherwise.

### GetAffectedAgentsOk

`func (o *Event) GetAffectedAgentsOk() (*AffectedCount, bool)`

GetAffectedAgentsOk returns a tuple with the AffectedAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedAgents

`func (o *Event) SetAffectedAgents(v AffectedCount)`

SetAffectedAgents sets AffectedAgents field to given value.

### HasAffectedAgents

`func (o *Event) HasAffectedAgents() bool`

HasAffectedAgents returns a boolean if a field has been set.


### GetLinks

`func (o *Event) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Event) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Event) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Event) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


