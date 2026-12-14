# VoiceInstantTestResponse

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
**Agents** | Pointer to [**[]TestAgentResponse**](TestAgentResponse.md) | Contains list of agents. | [optional] 

## Methods

### NewVoiceInstantTestResponse

`func NewVoiceInstantTestResponse(targetAgentId string) *VoiceInstantTestResponse`

NewVoiceInstantTestResponse instantiates a new VoiceInstantTestResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVoiceInstantTestResponseWithDefaults

`func NewVoiceInstantTestResponseWithDefaults() *VoiceInstantTestResponse`

NewVoiceInstantTestResponseWithDefaults instantiates a new VoiceInstantTestResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *VoiceInstantTestResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *VoiceInstantTestResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *VoiceInstantTestResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *VoiceInstantTestResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *VoiceInstantTestResponse) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *VoiceInstantTestResponse) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *VoiceInstantTestResponse) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *VoiceInstantTestResponse) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *VoiceInstantTestResponse) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *VoiceInstantTestResponse) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *VoiceInstantTestResponse) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *VoiceInstantTestResponse) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *VoiceInstantTestResponse) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *VoiceInstantTestResponse) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *VoiceInstantTestResponse) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *VoiceInstantTestResponse) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *VoiceInstantTestResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *VoiceInstantTestResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *VoiceInstantTestResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *VoiceInstantTestResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *VoiceInstantTestResponse) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *VoiceInstantTestResponse) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *VoiceInstantTestResponse) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *VoiceInstantTestResponse) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *VoiceInstantTestResponse) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *VoiceInstantTestResponse) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *VoiceInstantTestResponse) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *VoiceInstantTestResponse) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *VoiceInstantTestResponse) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *VoiceInstantTestResponse) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *VoiceInstantTestResponse) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *VoiceInstantTestResponse) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *VoiceInstantTestResponse) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *VoiceInstantTestResponse) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *VoiceInstantTestResponse) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *VoiceInstantTestResponse) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *VoiceInstantTestResponse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *VoiceInstantTestResponse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *VoiceInstantTestResponse) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *VoiceInstantTestResponse) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *VoiceInstantTestResponse) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *VoiceInstantTestResponse) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *VoiceInstantTestResponse) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *VoiceInstantTestResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *VoiceInstantTestResponse) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *VoiceInstantTestResponse) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *VoiceInstantTestResponse) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *VoiceInstantTestResponse) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *VoiceInstantTestResponse) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *VoiceInstantTestResponse) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *VoiceInstantTestResponse) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *VoiceInstantTestResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *VoiceInstantTestResponse) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *VoiceInstantTestResponse) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *VoiceInstantTestResponse) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *VoiceInstantTestResponse) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetCodec

`func (o *VoiceInstantTestResponse) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *VoiceInstantTestResponse) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *VoiceInstantTestResponse) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *VoiceInstantTestResponse) HasCodec() bool`

HasCodec returns a boolean if a field has been set.


### GetCodecId

`func (o *VoiceInstantTestResponse) GetCodecId() string`

GetCodecId returns the CodecId field if non-nil, zero value otherwise.

### GetCodecIdOk

`func (o *VoiceInstantTestResponse) GetCodecIdOk() (*string, bool)`

GetCodecIdOk returns a tuple with the CodecId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodecId

`func (o *VoiceInstantTestResponse) SetCodecId(v string)`

SetCodecId sets CodecId field to given value.

### HasCodecId

`func (o *VoiceInstantTestResponse) HasCodecId() bool`

HasCodecId returns a boolean if a field has been set.


### GetDscp

`func (o *VoiceInstantTestResponse) GetDscp() string`

GetDscp returns the Dscp field if non-nil, zero value otherwise.

### GetDscpOk

`func (o *VoiceInstantTestResponse) GetDscpOk() (*string, bool)`

GetDscpOk returns a tuple with the Dscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscp

`func (o *VoiceInstantTestResponse) SetDscp(v string)`

SetDscp sets Dscp field to given value.

### HasDscp

`func (o *VoiceInstantTestResponse) HasDscp() bool`

HasDscp returns a boolean if a field has been set.


### GetDscpId

`func (o *VoiceInstantTestResponse) GetDscpId() TestDscpId`

GetDscpId returns the DscpId field if non-nil, zero value otherwise.

### GetDscpIdOk

`func (o *VoiceInstantTestResponse) GetDscpIdOk() (*TestDscpId, bool)`

GetDscpIdOk returns a tuple with the DscpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscpId

`func (o *VoiceInstantTestResponse) SetDscpId(v TestDscpId)`

SetDscpId sets DscpId field to given value.

### HasDscpId

`func (o *VoiceInstantTestResponse) HasDscpId() bool`

HasDscpId returns a boolean if a field has been set.


### GetDuration

`func (o *VoiceInstantTestResponse) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *VoiceInstantTestResponse) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *VoiceInstantTestResponse) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *VoiceInstantTestResponse) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetJitterBuffer

`func (o *VoiceInstantTestResponse) GetJitterBuffer() int32`

GetJitterBuffer returns the JitterBuffer field if non-nil, zero value otherwise.

### GetJitterBufferOk

`func (o *VoiceInstantTestResponse) GetJitterBufferOk() (*int32, bool)`

GetJitterBufferOk returns a tuple with the JitterBuffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitterBuffer

`func (o *VoiceInstantTestResponse) SetJitterBuffer(v int32)`

SetJitterBuffer sets JitterBuffer field to given value.

### HasJitterBuffer

`func (o *VoiceInstantTestResponse) HasJitterBuffer() bool`

HasJitterBuffer returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *VoiceInstantTestResponse) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *VoiceInstantTestResponse) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *VoiceInstantTestResponse) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *VoiceInstantTestResponse) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPort

`func (o *VoiceInstantTestResponse) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *VoiceInstantTestResponse) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *VoiceInstantTestResponse) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *VoiceInstantTestResponse) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *VoiceInstantTestResponse) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *VoiceInstantTestResponse) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *VoiceInstantTestResponse) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *VoiceInstantTestResponse) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetTargetAgentId

`func (o *VoiceInstantTestResponse) GetTargetAgentId() string`

GetTargetAgentId returns the TargetAgentId field if non-nil, zero value otherwise.

### GetTargetAgentIdOk

`func (o *VoiceInstantTestResponse) GetTargetAgentIdOk() (*string, bool)`

GetTargetAgentIdOk returns a tuple with the TargetAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentId

`func (o *VoiceInstantTestResponse) SetTargetAgentId(v string)`

SetTargetAgentId sets TargetAgentId field to given value.


### GetAgents

`func (o *VoiceInstantTestResponse) GetAgents() []TestAgentResponse`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *VoiceInstantTestResponse) GetAgentsOk() ([]TestAgentResponse, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *VoiceInstantTestResponse) SetAgents(v []TestAgentResponse)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *VoiceInstantTestResponse) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


