# AgentToAgentInstantTest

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

## Methods

### NewAgentToAgentInstantTest

`func NewAgentToAgentInstantTest(targetAgentId string) *AgentToAgentInstantTest`

NewAgentToAgentInstantTest instantiates a new AgentToAgentInstantTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentToAgentInstantTestWithDefaults

`func NewAgentToAgentInstantTestWithDefaults() *AgentToAgentInstantTest`

NewAgentToAgentInstantTestWithDefaults instantiates a new AgentToAgentInstantTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *AgentToAgentInstantTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *AgentToAgentInstantTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *AgentToAgentInstantTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *AgentToAgentInstantTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *AgentToAgentInstantTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *AgentToAgentInstantTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *AgentToAgentInstantTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *AgentToAgentInstantTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *AgentToAgentInstantTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *AgentToAgentInstantTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *AgentToAgentInstantTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *AgentToAgentInstantTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *AgentToAgentInstantTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *AgentToAgentInstantTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *AgentToAgentInstantTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *AgentToAgentInstantTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *AgentToAgentInstantTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *AgentToAgentInstantTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *AgentToAgentInstantTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *AgentToAgentInstantTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *AgentToAgentInstantTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *AgentToAgentInstantTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *AgentToAgentInstantTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *AgentToAgentInstantTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *AgentToAgentInstantTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *AgentToAgentInstantTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *AgentToAgentInstantTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *AgentToAgentInstantTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *AgentToAgentInstantTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *AgentToAgentInstantTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *AgentToAgentInstantTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *AgentToAgentInstantTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *AgentToAgentInstantTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *AgentToAgentInstantTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *AgentToAgentInstantTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *AgentToAgentInstantTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *AgentToAgentInstantTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AgentToAgentInstantTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AgentToAgentInstantTest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *AgentToAgentInstantTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *AgentToAgentInstantTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AgentToAgentInstantTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AgentToAgentInstantTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AgentToAgentInstantTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *AgentToAgentInstantTest) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *AgentToAgentInstantTest) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *AgentToAgentInstantTest) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *AgentToAgentInstantTest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *AgentToAgentInstantTest) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *AgentToAgentInstantTest) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *AgentToAgentInstantTest) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *AgentToAgentInstantTest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *AgentToAgentInstantTest) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *AgentToAgentInstantTest) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *AgentToAgentInstantTest) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *AgentToAgentInstantTest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetDirection

