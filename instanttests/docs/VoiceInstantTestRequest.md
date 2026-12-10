# VoiceInstantTestRequest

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
**Codec** | Pointer to **string** | Codec label | [optional] [readonly] 
**CodecId** | Pointer to **string** | Codec identifier for the RTP stream. Valid values:  * &#x60;0&#x60;: G.711 @ 64 Kbps * &#x60;1&#x60;: G.722.1 @ 24 Kbps (WB) * &#x60;2&#x60;: G.722.1 @ 32 Kbps (WB) * &#x60;3&#x60;: G.726 @ 32 Kbps * &#x60;4&#x60;: G.723.1 @ 6.4 Kbps * &#x60;5&#x60;: G.729a @ 8 Kbps * &#x60;6&#x60;: RTAudio @ 45 Kbps (WB) * &#x60;7&#x60;: RTAudio @ 27.8 Kbps * &#x60;8&#x60;: SILK @ 36 Kbps (WB) * &#x60;9&#x60;: G.722 @ 64 Kbps (WB)  | [optional] 
**Dscp** | Pointer to **string** | DSCP label. | [optional] [readonly] 
**DscpId** | Pointer to [**TestDscpId**](TestDscpId.md) |  | [optional] [default to "0"]
**Duration** | Pointer to **int32** | Duration of the test in seconds. | [optional] [default to 5]
**JitterBuffer** | Pointer to **int32** | De-jitter buffer size in seconds. | [optional] [default to 40]
**NumPathTraces** | Pointer to **int32** | Number of path traces executed by the agent. | [optional] [default to 3]
**Port** | Pointer to **int32** | Port number for the chosen protocol. | [optional] 
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**TargetAgentId** | **string** | Agent ID of the target agent for the test. | 
**Labels** | Pointer to **[]string** | A list of test label identifiers (get &#x60;labelId&#x60; from &#x60;/labels&#x60; endpoint). | [optional] 
**Tags** | Pointer to **[]string** | A list of test tag identifiers (get &#x60;id&#x60; from &#x60;/tags&#x60; endpoint). | [optional] 
**SharedWithAccounts** | Pointer to **[]string** | A list of account group identifiers that the test is shared with (get &#x60;aid&#x60; from &#x60;/account-groups&#x60; endpoint). | [optional] 
**Agents** | [**[]TestAgentWithSourceIpAddress**](TestAgentWithSourceIpAddress.md) | Agents assigned to the test. To select a source interface, set &#x60;sourceIpAddress&#x60; on the same object as its &#x60;agentId&#x60;. | 

## Methods

### NewVoiceInstantTestRequest

`func NewVoiceInstantTestRequest(targetAgentId string, agents []TestAgentWithSourceIpAddress) *VoiceInstantTestRequest`

NewVoiceInstantTestRequest instantiates a new VoiceInstantTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoiceInstantTestRequestWithDefaults

`func NewVoiceInstantTestRequestWithDefaults() *VoiceInstantTestRequest`

NewVoiceInstantTestRequestWithDefaults instantiates a new VoiceInstantTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *VoiceInstantTestRequest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *VoiceInstantTestRequest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *VoiceInstantTestRequest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *VoiceInstantTestRequest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *VoiceInstantTestRequest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *VoiceInstantTestRequest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *VoiceInstantTestRequest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *VoiceInstantTestRequest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *VoiceInstantTestRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *VoiceInstantTestRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *VoiceInstantTestRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *VoiceInstantTestRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *VoiceInstantTestRequest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *VoiceInstantTestRequest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *VoiceInstantTestRequest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *VoiceInstantTestRequest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *VoiceInstantTestRequest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *VoiceInstantTestRequest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *VoiceInstantTestRequest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *VoiceInstantTestRequest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *VoiceInstantTestRequest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *VoiceInstantTestRequest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *VoiceInstantTestRequest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *VoiceInstantTestRequest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *VoiceInstantTestRequest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *VoiceInstantTestRequest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *VoiceInstantTestRequest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *VoiceInstantTestRequest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *VoiceInstantTestRequest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *VoiceInstantTestRequest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *VoiceInstantTestRequest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *VoiceInstantTestRequest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *VoiceInstantTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *VoiceInstantTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *VoiceInstantTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *VoiceInstantTestRequest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *VoiceInstantTestRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *VoiceInstantTestRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *VoiceInstantTestRequest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *VoiceInstantTestRequest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *VoiceInstantTestRequest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *VoiceInstantTestRequest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *VoiceInstantTestRequest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *VoiceInstantTestRequest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetCodec

`func (o *VoiceInstantTestRequest) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *VoiceInstantTestRequest) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *VoiceInstantTestRequest) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *VoiceInstantTestRequest) HasCodec() bool`

HasCodec returns a boolean if a field has been set.


### GetCodecId

`func (o *VoiceInstantTestRequest) GetCodecId() string`

GetCodecId returns the CodecId field if non-nil, zero value otherwise.

### GetCodecIdOk

`func (o *VoiceInstantTestRequest) GetCodecIdOk() (*string, bool)`

GetCodecIdOk returns a tuple with the CodecId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodecId

`func (o *VoiceInstantTestRequest) SetCodecId(v string)`

SetCodecId sets CodecId field to given value.

### HasCodecId

`func (o *VoiceInstantTestRequest) HasCodecId() bool`

HasCodecId returns a boolean if a field has been set.


### GetDscp

`func (o *VoiceInstantTestRequest) GetDscp() string`

GetDscp returns the Dscp field if non-nil, zero value otherwise.

### GetDscpOk

`func (o *VoiceInstantTestRequest) GetDscpOk() (*string, bool)`

GetDscpOk returns a tuple with the Dscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscp

`func (o *VoiceInstantTestRequest) SetDscp(v string)`

SetDscp sets Dscp field to given value.

### HasDscp

`func (o *VoiceInstantTestRequest) HasDscp() bool`

HasDscp returns a boolean if a field has been set.


### GetDscpId

`func (o *VoiceInstantTestRequest) GetDscpId() TestDscpId`

GetDscpId returns the DscpId field if non-nil, zero value otherwise.

### GetDscpIdOk

`func (o *VoiceInstantTestRequest) GetDscpIdOk() (*TestDscpId, bool)`

GetDscpIdOk returns a tuple with the DscpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscpId

`func (o *VoiceInstantTestRequest) SetDscpId(v TestDscpId)`

SetDscpId sets DscpId field to given value.

### HasDscpId

`func (o *VoiceInstantTestRequest) HasDscpId() bool`

HasDscpId returns a boolean if a field has been set.


### GetDuration

`func (o *VoiceInstantTestRequest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *VoiceInstantTestRequest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *VoiceInstantTestRequest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *VoiceInstantTestRequest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetJitterBuffer

`func (o *VoiceInstantTestRequest) GetJitterBuffer() int32`

GetJitterBuffer returns the JitterBuffer field if non-nil, zero value otherwise.

### GetJitterBufferOk

`func (o *VoiceInstantTestRequest) GetJitterBufferOk() (*int32, bool)`

GetJitterBufferOk returns a tuple with the JitterBuffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitterBuffer

`func (o *VoiceInstantTestRequest) SetJitterBuffer(v int32)`

SetJitterBuffer sets JitterBuffer field to given value.

### HasJitterBuffer

`func (o *VoiceInstantTestRequest) HasJitterBuffer() bool`

HasJitterBuffer returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *VoiceInstantTestRequest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *VoiceInstantTestRequest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *VoiceInstantTestRequest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *VoiceInstantTestRequest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPort

`func (o *VoiceInstantTestRequest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *VoiceInstantTestRequest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *VoiceInstantTestRequest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *VoiceInstantTestRequest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *VoiceInstantTestRequest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *VoiceInstantTestRequest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *VoiceInstantTestRequest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *VoiceInstantTestRequest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetTargetAgentId

`func (o *VoiceInstantTestRequest) GetTargetAgentId() string`

GetTargetAgentId returns the TargetAgentId field if non-nil, zero value otherwise.

### GetTargetAgentIdOk

`func (o *VoiceInstantTestRequest) GetTargetAgentIdOk() (*string, bool)`

GetTargetAgentIdOk returns a tuple with the TargetAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentId

`func (o *VoiceInstantTestRequest) SetTargetAgentId(v string)`

SetTargetAgentId sets TargetAgentId field to given value.


### GetLabels

`func (o *VoiceInstantTestRequest) GetLabels() []string`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *VoiceInstantTestRequest) GetLabelsOk() ([]string, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *VoiceInstantTestRequest) SetLabels(v []string)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *VoiceInstantTestRequest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *VoiceInstantTestRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *VoiceInstantTestRequest) GetTagsOk() ([]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *VoiceInstantTestRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *VoiceInstantTestRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *VoiceInstantTestRequest) GetSharedWithAccounts() []string`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *VoiceInstantTestRequest) GetSharedWithAccountsOk() ([]string, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *VoiceInstantTestRequest) SetSharedWithAccounts(v []string)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *VoiceInstantTestRequest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetAgents

`func (o *VoiceInstantTestRequest) GetAgents() []TestAgentWithSourceIpAddress`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *VoiceInstantTestRequest) GetAgentsOk() ([]TestAgentWithSourceIpAddress, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *VoiceInstantTestRequest) SetAgents(v []TestAgentWithSourceIpAddress)`

SetAgents sets Agents field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


