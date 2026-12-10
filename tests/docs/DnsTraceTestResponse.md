# DnsTraceTestResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | [**TestInterval**](TestInterval.md) |  | [default to TESTINTERVAL__60]
**AlertsEnabled** | Pointer to **bool** | Indicates if alerts are enabled. | [optional] 
**Enabled** | Pointer to **bool** | Test is enabled. | [optional] [default to true]
**AlertRules** | Pointer to [**[]AlertRule**](AlertRule.md) | Contains list of enabled alert rule objects. | [optional] 
**CreatedBy** | Pointer to **string** | User that created the test. | [optional] [readonly] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**Description** | Pointer to **string** | A description of the test. | [optional] 
**LiveShare** | Pointer to **bool** | Indicates if the test is shared with the account group. | [optional] [readonly] 
**ModifiedBy** | Pointer to **string** | User that modified the test. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**SavedEvent** | Pointer to **bool** | Indicates if the test is a saved event.  **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.  | [optional] [readonly] 
**TestId** | Pointer to **string** | Each test is assigned an unique ID; this is used to access test information and results from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | The name of the test. Test name must be unique. | [optional] 
**Type** | Pointer to **string** |  | [optional] [readonly] 
**Links** | Pointer to [**TestLinks**](TestLinks.md) |  | [optional] 
**Labels** | Pointer to [**[]TestLabel**](TestLabel.md) | Labels to which the test is assigned. This field is not returned for Instant Tests. | [optional] [readonly] 
**Tags** | Pointer to [**[]TestTag**](TestTag.md) | Tags assigned to the test. Returned only when &#x60;expand&#x3D;tag&#x60; is specified. This field is not returned for Instant Tests. For more information, see &#x60;/tags&#x60;. | [optional] [readonly] 
**SharedWithAccounts** | Pointer to [**[]SharedWithAccount**](SharedWithAccount.md) |  | [optional] [readonly] 
**DnsTransportProtocol** | Pointer to [**TestDnsTransportProtocol**](TestDnsTransportProtocol.md) |  | [optional] [default to "udp"]
**Domain** | **string** | The target record for the test, with the record type suffixed. If no record type is specified, the test defaults to an ANY record. | 
**DnsQueryClass** | Pointer to [**DnsQueryClass**](DnsQueryClass.md) |  | [optional] 
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**Agents** | Pointer to [**[]TestAgentResponse**](TestAgentResponse.md) | Contains list of agents. | [optional] 

## Methods

### NewDnsTraceTestResponse

`func NewDnsTraceTestResponse(interval TestInterval, domain string) *DnsTraceTestResponse`

NewDnsTraceTestResponse instantiates a new DnsTraceTestResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsTraceTestResponseWithDefaults

`func NewDnsTraceTestResponseWithDefaults() *DnsTraceTestResponse`

NewDnsTraceTestResponseWithDefaults instantiates a new DnsTraceTestResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *DnsTraceTestResponse) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *DnsTraceTestResponse) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *DnsTraceTestResponse) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.


### GetAlertsEnabled

`func (o *DnsTraceTestResponse) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *DnsTraceTestResponse) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *DnsTraceTestResponse) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *DnsTraceTestResponse) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetEnabled

`func (o *DnsTraceTestResponse) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *DnsTraceTestResponse) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *DnsTraceTestResponse) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *DnsTraceTestResponse) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetAlertRules

`func (o *DnsTraceTestResponse) GetAlertRules() []AlertRule`

GetAlertRules returns the AlertRules field if non-nil, zero value otherwise.

### GetAlertRulesOk

`func (o *DnsTraceTestResponse) GetAlertRulesOk() ([]AlertRule, bool)`

GetAlertRulesOk returns a tuple with the AlertRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertRules

`func (o *DnsTraceTestResponse) SetAlertRules(v []AlertRule)`

SetAlertRules sets AlertRules field to given value.

### HasAlertRules

`func (o *DnsTraceTestResponse) HasAlertRules() bool`

HasAlertRules returns a boolean if a field has been set.


### GetCreatedBy

