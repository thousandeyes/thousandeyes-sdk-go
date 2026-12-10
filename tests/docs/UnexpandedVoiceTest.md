# UnexpandedVoiceTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | [**TestInterval**](TestInterval.md) |  | [default to TESTINTERVAL__60]
**AlertsEnabled** | Pointer to **bool** | Indicates if alerts are enabled. | [optional] 
**Enabled** | Pointer to **bool** | Test is enabled. | [optional] [default to true]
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
**BgpMeasurements** | Pointer to **bool** | Set to &#x60;true&#x60; to enable bgp measurements. | [optional] [default to true]
**UsePublicBgp** | Pointer to **bool** | Indicate if all available public BGP monitors should be used, when ommited defaults to &#x60;bgpMeasurements&#x60; value. | [optional] [default to true]

## Methods

### NewUnexpandedVoiceTest

`func NewUnexpandedVoiceTest(interval TestInterval, targetAgentId string) *UnexpandedVoiceTest`

NewUnexpandedVoiceTest instantiates a new UnexpandedVoiceTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnexpandedVoiceTestWithDefaults

`func NewUnexpandedVoiceTestWithDefaults() *UnexpandedVoiceTest`

NewUnexpandedVoiceTestWithDefaults instantiates a new UnexpandedVoiceTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *UnexpandedVoiceTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *UnexpandedVoiceTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *UnexpandedVoiceTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.


### GetAlertsEnabled