`func (o *AgentToAgentInstantTest) GetDirection() TestDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *AgentToAgentInstantTest) GetDirectionOk() (*TestDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *AgentToAgentInstantTest) SetDirection(v TestDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *AgentToAgentInstantTest) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetDscp

`func (o *AgentToAgentInstantTest) GetDscp() string`

GetDscp returns the Dscp field if non-nil, zero value otherwise.

### GetDscpOk

`func (o *AgentToAgentInstantTest) GetDscpOk() (*string, bool)`

GetDscpOk returns a tuple with the Dscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscp

`func (o *AgentToAgentInstantTest) SetDscp(v string)`

SetDscp sets Dscp field to given value.

### HasDscp

`func (o *AgentToAgentInstantTest) HasDscp() bool`

HasDscp returns a boolean if a field has been set.


### GetDscpId

`func (o *AgentToAgentInstantTest) GetDscpId() TestDscpId`

GetDscpId returns the DscpId field if non-nil, zero value otherwise.

### GetDscpIdOk

`func (o *AgentToAgentInstantTest) GetDscpIdOk() (*TestDscpId, bool)`

GetDscpIdOk returns a tuple with the DscpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscpId

`func (o *AgentToAgentInstantTest) SetDscpId(v TestDscpId)`

SetDscpId sets DscpId field to given value.

### HasDscpId

`func (o *AgentToAgentInstantTest) HasDscpId() bool`

HasDscpId returns a boolean if a field has been set.


### GetMss

`func (o *AgentToAgentInstantTest) GetMss() int32`

GetMss returns the Mss field if non-nil, zero value otherwise.

### GetMssOk

`func (o *AgentToAgentInstantTest) GetMssOk() (*int32, bool)`

GetMssOk returns a tuple with the Mss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMss

`func (o *AgentToAgentInstantTest) SetMss(v int32)`

SetMss sets Mss field to given value.

### HasMss

`func (o *AgentToAgentInstantTest) HasMss() bool`

HasMss returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *AgentToAgentInstantTest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *AgentToAgentInstantTest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *AgentToAgentInstantTest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *AgentToAgentInstantTest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *AgentToAgentInstantTest) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *AgentToAgentInstantTest) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *AgentToAgentInstantTest) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *AgentToAgentInstantTest) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetPort

`func (o *AgentToAgentInstantTest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *AgentToAgentInstantTest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *AgentToAgentInstantTest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *AgentToAgentInstantTest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetProtocol

`func (o *AgentToAgentInstantTest) GetProtocol() AgentToAgentTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *AgentToAgentInstantTest) GetProtocolOk() (*AgentToAgentTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *AgentToAgentInstantTest) SetProtocol(v AgentToAgentTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *AgentToAgentInstantTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *AgentToAgentInstantTest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *AgentToAgentInstantTest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *AgentToAgentInstantTest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *AgentToAgentInstantTest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetTargetAgentId

`func (o *AgentToAgentInstantTest) GetTargetAgentId() string`

GetTargetAgentId returns the TargetAgentId field if non-nil, zero value otherwise.

### GetTargetAgentIdOk

`func (o *AgentToAgentInstantTest) GetTargetAgentIdOk() (*string, bool)`

GetTargetAgentIdOk returns a tuple with the TargetAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentId

`func (o *AgentToAgentInstantTest) SetTargetAgentId(v string)`

SetTargetAgentId sets TargetAgentId field to given value.


### GetTargetAgentInterface

`func (o *AgentToAgentInstantTest) GetTargetAgentInterface() string`

GetTargetAgentInterface returns the TargetAgentInterface field if non-nil, zero value otherwise.

### GetTargetAgentInterfaceOk

`func (o *AgentToAgentInstantTest) GetTargetAgentInterfaceOk() (*string, bool)`

GetTargetAgentInterfaceOk returns a tuple with the TargetAgentInterface field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentInterface

`func (o *AgentToAgentInstantTest) SetTargetAgentInterface(v string)`

SetTargetAgentInterface sets TargetAgentInterface field to given value.

### HasTargetAgentInterface

`func (o *AgentToAgentInstantTest) HasTargetAgentInterface() bool`

HasTargetAgentInterface returns a boolean if a field has been set.


### GetThroughputMeasurements

`func (o *AgentToAgentInstantTest) GetThroughputMeasurements() bool`

GetThroughputMeasurements returns the ThroughputMeasurements field if non-nil, zero value otherwise.

### GetThroughputMeasurementsOk

`func (o *AgentToAgentInstantTest) GetThroughputMeasurementsOk() (*bool, bool)`

GetThroughputMeasurementsOk returns a tuple with the ThroughputMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputMeasurements

`func (o *AgentToAgentInstantTest) SetThroughputMeasurements(v bool)`

SetThroughputMeasurements sets ThroughputMeasurements field to given value.

### HasThroughputMeasurements

`func (o *AgentToAgentInstantTest) HasThroughputMeasurements() bool`

HasThroughputMeasurements returns a boolean if a field has been set.


### GetThroughputDuration

`func (o *AgentToAgentInstantTest) GetThroughputDuration() int32`

GetThroughputDuration returns the ThroughputDuration field if non-nil, zero value otherwise.

### GetThroughputDurationOk

`func (o *AgentToAgentInstantTest) GetThroughputDurationOk() (*int32, bool)`

GetThroughputDurationOk returns a tuple with the ThroughputDuration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputDuration

`func (o *AgentToAgentInstantTest) SetThroughputDuration(v int32)`

SetThroughputDuration sets ThroughputDuration field to given value.

### HasThroughputDuration

`func (o *AgentToAgentInstantTest) HasThroughputDuration() bool`

HasThroughputDuration returns a boolean if a field has been set.


### GetThroughputRate

`func (o *AgentToAgentInstantTest) GetThroughputRate() int32`

GetThroughputRate returns the ThroughputRate field if non-nil, zero value otherwise.

### GetThroughputRateOk

`func (o *AgentToAgentInstantTest) GetThroughputRateOk() (*int32, bool)`

GetThroughputRateOk returns a tuple with the ThroughputRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughputRate

`func (o *AgentToAgentInstantTest) SetThroughputRate(v int32)`

SetThroughputRate sets ThroughputRate field to given value.

### HasThroughputRate

`func (o *AgentToAgentInstantTest) HasThroughputRate() bool`

HasThroughputRate returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *AgentToAgentInstantTest) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *AgentToAgentInstantTest) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *AgentToAgentInstantTest) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *AgentToAgentInstantTest) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


