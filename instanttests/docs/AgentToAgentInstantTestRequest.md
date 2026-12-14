# AgentToAgentInstantTestRequest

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
**Direction** | Pointer to [**TestDirection**](TestDirection.md) |  | [optional] [default to "to-target"]
**Dscp** | Pointer to **string** | DSCP label. | [optional] [readonly] 
**DscpId** | Pointer to [**TestDscpId**](TestDscpId.md) |  | [optional] [default to "0"]
**Mss** | Pointer to **int32** | Maximum segment size, in bytes. | [optional] 
**NumPathTraces** | Pointer to **int32** | Number of path traces executed by the agent. | [optional] [default to 3]
**PathTraceMode** | Pointer to [**TestPathTraceMode**](TestPathTraceMode.md) |  | [optional] [default to "classic"]
**Port** | Pointer to **int32** | Target port. | [optional] [default to 49153]
**Protocol** | Pointer to [**AgentToAgentTestProtocol**](AgentToAgentTestProtocol.md) |  | [optional] [default to "tcp"]
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**TargetAgentId** | **string** | &#x60;agentId&#x60; of the target agent for the test. | 
**TargetAgentInterface** | Pointer to **string** | IP address of the target Enterprise Agent interface to use for the test. The value must match an address in the target agent&#39;s &#x60;ipAddresses&#x60; field returned by &#x60;GET /v7/agents&#x60;. This field is not supported for Cloud Agents or Enterprise Agent clusters. If omitted, the test does not select a specific target interface. | [optional] 
**ThroughputMeasurements** | Pointer to **bool** | Enable or disable throughput measurements. Throughput measurements cannot be enabled when the source or target of the test is a cloud agent. | [optional] [default to false]
**ThroughputDuration** | Pointer to **int32** | The throughput duration. | [optional] [default to 10000]
**ThroughputRate** | Pointer to **int32** | The throughput rate, only applicable for UDP protocol. | [optional] 
**FixedPacketRate** | Pointer to **int32** | Sets packets rate sent to measure the network in packets per second. | [optional] 
**Labels** | Pointer to **[]string** | A list of test label identifiers (get &#x60;labelId&#x60; from &#x60;/labels&#x60; endpoint). | [optional] 
**Tags** | Pointer to **[]string** | A list of test tag identifiers (get &#x60;id&#x60; from &#x60;/tags&#x60; endpoint). | [optional] 
**SharedWithAccounts** | Pointer to **[]string** | A list of account group identifiers that the test is shared with (get &#x60;aid&#x60; from &#x60;/account-groups&#x60; endpoint). | [optional] 
**Agents** | [**[]TestAgentWithSourceIpAddress**](TestAgentWithSourceIpAddress.md) | Agents assigned to the test. To select a source interface, set &#x60;sourceIpAddress&#x60; on the same object as its &#x60;agentId&#x60;. | 

## Methods

### NewAgentToAgentInstantTestRequest

`func NewAgentToAgentInstantTestRequest(targetAgentId string, agents []TestAgentWithSourceIpAddress) *AgentToAgentInstantTestRequest`

NewAgentToAgentInstantTestRequest instantiates a new AgentToAgentInstantTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentToAgentInstantTestRequestWithDefaults

`func NewAgentToAgentInstantTestRequestWithDefaults() *AgentToAgentInstantTestRequest`

NewAgentToAgentInstantTestRequestWithDefaults instantiates a new AgentToAgentInstantTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *AgentToAgentInstantTestRequest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *AgentToAgentInstantTestRequest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *AgentToAgentInstantTestRequest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *AgentToAgentInstantTestRequest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *AgentToAgentInstantTestRequest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *AgentToAgentInstantTestRequest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *AgentToAgentInstantTestRequest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *AgentToAgentInstantTestRequest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *AgentToAgentInstantTestRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AgentToAgentInstantTestRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AgentToAgentInstantTestRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AgentToAgentInstantTestRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *AgentToAgentInstantTestRequest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *AgentToAgentInstantTestRequest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *AgentToAgentInstantTestRequest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *AgentToAgentInstantTestRequest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *AgentToAgentInstantTestRequest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *AgentToAgentInstantTestRequest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *AgentToAgentInstantTestRequest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *AgentToAgentInstantTestRequest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *AgentToAgentInstantTestRequest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *AgentToAgentInstantTestRequest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *AgentToAgentInstantTestRequest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *AgentToAgentInstantTestRequest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *AgentToAgentInstantTestRequest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *AgentToAgentInstantTestRequest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *AgentToAgentInstantTestRequest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *AgentToAgentInstantTestRequest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *AgentToAgentInstantTestRequest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *AgentToAgentInstantTestRequest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *AgentToAgentInstantTestRequest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *AgentToAgentInstantTestRequest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *AgentToAgentInstantTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *AgentToAgentInstantTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *AgentToAgentInstantTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *AgentToAgentInstantTestRequest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *AgentToAgentInstantTestRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AgentToAgentInstantTestRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AgentToAgentInstantTestRequest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AgentToAgentInstantTestRequest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *AgentToAgentInstantTestRequest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AgentToAgentInstantTestRequest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AgentToAgentInstantTestRequest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AgentToAgentInstantTestRequest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetDirection

`func (o *AgentToAgentInstantTestRequest) GetDirection() TestDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *AgentToAgentInstantTestRequest) GetDirectionOk() (*TestDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *AgentToAgentInstantTestRequest) SetDirection(v TestDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *AgentToAgentInstantTestRequest) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetDscp

`func (o *AgentToAgentInstantTestRequest) GetDscp() string`

GetDscp returns the Dscp field if non-nil, zero value otherwise.

### GetDscpOk

`func (o *AgentToAgentInstantTestRequest) GetDscpOk() (*string, bool)`

GetDscpOk returns a tuple with the Dscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscp

`func (o *AgentToAgentInstantTestRequest) SetDscp(v string)`

SetDscp sets Dscp field to given value.

### HasDscp

`func (o *AgentToAgentInstantTestRequest) HasDscp() bool`

HasDscp returns a boolean if a field has been set.


### GetDscpId

`func (o *AgentToAgentInstantTestRequest) GetDscpId() TestDscpId`

GetDscpId returns the DscpId field if non-nil, zero value otherwise.

### GetDscpIdOk

`func (o *AgentToAgentInstantTestRequest) GetDscpIdOk() (*TestDscpId, bool)`

GetDscpIdOk returns a tuple with the DscpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscpId

`func (o *AgentToAgentInstantTestRequest) SetDscpId(v TestDscpId)`

SetDscpId sets DscpId field to given value.

### HasDscpId

`func (o *AgentToAgentInstantTestRequest) HasDscpId() bool`

HasDscpId returns a boolean if a field has been set.


### GetMss

`func (o *AgentToAgentInstantTestRequest) GetMss() int32`

GetMss returns the Mss field if non-nil, zero value otherwise.

### GetMssOk

`func (o *AgentToAgentInstantTestRequest) GetMssOk() (*int32, bool)`

GetMssOk returns a tuple with the Mss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMss

`func (o *AgentToAgentInstantTestRequest) SetMss(v int32)`

SetMss sets Mss field to given value.

### HasMss

`func (o *AgentToAgentInstantTestRequest) HasMss() bool`

HasMss returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *AgentToAgentInstantTestRequest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *AgentToAgentInstantTestRequest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *AgentToAgentInstantTestRequest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *AgentToAgentInstantTestRequest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *AgentToAgentInstantTestRequest) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *AgentToAgentInstantTestRequest) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *AgentToAgentInstantTestRequest) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *AgentToAgentInstantTestRequest) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetPort

`func (o *AgentToAgentInstantTestRequest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *AgentToAgentInstantTestRequest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *AgentToAgentInstantTestRequest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *AgentToAgentInstantTestRequest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetProtocol

`func (o *AgentToAgentInstantTestRequest) GetProtocol() AgentToAgentTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *AgentToAgentInstantTestRequest) GetProtocolOk() (*AgentToAgentTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *AgentToAgentInstantTestRequest) SetProtocol(v AgentToAgentTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *AgentToAgentInstantTestRequest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *AgentToAgentInstantTestRequest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *AgentToAgentInstantTestRequest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *AgentToAgentInstantTestRequest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *AgentToAgentInstantTestRequest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetTargetAgentId

`func (o *AgentToAgentInstantTestRequest) GetTargetAgentId() string`

GetTargetAgentId returns the TargetAgentId field if non-nil, zero value otherwise.

### GetTargetAgentIdOk

`func (o *AgentToAgentInstantTestRequest) GetTargetAgentIdOk() (*string, bool)`

GetTargetAgentIdOk returns a tuple with the TargetAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentId

`func (o *AgentToAgentInstantTestRequest) SetTargetAgentId(v string)`

SetTargetAgentId sets TargetAgentId field to given value.


### GetTargetAgentInterface

`func (o *AgentToAgentInstantTestRequest) GetTargetAgentInterface() string`

GetTargetAgentInterface returns the TargetAgentInterface field if non-nil, zero value otherwise.

### GetTargetAgentInterfaceOk

`func (o *AgentToAgentInstantTestRequest) GetTargetAgentInterfaceOk() (*string, bool)`

GetTargetAgentInterfaceOk returns a tuple with the TargetAgentInterface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentInterface

`func (o *AgentToAgentInstantTestRequest) SetTargetAgentInterface(v string)`

SetTargetAgentInterface sets TargetAgentInterface field to given value.

### HasTargetAgentInterface

`func (o *AgentToAgentInstantTestRequest) HasTargetAgentInterface() bool`

HasTargetAgentInterface returns a boolean if a field has been set.


### GetThroughputMeasurements

`func (o *AgentToAgentInstantTestRequest) GetThroughputMeasurements() bool`

GetThroughputMeasurements returns the ThroughputMeasurements field if non-nil, zero value otherwise.

### GetThroughputMeasurementsOk

`func (o *AgentToAgentInstantTestRequest) GetThroughputMeasurementsOk() (*bool, bool)`

GetThroughputMeasurementsOk returns a tuple with the ThroughputMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputMeasurements

`func (o *AgentToAgentInstantTestRequest) SetThroughputMeasurements(v bool)`

SetThroughputMeasurements sets ThroughputMeasurements field to given value.

### HasThroughputMeasurements

`func (o *AgentToAgentInstantTestRequest) HasThroughputMeasurements() bool`

HasThroughputMeasurements returns a boolean if a field has been set.


### GetThroughputDuration

`func (o *AgentToAgentInstantTestRequest) GetThroughputDuration() int32`

GetThroughputDuration returns the ThroughputDuration field if non-nil, zero value otherwise.

### GetThroughputDurationOk

`func (o *AgentToAgentInstantTestRequest) GetThroughputDurationOk() (*int32, bool)`

GetThroughputDurationOk returns a tuple with the ThroughputDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputDuration

`func (o *AgentToAgentInstantTestRequest) SetThroughputDuration(v int32)`

SetThroughputDuration sets ThroughputDuration field to given value.

### HasThroughputDuration

`func (o *AgentToAgentInstantTestRequest) HasThroughputDuration() bool`

HasThroughputDuration returns a boolean if a field has been set.


### GetThroughputRate

`func (o *AgentToAgentInstantTestRequest) GetThroughputRate() int32`

GetThroughputRate returns the ThroughputRate field if non-nil, zero value otherwise.

### GetThroughputRateOk

`func (o *AgentToAgentInstantTestRequest) GetThroughputRateOk() (*int32, bool)`

GetThroughputRateOk returns a tuple with the ThroughputRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputRate

`func (o *AgentToAgentInstantTestRequest) SetThroughputRate(v int32)`

SetThroughputRate sets ThroughputRate field to given value.

### HasThroughputRate

`func (o *AgentToAgentInstantTestRequest) HasThroughputRate() bool`

HasThroughputRate returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *AgentToAgentInstantTestRequest) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *AgentToAgentInstantTestRequest) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *AgentToAgentInstantTestRequest) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *AgentToAgentInstantTestRequest) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetLabels

`func (o *AgentToAgentInstantTestRequest) GetLabels() []string`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *AgentToAgentInstantTestRequest) GetLabelsOk() ([]string, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *AgentToAgentInstantTestRequest) SetLabels(v []string)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *AgentToAgentInstantTestRequest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *AgentToAgentInstantTestRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *AgentToAgentInstantTestRequest) GetTagsOk() ([]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *AgentToAgentInstantTestRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *AgentToAgentInstantTestRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *AgentToAgentInstantTestRequest) GetSharedWithAccounts() []string`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *AgentToAgentInstantTestRequest) GetSharedWithAccountsOk() ([]string, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *AgentToAgentInstantTestRequest) SetSharedWithAccounts(v []string)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *AgentToAgentInstantTestRequest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetAgents

`func (o *AgentToAgentInstantTestRequest) GetAgents() []TestAgentWithSourceIpAddress`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *AgentToAgentInstantTestRequest) GetAgentsOk() ([]TestAgentWithSourceIpAddress, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *AgentToAgentInstantTestRequest) SetAgents(v []TestAgentWithSourceIpAddress)`

SetAgents sets Agents field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