`func (o *UnexpandedVoiceTest) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *UnexpandedVoiceTest) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *UnexpandedVoiceTest) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *UnexpandedVoiceTest) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetEnabled

`func (o *UnexpandedVoiceTest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UnexpandedVoiceTest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UnexpandedVoiceTest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UnexpandedVoiceTest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetCreatedBy

`func (o *UnexpandedVoiceTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *UnexpandedVoiceTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *UnexpandedVoiceTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *UnexpandedVoiceTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *UnexpandedVoiceTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *UnexpandedVoiceTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *UnexpandedVoiceTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *UnexpandedVoiceTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *UnexpandedVoiceTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UnexpandedVoiceTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UnexpandedVoiceTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UnexpandedVoiceTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *UnexpandedVoiceTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *UnexpandedVoiceTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *UnexpandedVoiceTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *UnexpandedVoiceTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *UnexpandedVoiceTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *UnexpandedVoiceTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *UnexpandedVoiceTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *UnexpandedVoiceTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *UnexpandedVoiceTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *UnexpandedVoiceTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *UnexpandedVoiceTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *UnexpandedVoiceTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *UnexpandedVoiceTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *UnexpandedVoiceTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *UnexpandedVoiceTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *UnexpandedVoiceTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *UnexpandedVoiceTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *UnexpandedVoiceTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *UnexpandedVoiceTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *UnexpandedVoiceTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *UnexpandedVoiceTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *UnexpandedVoiceTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *UnexpandedVoiceTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *UnexpandedVoiceTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *UnexpandedVoiceTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UnexpandedVoiceTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UnexpandedVoiceTest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *UnexpandedVoiceTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *UnexpandedVoiceTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *UnexpandedVoiceTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *UnexpandedVoiceTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *UnexpandedVoiceTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetCodec

`func (o *UnexpandedVoiceTest) GetCodec() string`

GetCodec returns the Codec field if non-nil, zero value otherwise.

### GetCodecOk

`func (o *UnexpandedVoiceTest) GetCodecOk() (*string, bool)`

GetCodecOk returns a tuple with the Codec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodec

`func (o *UnexpandedVoiceTest) SetCodec(v string)`

SetCodec sets Codec field to given value.

### HasCodec

`func (o *UnexpandedVoiceTest) HasCodec() bool`

HasCodec returns a boolean if a field has been set.


### GetCodecId

`func (o *UnexpandedVoiceTest) GetCodecId() string`

GetCodecId returns the CodecId field if non-nil, zero value otherwise.

### GetCodecIdOk

`func (o *UnexpandedVoiceTest) GetCodecIdOk() (*string, bool)`

GetCodecIdOk returns a tuple with the CodecId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodecId

`func (o *UnexpandedVoiceTest) SetCodecId(v string)`

SetCodecId sets CodecId field to given value.

### HasCodecId

`func (o *UnexpandedVoiceTest) HasCodecId() bool`

HasCodecId returns a boolean if a field has been set.


### GetDscp

`func (o *UnexpandedVoiceTest) GetDscp() string`

GetDscp returns the Dscp field if non-nil, zero value otherwise.

### GetDscpOk

`func (o *UnexpandedVoiceTest) GetDscpOk() (*string, bool)`

GetDscpOk returns a tuple with the Dscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscp

`func (o *UnexpandedVoiceTest) SetDscp(v string)`

SetDscp sets Dscp field to given value.

### HasDscp

`func (o *UnexpandedVoiceTest) HasDscp() bool`

HasDscp returns a boolean if a field has been set.


### GetDscpId

`func (o *UnexpandedVoiceTest) GetDscpId() TestDscpId`

GetDscpId returns the DscpId field if non-nil, zero value otherwise.

### GetDscpIdOk

`func (o *UnexpandedVoiceTest) GetDscpIdOk() (*TestDscpId, bool)`

GetDscpIdOk returns a tuple with the DscpId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscpId

`func (o *UnexpandedVoiceTest) SetDscpId(v TestDscpId)`

SetDscpId sets DscpId field to given value.

### HasDscpId

`func (o *UnexpandedVoiceTest) HasDscpId() bool`

HasDscpId returns a boolean if a field has been set.


### GetDuration

`func (o *UnexpandedVoiceTest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *UnexpandedVoiceTest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *UnexpandedVoiceTest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *UnexpandedVoiceTest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetJitterBuffer

`func (o *UnexpandedVoiceTest) GetJitterBuffer() int32`

GetJitterBuffer returns the JitterBuffer field if non-nil, zero value otherwise.

### GetJitterBufferOk

`func (o *UnexpandedVoiceTest) GetJitterBufferOk() (*int32, bool)`

GetJitterBufferOk returns a tuple with the JitterBuffer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetJitterBuffer

`func (o *UnexpandedVoiceTest) SetJitterBuffer(v int32)`

SetJitterBuffer sets JitterBuffer field to given value.

### HasJitterBuffer

`func (o *UnexpandedVoiceTest) HasJitterBuffer() bool`

HasJitterBuffer returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *UnexpandedVoiceTest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *UnexpandedVoiceTest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *UnexpandedVoiceTest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *UnexpandedVoiceTest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPort

`func (o *UnexpandedVoiceTest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *UnexpandedVoiceTest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *UnexpandedVoiceTest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *UnexpandedVoiceTest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *UnexpandedVoiceTest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *UnexpandedVoiceTest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *UnexpandedVoiceTest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *UnexpandedVoiceTest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetTargetAgentId

`func (o *UnexpandedVoiceTest) GetTargetAgentId() string`

GetTargetAgentId returns the TargetAgentId field if non-nil, zero value otherwise.

### GetTargetAgentIdOk

`func (o *UnexpandedVoiceTest) GetTargetAgentIdOk() (*string, bool)`

GetTargetAgentIdOk returns a tuple with the TargetAgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetAgentId

`func (o *UnexpandedVoiceTest) SetTargetAgentId(v string)`

SetTargetAgentId sets TargetAgentId field to given value.


### GetBgpMeasurements

`func (o *UnexpandedVoiceTest) GetBgpMeasurements() bool`

GetBgpMeasurements returns the BgpMeasurements field if non-nil, zero value otherwise.

### GetBgpMeasurementsOk

`func (o *UnexpandedVoiceTest) GetBgpMeasurementsOk() (*bool, bool)`

GetBgpMeasurementsOk returns a tuple with the BgpMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBgpMeasurements

`func (o *UnexpandedVoiceTest) SetBgpMeasurements(v bool)`

SetBgpMeasurements sets BgpMeasurements field to given value.

### HasBgpMeasurements

`func (o *UnexpandedVoiceTest) HasBgpMeasurements() bool`

HasBgpMeasurements returns a boolean if a field has been set.


### GetUsePublicBgp

`func (o *UnexpandedVoiceTest) GetUsePublicBgp() bool`

GetUsePublicBgp returns the UsePublicBgp field if non-nil, zero value otherwise.

### GetUsePublicBgpOk

`func (o *UnexpandedVoiceTest) GetUsePublicBgpOk() (*bool, bool)`

GetUsePublicBgpOk returns a tuple with the UsePublicBgp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsePublicBgp

`func (o *UnexpandedVoiceTest) SetUsePublicBgp(v bool)`

SetUsePublicBgp sets UsePublicBgp field to given value.

### HasUsePublicBgp

`func (o *UnexpandedVoiceTest) HasUsePublicBgp() bool`

HasUsePublicBgp returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


