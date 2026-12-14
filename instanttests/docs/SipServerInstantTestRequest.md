# SipServerInstantTestRequest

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
**MtuMeasurements** | Pointer to **bool** | Set &#x60;true&#x60; to measure MTU sizes on network from agents to the target. | [optional] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**NumPathTraces** | Pointer to **int32** | Number of path traces executed by the agent. | [optional] [default to 3]
**OptionsRegex** | Pointer to **string** | Options regex, this field does not require escaping. | [optional] 
**PathTraceMode** | Pointer to [**TestPathTraceMode**](TestPathTraceMode.md) |  | [optional] [default to "classic"]
**ProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**RegisterEnabled** | Pointer to **bool** | Set to true to perform SIP registration on the test target with the SIP REGISTER command. | [optional] [default to false]
**SipTargetTime** | Pointer to **int32** | Target time for test completion in milliseconds. | [optional] 
**SipTimeLimit** | Pointer to **int32** | Time limit in milliseconds. | [optional] [default to 5]
**FixedPacketRate** | Pointer to **int32** | Sets packets rate sent to measure the network in packets per second. | [optional] 
**Ipv6Policy** | Pointer to [**TestIpv6Policy**](TestIpv6Policy.md) |  | [optional] [default to "use-agent-policy"]
**Labels** | Pointer to **[]string** | A list of test label identifiers (get &#x60;labelId&#x60; from &#x60;/labels&#x60; endpoint). | [optional] 
**Tags** | Pointer to **[]string** | A list of test tag identifiers (get &#x60;id&#x60; from &#x60;/tags&#x60; endpoint). | [optional] 
**SharedWithAccounts** | Pointer to **[]string** | A list of account group identifiers that the test is shared with (get &#x60;aid&#x60; from &#x60;/account-groups&#x60; endpoint). | [optional] 
**Agents** | [**[]TestAgentWithSourceIpAddress**](TestAgentWithSourceIpAddress.md) | Agents assigned to the test. To select a source interface, set &#x60;sourceIpAddress&#x60; on the same object as its &#x60;agentId&#x60;. | 
**TargetSipCredentials** | [**TestSipCredentials**](TestSipCredentials.md) |  | 

## Methods

### NewSipServerInstantTestRequest

`func NewSipServerInstantTestRequest(agents []TestAgentWithSourceIpAddress, targetSipCredentials TestSipCredentials) *SipServerInstantTestRequest`

NewSipServerInstantTestRequest instantiates a new SipServerInstantTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSipServerInstantTestRequestWithDefaults

`func NewSipServerInstantTestRequestWithDefaults() *SipServerInstantTestRequest`

NewSipServerInstantTestRequestWithDefaults instantiates a new SipServerInstantTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *SipServerInstantTestRequest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *SipServerInstantTestRequest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *SipServerInstantTestRequest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *SipServerInstantTestRequest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *SipServerInstantTestRequest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *SipServerInstantTestRequest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *SipServerInstantTestRequest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *SipServerInstantTestRequest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *SipServerInstantTestRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SipServerInstantTestRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SipServerInstantTestRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SipServerInstantTestRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *SipServerInstantTestRequest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *SipServerInstantTestRequest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *SipServerInstantTestRequest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *SipServerInstantTestRequest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *SipServerInstantTestRequest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *SipServerInstantTestRequest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *SipServerInstantTestRequest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *SipServerInstantTestRequest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *SipServerInstantTestRequest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *SipServerInstantTestRequest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *SipServerInstantTestRequest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *SipServerInstantTestRequest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *SipServerInstantTestRequest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *SipServerInstantTestRequest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *SipServerInstantTestRequest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *SipServerInstantTestRequest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *SipServerInstantTestRequest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *SipServerInstantTestRequest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *SipServerInstantTestRequest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *SipServerInstantTestRequest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *SipServerInstantTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *SipServerInstantTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *SipServerInstantTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *SipServerInstantTestRequest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *SipServerInstantTestRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SipServerInstantTestRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SipServerInstantTestRequest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *SipServerInstantTestRequest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *SipServerInstantTestRequest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SipServerInstantTestRequest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SipServerInstantTestRequest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SipServerInstantTestRequest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetMtuMeasurements

`func (o *SipServerInstantTestRequest) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *SipServerInstantTestRequest) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *SipServerInstantTestRequest) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *SipServerInstantTestRequest) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *SipServerInstantTestRequest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *SipServerInstantTestRequest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *SipServerInstantTestRequest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *SipServerInstantTestRequest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *SipServerInstantTestRequest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *SipServerInstantTestRequest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *SipServerInstantTestRequest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *SipServerInstantTestRequest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetOptionsRegex

`func (o *SipServerInstantTestRequest) GetOptionsRegex() string`

GetOptionsRegex returns the OptionsRegex field if non-nil, zero value otherwise.

### GetOptionsRegexOk

`func (o *SipServerInstantTestRequest) GetOptionsRegexOk() (*string, bool)`

GetOptionsRegexOk returns a tuple with the OptionsRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionsRegex

`func (o *SipServerInstantTestRequest) SetOptionsRegex(v string)`

SetOptionsRegex sets OptionsRegex field to given value.

### HasOptionsRegex

`func (o *SipServerInstantTestRequest) HasOptionsRegex() bool`

HasOptionsRegex returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *SipServerInstantTestRequest) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *SipServerInstantTestRequest) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *SipServerInstantTestRequest) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *SipServerInstantTestRequest) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *SipServerInstantTestRequest) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *SipServerInstantTestRequest) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *SipServerInstantTestRequest) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *SipServerInstantTestRequest) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *SipServerInstantTestRequest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *SipServerInstantTestRequest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *SipServerInstantTestRequest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *SipServerInstantTestRequest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetRegisterEnabled

`func (o *SipServerInstantTestRequest) GetRegisterEnabled() bool`

GetRegisterEnabled returns the RegisterEnabled field if non-nil, zero value otherwise.

### GetRegisterEnabledOk

`func (o *SipServerInstantTestRequest) GetRegisterEnabledOk() (*bool, bool)`

GetRegisterEnabledOk returns a tuple with the RegisterEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegisterEnabled

`func (o *SipServerInstantTestRequest) SetRegisterEnabled(v bool)`

SetRegisterEnabled sets RegisterEnabled field to given value.

### HasRegisterEnabled

`func (o *SipServerInstantTestRequest) HasRegisterEnabled() bool`

HasRegisterEnabled returns a boolean if a field has been set.


### GetSipTargetTime

`func (o *SipServerInstantTestRequest) GetSipTargetTime() int32`

GetSipTargetTime returns the SipTargetTime field if non-nil, zero value otherwise.

### GetSipTargetTimeOk

`func (o *SipServerInstantTestRequest) GetSipTargetTimeOk() (*int32, bool)`

GetSipTargetTimeOk returns a tuple with the SipTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSipTargetTime

`func (o *SipServerInstantTestRequest) SetSipTargetTime(v int32)`

SetSipTargetTime sets SipTargetTime field to given value.

### HasSipTargetTime

`func (o *SipServerInstantTestRequest) HasSipTargetTime() bool`

HasSipTargetTime returns a boolean if a field has been set.


### GetSipTimeLimit

`func (o *SipServerInstantTestRequest) GetSipTimeLimit() int32`

GetSipTimeLimit returns the SipTimeLimit field if non-nil, zero value otherwise.

### GetSipTimeLimitOk

`func (o *SipServerInstantTestRequest) GetSipTimeLimitOk() (*int32, bool)`

GetSipTimeLimitOk returns a tuple with the SipTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSipTimeLimit

`func (o *SipServerInstantTestRequest) SetSipTimeLimit(v int32)`

SetSipTimeLimit sets SipTimeLimit field to given value.

### HasSipTimeLimit

`func (o *SipServerInstantTestRequest) HasSipTimeLimit() bool`

HasSipTimeLimit returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *SipServerInstantTestRequest) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *SipServerInstantTestRequest) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *SipServerInstantTestRequest) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *SipServerInstantTestRequest) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *SipServerInstantTestRequest) GetIpv6Policy() TestIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *SipServerInstantTestRequest) GetIpv6PolicyOk() (*TestIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *SipServerInstantTestRequest) SetIpv6Policy(v TestIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *SipServerInstantTestRequest) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetLabels

`func (o *SipServerInstantTestRequest) GetLabels() []string`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *SipServerInstantTestRequest) GetLabelsOk() ([]string, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *SipServerInstantTestRequest) SetLabels(v []string)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *SipServerInstantTestRequest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *SipServerInstantTestRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *SipServerInstantTestRequest) GetTagsOk() ([]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *SipServerInstantTestRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *SipServerInstantTestRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *SipServerInstantTestRequest) GetSharedWithAccounts() []string`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *SipServerInstantTestRequest) GetSharedWithAccountsOk() ([]string, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *SipServerInstantTestRequest) SetSharedWithAccounts(v []string)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *SipServerInstantTestRequest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetAgents

`func (o *SipServerInstantTestRequest) GetAgents() []TestAgentWithSourceIpAddress`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *SipServerInstantTestRequest) GetAgentsOk() ([]TestAgentWithSourceIpAddress, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *SipServerInstantTestRequest) SetAgents(v []TestAgentWithSourceIpAddress)`

SetAgents sets Agents field to given value.


### GetTargetSipCredentials

`func (o *SipServerInstantTestRequest) GetTargetSipCredentials() TestSipCredentials`

GetTargetSipCredentials returns the TargetSipCredentials field if non-nil, zero value otherwise.

### GetTargetSipCredentialsOk

`func (o *SipServerInstantTestRequest) GetTargetSipCredentialsOk() (*TestSipCredentials, bool)`

GetTargetSipCredentialsOk returns a tuple with the TargetSipCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetSipCredentials

`func (o *SipServerInstantTestRequest) SetTargetSipCredentials(v TestSipCredentials)`

SetTargetSipCredentials sets TargetSipCredentials field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