`func (o *DnsTraceTestResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *DnsTraceTestResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *DnsTraceTestResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *DnsTraceTestResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *DnsTraceTestResponse) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *DnsTraceTestResponse) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *DnsTraceTestResponse) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *DnsTraceTestResponse) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *DnsTraceTestResponse) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DnsTraceTestResponse) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DnsTraceTestResponse) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DnsTraceTestResponse) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *DnsTraceTestResponse) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *DnsTraceTestResponse) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *DnsTraceTestResponse) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *DnsTraceTestResponse) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *DnsTraceTestResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *DnsTraceTestResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *DnsTraceTestResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *DnsTraceTestResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *DnsTraceTestResponse) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *DnsTraceTestResponse) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *DnsTraceTestResponse) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *DnsTraceTestResponse) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *DnsTraceTestResponse) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *DnsTraceTestResponse) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *DnsTraceTestResponse) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *DnsTraceTestResponse) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *DnsTraceTestResponse) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *DnsTraceTestResponse) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *DnsTraceTestResponse) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *DnsTraceTestResponse) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *DnsTraceTestResponse) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *DnsTraceTestResponse) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *DnsTraceTestResponse) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *DnsTraceTestResponse) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *DnsTraceTestResponse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DnsTraceTestResponse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DnsTraceTestResponse) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DnsTraceTestResponse) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *DnsTraceTestResponse) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsTraceTestResponse) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsTraceTestResponse) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsTraceTestResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *DnsTraceTestResponse) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *DnsTraceTestResponse) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *DnsTraceTestResponse) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *DnsTraceTestResponse) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *DnsTraceTestResponse) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *DnsTraceTestResponse) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *DnsTraceTestResponse) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *DnsTraceTestResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *DnsTraceTestResponse) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *DnsTraceTestResponse) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *DnsTraceTestResponse) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *DnsTraceTestResponse) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetDnsTransportProtocol

`func (o *DnsTraceTestResponse) GetDnsTransportProtocol() TestDnsTransportProtocol`

GetDnsTransportProtocol returns the DnsTransportProtocol field if non-nil, zero value otherwise.

### GetDnsTransportProtocolOk

`func (o *DnsTraceTestResponse) GetDnsTransportProtocolOk() (*TestDnsTransportProtocol, bool)`

GetDnsTransportProtocolOk returns a tuple with the DnsTransportProtocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTransportProtocol

`func (o *DnsTraceTestResponse) SetDnsTransportProtocol(v TestDnsTransportProtocol)`

SetDnsTransportProtocol sets DnsTransportProtocol field to given value.

### HasDnsTransportProtocol

`func (o *DnsTraceTestResponse) HasDnsTransportProtocol() bool`

HasDnsTransportProtocol returns a boolean if a field has been set.


### GetDomain

`func (o *DnsTraceTestResponse) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *DnsTraceTestResponse) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *DnsTraceTestResponse) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetDnsQueryClass

`func (o *DnsTraceTestResponse) GetDnsQueryClass() DnsQueryClass`

GetDnsQueryClass returns the DnsQueryClass field if non-nil, zero value otherwise.

### GetDnsQueryClassOk

`func (o *DnsTraceTestResponse) GetDnsQueryClassOk() (*DnsQueryClass, bool)`

GetDnsQueryClassOk returns a tuple with the DnsQueryClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsQueryClass

`func (o *DnsTraceTestResponse) SetDnsQueryClass(v DnsQueryClass)`

SetDnsQueryClass sets DnsQueryClass field to given value.

### HasDnsQueryClass

`func (o *DnsTraceTestResponse) HasDnsQueryClass() bool`

HasDnsQueryClass returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *DnsTraceTestResponse) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *DnsTraceTestResponse) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *DnsTraceTestResponse) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *DnsTraceTestResponse) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetAgents

`func (o *DnsTraceTestResponse) GetAgents() []TestAgentResponse`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *DnsTraceTestResponse) GetAgentsOk() ([]TestAgentResponse, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *DnsTraceTestResponse) SetAgents(v []TestAgentResponse)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *DnsTraceTestResponse) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


