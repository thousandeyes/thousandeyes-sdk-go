# DnsTraceInstantTest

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

## Methods

### NewDnsTraceInstantTest

`func NewDnsTraceInstantTest(domain string) *DnsTraceInstantTest`

NewDnsTraceInstantTest instantiates a new DnsTraceInstantTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsTraceInstantTestWithDefaults

`func NewDnsTraceInstantTestWithDefaults() *DnsTraceInstantTest`

NewDnsTraceInstantTestWithDefaults instantiates a new DnsTraceInstantTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *DnsTraceInstantTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *DnsTraceInstantTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *DnsTraceInstantTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *DnsTraceInstantTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *DnsTraceInstantTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *DnsTraceInstantTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *DnsTraceInstantTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *DnsTraceInstantTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *DnsTraceInstantTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *DnsTraceInstantTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *DnsTraceInstantTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *DnsTraceInstantTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *DnsTraceInstantTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *DnsTraceInstantTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *DnsTraceInstantTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *DnsTraceInstantTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *DnsTraceInstantTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *DnsTraceInstantTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *DnsTraceInstantTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *DnsTraceInstantTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *DnsTraceInstantTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *DnsTraceInstantTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *DnsTraceInstantTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *DnsTraceInstantTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *DnsTraceInstantTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *DnsTraceInstantTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *DnsTraceInstantTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *DnsTraceInstantTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *DnsTraceInstantTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *DnsTraceInstantTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *DnsTraceInstantTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *DnsTraceInstantTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *DnsTraceInstantTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *DnsTraceInstantTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *DnsTraceInstantTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *DnsTraceInstantTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *DnsTraceInstantTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *DnsTraceInstantTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *DnsTraceInstantTest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *DnsTraceInstantTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *DnsTraceInstantTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsTraceInstantTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsTraceInstantTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsTraceInstantTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *DnsTraceInstantTest) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *DnsTraceInstantTest) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *DnsTraceInstantTest) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *DnsTraceInstantTest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *DnsTraceInstantTest) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *DnsTraceInstantTest) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *DnsTraceInstantTest) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *DnsTraceInstantTest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *DnsTraceInstantTest) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *DnsTraceInstantTest) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *DnsTraceInstantTest) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *DnsTraceInstantTest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetDnsTransportProtocol

`func (o *DnsTraceInstantTest) GetDnsTransportProtocol() TestDnsTransportProtocol`

GetDnsTransportProtocol returns the DnsTransportProtocol field if non-nil, zero value otherwise.

### GetDnsTransportProtocolOk

`func (o *DnsTraceInstantTest) GetDnsTransportProtocolOk() (*TestDnsTransportProtocol, bool)`

GetDnsTransportProtocolOk returns a tuple with the DnsTransportProtocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTransportProtocol

`func (o *DnsTraceInstantTest) SetDnsTransportProtocol(v TestDnsTransportProtocol)`

SetDnsTransportProtocol sets DnsTransportProtocol field to given value.

### HasDnsTransportProtocol

`func (o *DnsTraceInstantTest) HasDnsTransportProtocol() bool`

HasDnsTransportProtocol returns a boolean if a field has been set.


### GetDomain

`func (o *DnsTraceInstantTest) GetDomain() string`

GetDomain returns the Domain field if non-nil, zero value otherwise.

### GetDomainOk

`func (o *DnsTraceInstantTest) GetDomainOk() (*string, bool)`

GetDomainOk returns a tuple with the Domain field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomain

`func (o *DnsTraceInstantTest) SetDomain(v string)`

SetDomain sets Domain field to given value.


### GetDnsQueryClass

`func (o *DnsTraceInstantTest) GetDnsQueryClass() DnsQueryClass`

GetDnsQueryClass returns the DnsQueryClass field if non-nil, zero value otherwise.

### GetDnsQueryClassOk

`func (o *DnsTraceInstantTest) GetDnsQueryClassOk() (*DnsQueryClass, bool)`

GetDnsQueryClassOk returns a tuple with the DnsQueryClass field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsQueryClass

`func (o *DnsTraceInstantTest) SetDnsQueryClass(v DnsQueryClass)`

SetDnsQueryClass sets DnsQueryClass field to given value.

### HasDnsQueryClass

`func (o *DnsTraceInstantTest) HasDnsQueryClass() bool`

HasDnsQueryClass returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *DnsTraceInstantTest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *DnsTraceInstantTest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *DnsTraceInstantTest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *DnsTraceInstantTest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


