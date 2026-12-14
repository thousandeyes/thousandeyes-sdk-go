# DnsNameEventDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | A unique ID for each event. | [optional] [readonly] 
**TypeName** | Pointer to **string** | Event type name. Examples include, Local Agent Issue, Network Path Issue, Network Outage, DNS Issue, Server Issue, and Proxy Issue. | [optional] [readonly] 
**State** | Pointer to [**EventState**](EventState.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | The start date and time (in UTC, ISO 8601 format) when the event was first detected. | [optional] [readonly] 
**EndDate** | Pointer to **NullableTime** | The end date and time (in UTC, ISO 8601 format) when the event was resolved (due to timeout). This value is null for \&quot;ongoing\&quot; (active) events and is populated once the event is resolved. | [optional] [readonly] 
**Severity** | Pointer to [**EventAlertSeverity**](EventAlertSeverity.md) |  | [optional] 
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**Summary** | Pointer to **string** | A brief summary describing the cause of the event. | [optional] [readonly] 
**AgentType** | Pointer to [**EventAgentType**](EventAgentType.md) |  | [optional] 
**AffectedTests** | Pointer to [**AffectedTests**](AffectedTests.md) |  | [optional] 
**AffectedTargets** | Pointer to [**AffectedTargets**](AffectedTargets.md) |  | [optional] 
**AffectedAgents** | Pointer to [**AffectedAgents**](AffectedAgents.md) |  | [optional] 
**Cause** | Pointer to **[]string** | The cause of the error. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 
**Type** | **string** | DNS name event type. | 
**Grouping** | Pointer to [**DnsNameEventGrouping**](DnsNameEventGrouping.md) |  | [optional] 

## Methods

### NewDnsNameEventDetail

`func NewDnsNameEventDetail(type_ string) *DnsNameEventDetail`

NewDnsNameEventDetail instantiates a new DnsNameEventDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsNameEventDetailWithDefaults

`func NewDnsNameEventDetailWithDefaults() *DnsNameEventDetail`

NewDnsNameEventDetailWithDefaults instantiates a new DnsNameEventDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DnsNameEventDetail) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DnsNameEventDetail) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DnsNameEventDetail) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *DnsNameEventDetail) HasId() bool`

HasId returns a boolean if a field has been set.


### GetTypeName

`func (o *DnsNameEventDetail) GetTypeName() string`

GetTypeName returns the TypeName field if non-nil, zero value otherwise.

### GetTypeNameOk

`func (o *DnsNameEventDetail) GetTypeNameOk() (*string, bool)`

GetTypeNameOk returns a tuple with the TypeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTypeName

`func (o *DnsNameEventDetail) SetTypeName(v string)`

SetTypeName sets TypeName field to given value.

### HasTypeName

`func (o *DnsNameEventDetail) HasTypeName() bool`

HasTypeName returns a boolean if a field has been set.


### GetState

`func (o *DnsNameEventDetail) GetState() EventState`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *DnsNameEventDetail) GetStateOk() (*EventState, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *DnsNameEventDetail) SetState(v EventState)`

SetState sets State field to given value.

### HasState

`func (o *DnsNameEventDetail) HasState() bool`

HasState returns a boolean if a field has been set.


### GetStartDate

`func (o *DnsNameEventDetail) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *DnsNameEventDetail) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *DnsNameEventDetail) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *DnsNameEventDetail) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *DnsNameEventDetail) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *DnsNameEventDetail) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *DnsNameEventDetail) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *DnsNameEventDetail) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### SetEndDateNil

`func (o *DnsNameEventDetail) SetEndDateNil()`

SetEndDateNil sets the value for EndDate to be an explicit nil

### UnsetEndDate

`func (o *DnsNameEventDetail) UnsetEndDate()`

UnsetEndDate ensures that no value is present for EndDate, not even an explicit nil

### GetSeverity

`func (o *DnsNameEventDetail) GetSeverity() EventAlertSeverity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *DnsNameEventDetail) GetSeverityOk() (*EventAlertSeverity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *DnsNameEventDetail) SetSeverity(v EventAlertSeverity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *DnsNameEventDetail) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetAid

