# DnsTraceInstantTestResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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

### NewDnsTraceInstantTestResponse

`func NewDnsTraceInstantTestResponse(domain string) *DnsTraceInstantTestResponse`

NewDnsTraceInstantTestResponse instantiates a new DnsTraceInstantTestResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsTraceInstantTestResponseWithDefaults

`func NewDnsTraceInstantTestResponseWithDefaults() *DnsTraceInstantTestResponse`

NewDnsTraceInstantTestResponseWithDefaults instantiates a new DnsTraceInstantTestResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *DnsTraceInstantTestResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *DnsTraceInstantTestResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *DnsTraceInstantTestResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *DnsTraceInstantTestResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *DnsTraceInstantTestResponse) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *DnsTraceInstantTestResponse) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *DnsTraceInstantTestResponse) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *DnsTraceInstantTestResponse) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *DnsTraceInstantTestResponse) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DnsTraceInstantTestResponse) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DnsTraceInstantTestResponse) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DnsTraceInstantTestResponse) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *DnsTraceInstantTestResponse) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *DnsTraceInstantTestResponse) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *DnsTraceInstantTestResponse) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *DnsTraceInstantTestResponse) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *DnsTraceInstantTestResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *DnsTraceInstantTestResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *DnsTraceInstantTestResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *DnsTraceInstantTestResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *DnsTraceInstantTestResponse) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *DnsTraceInstantTestResponse) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *DnsTraceInstantTestResponse) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *DnsTraceInstantTestResponse) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *DnsTraceInstantTestResponse) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *DnsTraceInstantTestResponse) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *DnsTraceInstantTestResponse) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *DnsTraceInstantTestResponse) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *DnsTraceInstantTestResponse) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *DnsTraceInstantTestResponse) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *DnsTraceInstantTestResponse) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *DnsTraceInstantTestResponse) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *DnsTraceInstantTestResponse) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *DnsTraceInstantTestResponse) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *DnsTraceInstantTestResponse) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *DnsTraceInstantTestResponse) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *DnsTraceInstantTestResponse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DnsTraceInstantTestResponse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DnsTraceInstantTestResponse) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DnsTraceInstantTestResponse) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *DnsTraceInstantTestResponse) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsTraceInstantTestResponse) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsTraceInstantTestResponse) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsTraceInstantTestResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *DnsTraceInstantTestResponse) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *DnsTraceInstantTestResponse) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *DnsTraceInstantTestResponse) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *DnsTraceInstantTestResponse) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *DnsTraceInstantTestResponse) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *DnsTraceInstantTestResponse) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *DnsTraceInstantTestResponse) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *DnsTraceInstantTestResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *DnsTraceInstantTestResponse) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *DnsTraceInstantTestResponse) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *DnsTraceInstantTestResponse) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *DnsTraceInstantTestResponse) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetDnsTransportProtocol

`func (o *DnsTraceInstantTestResponse) GetDnsTransportProtocol() TestDnsTransportProtocol`

GetDnsTransportProtocol returns the DnsTransportProtocol field if non-nil, zero value otherwise.

### GetDnsTransportProtocolOk

`func (o *DnsTraceInstantTestResponse) GetDnsTransportProtocolOk() (*TestDnsTransportProtocol, bool)`

GetDnsTransportProtocolOk returns a tuple with the DnsTransportProtocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTransportProtocol

`func (o *DnsTraceInstantTestResponse) SetDnsTransportProtocol(v TestDnsTransportProtocol)`

SetDnsTransportProtocol sets DnsTransportProtocol field to given value.

### HasDnsTransportProtocol

`func (o *DnsTraceInstantTestResponse) HasDnsTransportProtocol() bool`

HasDnsTransportProtocol returns a boolean if a field has been set.


### GetDomain

`func (o *DnsTraceInstantTestResponse) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *DnsTraceInstantTestResponse) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *DnsTraceInstantTestResponse) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetDnsQueryClass

`func (o *DnsTraceInstantTestResponse) GetDnsQueryClass() DnsQueryClass`

GetDnsQueryClass returns the DnsQueryClass field if non-nil, zero value otherwise.

### GetDnsQueryClassOk

`func (o *DnsTraceInstantTestResponse) GetDnsQueryClassOk() (*DnsQueryClass, bool)`

GetDnsQueryClassOk returns a tuple with the DnsQueryClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsQueryClass

`func (o *DnsTraceInstantTestResponse) SetDnsQueryClass(v DnsQueryClass)`

SetDnsQueryClass sets DnsQueryClass field to given value.

### HasDnsQueryClass

`func (o *DnsTraceInstantTestResponse) HasDnsQueryClass() bool`

HasDnsQueryClass returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *DnsTraceInstantTestResponse) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *DnsTraceInstantTestResponse) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *DnsTraceInstantTestResponse) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *DnsTraceInstantTestResponse) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetAgents

`func (o *DnsTraceInstantTestResponse) GetAgents() []TestAgentResponse`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *DnsTraceInstantTestResponse) GetAgentsOk() ([]TestAgentResponse, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *DnsTraceInstantTestResponse) SetAgents(v []TestAgentResponse)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *DnsTraceInstantTestResponse) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