`func (o *DnsNameEventDetail) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *DnsNameEventDetail) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *DnsNameEventDetail) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *DnsNameEventDetail) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetSummary

`func (o *DnsNameEventDetail) GetSummary() string`

GetSummary returns the Summary field if non-nil, zero value otherwise.

### GetSummaryOk

`func (o *DnsNameEventDetail) GetSummaryOk() (*string, bool)`

GetSummaryOk returns a tuple with the Summary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSummary

`func (o *DnsNameEventDetail) SetSummary(v string)`

SetSummary sets Summary field to given value.

### HasSummary

`func (o *DnsNameEventDetail) HasSummary() bool`

HasSummary returns a boolean if a field has been set.


### GetAgentType

`func (o *DnsNameEventDetail) GetAgentType() EventAgentType`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *DnsNameEventDetail) GetAgentTypeOk() (*EventAgentType, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *DnsNameEventDetail) SetAgentType(v EventAgentType)`

SetAgentType sets AgentType field to given value.

### HasAgentType

`func (o *DnsNameEventDetail) HasAgentType() bool`

HasAgentType returns a boolean if a field has been set.


### GetAffectedTests

`func (o *DnsNameEventDetail) GetAffectedTests() AffectedTests`

GetAffectedTests returns the AffectedTests field if non-nil, zero value otherwise.

### GetAffectedTestsOk

`func (o *DnsNameEventDetail) GetAffectedTestsOk() (*AffectedTests, bool)`

GetAffectedTestsOk returns a tuple with the AffectedTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTests

`func (o *DnsNameEventDetail) SetAffectedTests(v AffectedTests)`

SetAffectedTests sets AffectedTests field to given value.

### HasAffectedTests

`func (o *DnsNameEventDetail) HasAffectedTests() bool`

HasAffectedTests returns a boolean if a field has been set.


### GetAffectedTargets

`func (o *DnsNameEventDetail) GetAffectedTargets() AffectedTargets`

GetAffectedTargets returns the AffectedTargets field if non-nil, zero value otherwise.

### GetAffectedTargetsOk

`func (o *DnsNameEventDetail) GetAffectedTargetsOk() (*AffectedTargets, bool)`

GetAffectedTargetsOk returns a tuple with the AffectedTargets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTargets

`func (o *DnsNameEventDetail) SetAffectedTargets(v AffectedTargets)`

SetAffectedTargets sets AffectedTargets field to given value.

### HasAffectedTargets

`func (o *DnsNameEventDetail) HasAffectedTargets() bool`

HasAffectedTargets returns a boolean if a field has been set.


### GetAffectedAgents

`func (o *DnsNameEventDetail) GetAffectedAgents() AffectedAgents`

GetAffectedAgents returns the AffectedAgents field if non-nil, zero value otherwise.

### GetAffectedAgentsOk

`func (o *DnsNameEventDetail) GetAffectedAgentsOk() (*AffectedAgents, bool)`

GetAffectedAgentsOk returns a tuple with the AffectedAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedAgents

`func (o *DnsNameEventDetail) SetAffectedAgents(v AffectedAgents)`

SetAffectedAgents sets AffectedAgents field to given value.

### HasAffectedAgents

`func (o *DnsNameEventDetail) HasAffectedAgents() bool`

HasAffectedAgents returns a boolean if a field has been set.


### GetCause

`func (o *DnsNameEventDetail) GetCause() []string`

GetCause returns the Cause field if non-nil, zero value otherwise.

### GetCauseOk

`func (o *DnsNameEventDetail) GetCauseOk() ([]string, bool)`

GetCauseOk returns a tuple with the Cause field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCause

`func (o *DnsNameEventDetail) SetCause(v []string)`

SetCause sets Cause field to given value.

### HasCause

`func (o *DnsNameEventDetail) HasCause() bool`

HasCause returns a boolean if a field has been set.


### GetLinks

`func (o *DnsNameEventDetail) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsNameEventDetail) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsNameEventDetail) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsNameEventDetail) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *DnsNameEventDetail) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DnsNameEventDetail) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DnsNameEventDetail) SetType(v string)`

SetType sets Type field to given value.


### GetGrouping

`func (o *DnsNameEventDetail) GetGrouping() DnsNameEventGrouping`

GetGrouping returns the Grouping field if non-nil, zero value otherwise.

### GetGroupingOk

`func (o *DnsNameEventDetail) GetGroupingOk() (*DnsNameEventGrouping, bool)`

GetGroupingOk returns a tuple with the Grouping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGrouping

`func (o *DnsNameEventDetail) SetGrouping(v DnsNameEventGrouping)`

SetGrouping sets Grouping field to given value.

### HasGrouping

`func (o *DnsNameEventDetail) HasGrouping() bool`

HasGrouping returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


