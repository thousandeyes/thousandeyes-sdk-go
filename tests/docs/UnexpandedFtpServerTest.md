# UnexpandedFtpServerTest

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
**BandwidthMeasurements** | Pointer to **bool** | Set to &#x60;true&#x60; to enable bandwidth measurements, only applies to Enterprise agents assigned to the test. | [optional] 
**DownloadLimit** | Pointer to **int32** | Specify maximum number of bytes to download from the target object. | [optional] 
**FtpTargetTime** | Pointer to **int32** | Target time for operation completion; specified in milliseconds. | [optional] 
**FtpTimeLimit** | Pointer to **int32** | Set the time limit for the test in seconds. | [optional] [default to 10]
**MtuMeasurements** | Pointer to **bool** | Set &#x60;true&#x60; to measure MTU sizes on network from agents to the target. | [optional] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**NumPathTraces** | Pointer to **int32** | Number of path traces executed by the agent. | [optional] [default to 3]
**Password** | Pointer to **string** | Password for Basic/NTLM authentication. | [optional] 
**PathTraceMode** | Pointer to [**TestPathTraceMode**](TestPathTraceMode.md) |  | [optional] [default to "classic"]
**ProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**Protocol** | Pointer to [**TestProtocol**](TestProtocol.md) |  | [optional] [default to "tcp"]
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**RequestType** | [**FtpServerRequestType**](FtpServerRequestType.md) |  | 
**Url** | **string** | Target for the test. | 
**UseActiveFtp** | Pointer to **bool** | Explicitly set the flag to use active FTP. | [optional] [default to false]
**UseExplicitFtps** | Pointer to **bool** | Use explicit FTPS (ftp over SSL). By default, tests will autodetect when it is appropriate to use FTPS. | [optional] 
**Username** | **string** | Username for Basic/NTLM authentication. | 
**FixedPacketRate** | Pointer to **int32** | Sets packets rate sent to measure the network in packets per second. | [optional] 
**Ipv6Policy** | Pointer to [**TestIpv6Policy**](TestIpv6Policy.md) |  | [optional] [default to "use-agent-policy"]
**BgpMeasurements** | Pointer to **bool** | Set to &#x60;true&#x60; to enable bgp measurements. | [optional] [default to true]
**UsePublicBgp** | Pointer to **bool** | Indicate if all available public BGP monitors should be used, when ommited defaults to &#x60;bgpMeasurements&#x60; value. | [optional] [default to true]

## Methods

### NewUnexpandedFtpServerTest

`func NewUnexpandedFtpServerTest(interval TestInterval, requestType FtpServerRequestType, url string, username string) *UnexpandedFtpServerTest`

NewUnexpandedFtpServerTest instantiates a new UnexpandedFtpServerTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnexpandedFtpServerTestWithDefaults

`func NewUnexpandedFtpServerTestWithDefaults() *UnexpandedFtpServerTest`

NewUnexpandedFtpServerTestWithDefaults instantiates a new UnexpandedFtpServerTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *UnexpandedFtpServerTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *UnexpandedFtpServerTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *UnexpandedFtpServerTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.


### GetAlertsEnabled

`func (o *UnexpandedFtpServerTest) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *UnexpandedFtpServerTest) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *UnexpandedFtpServerTest) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *UnexpandedFtpServerTest) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetEnabled

`func (o *UnexpandedFtpServerTest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UnexpandedFtpServerTest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UnexpandedFtpServerTest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UnexpandedFtpServerTest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetCreatedBy

`func (o *UnexpandedFtpServerTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *UnexpandedFtpServerTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *UnexpandedFtpServerTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *UnexpandedFtpServerTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *UnexpandedFtpServerTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *UnexpandedFtpServerTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *UnexpandedFtpServerTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *UnexpandedFtpServerTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *UnexpandedFtpServerTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *UnexpandedFtpServerTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *UnexpandedFtpServerTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *UnexpandedFtpServerTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *UnexpandedFtpServerTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *UnexpandedFtpServerTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *UnexpandedFtpServerTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *UnexpandedFtpServerTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *UnexpandedFtpServerTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *UnexpandedFtpServerTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *UnexpandedFtpServerTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *UnexpandedFtpServerTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *UnexpandedFtpServerTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *UnexpandedFtpServerTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *UnexpandedFtpServerTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *UnexpandedFtpServerTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *UnexpandedFtpServerTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *UnexpandedFtpServerTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *UnexpandedFtpServerTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *UnexpandedFtpServerTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *UnexpandedFtpServerTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *UnexpandedFtpServerTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *UnexpandedFtpServerTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *UnexpandedFtpServerTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *UnexpandedFtpServerTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *UnexpandedFtpServerTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *UnexpandedFtpServerTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *UnexpandedFtpServerTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *UnexpandedFtpServerTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *UnexpandedFtpServerTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *UnexpandedFtpServerTest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *UnexpandedFtpServerTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *UnexpandedFtpServerTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *UnexpandedFtpServerTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *UnexpandedFtpServerTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *UnexpandedFtpServerTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetBandwidthMeasurements

`func (o *UnexpandedFtpServerTest) GetBandwidthMeasurements() bool`

GetBandwidthMeasurements returns the BandwidthMeasurements field if non-nil, zero value otherwise.

### GetBandwidthMeasurementsOk

`func (o *UnexpandedFtpServerTest) GetBandwidthMeasurementsOk() (*bool, bool)`

GetBandwidthMeasurementsOk returns a tuple with the BandwidthMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthMeasurements

`func (o *UnexpandedFtpServerTest) SetBandwidthMeasurements(v bool)`

SetBandwidthMeasurements sets BandwidthMeasurements field to given value.

### HasBandwidthMeasurements

`func (o *UnexpandedFtpServerTest) HasBandwidthMeasurements() bool`

HasBandwidthMeasurements returns a boolean if a field has been set.


### GetDownloadLimit

`func (o *UnexpandedFtpServerTest) GetDownloadLimit() int32`

GetDownloadLimit returns the DownloadLimit field if non-nil, zero value otherwise.

### GetDownloadLimitOk

`func (o *UnexpandedFtpServerTest) GetDownloadLimitOk() (*int32, bool)`

GetDownloadLimitOk returns a tuple with the DownloadLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadLimit

`func (o *UnexpandedFtpServerTest) SetDownloadLimit(v int32)`

SetDownloadLimit sets DownloadLimit field to given value.

### HasDownloadLimit

`func (o *UnexpandedFtpServerTest) HasDownloadLimit() bool`

HasDownloadLimit returns a boolean if a field has been set.


### GetFtpTargetTime

`func (o *UnexpandedFtpServerTest) GetFtpTargetTime() int32`

GetFtpTargetTime returns the FtpTargetTime field if non-nil, zero value otherwise.

### GetFtpTargetTimeOk

`func (o *UnexpandedFtpServerTest) GetFtpTargetTimeOk() (*int32, bool)`

GetFtpTargetTimeOk returns a tuple with the FtpTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFtpTargetTime

`func (o *UnexpandedFtpServerTest) SetFtpTargetTime(v int32)`

SetFtpTargetTime sets FtpTargetTime field to given value.

### HasFtpTargetTime

`func (o *UnexpandedFtpServerTest) HasFtpTargetTime() bool`

HasFtpTargetTime returns a boolean if a field has been set.


### GetFtpTimeLimit

`func (o *UnexpandedFtpServerTest) GetFtpTimeLimit() int32`

GetFtpTimeLimit returns the FtpTimeLimit field if non-nil, zero value otherwise.

### GetFtpTimeLimitOk

`func (o *UnexpandedFtpServerTest) GetFtpTimeLimitOk() (*int32, bool)`

GetFtpTimeLimitOk returns a tuple with the FtpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFtpTimeLimit

`func (o *UnexpandedFtpServerTest) SetFtpTimeLimit(v int32)`

SetFtpTimeLimit sets FtpTimeLimit field to given value.

### HasFtpTimeLimit

`func (o *UnexpandedFtpServerTest) HasFtpTimeLimit() bool`

HasFtpTimeLimit returns a boolean if a field has been set.


### GetMtuMeasurements

`func (o *UnexpandedFtpServerTest) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *UnexpandedFtpServerTest) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *UnexpandedFtpServerTest) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *UnexpandedFtpServerTest) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *UnexpandedFtpServerTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *UnexpandedFtpServerTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *UnexpandedFtpServerTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *UnexpandedFtpServerTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *UnexpandedFtpServerTest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *UnexpandedFtpServerTest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *UnexpandedFtpServerTest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *UnexpandedFtpServerTest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPassword

`func (o *UnexpandedFtpServerTest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *UnexpandedFtpServerTest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *UnexpandedFtpServerTest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *UnexpandedFtpServerTest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *UnexpandedFtpServerTest) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *UnexpandedFtpServerTest) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *UnexpandedFtpServerTest) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *UnexpandedFtpServerTest) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *UnexpandedFtpServerTest) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *UnexpandedFtpServerTest) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *UnexpandedFtpServerTest) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *UnexpandedFtpServerTest) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetProtocol

`func (o *UnexpandedFtpServerTest) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *UnexpandedFtpServerTest) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *UnexpandedFtpServerTest) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *UnexpandedFtpServerTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *UnexpandedFtpServerTest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *UnexpandedFtpServerTest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *UnexpandedFtpServerTest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *UnexpandedFtpServerTest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetRequestType

`func (o *UnexpandedFtpServerTest) GetRequestType() FtpServerRequestType`

GetRequestType returns the RequestType field if non-nil, zero value otherwise.

### GetRequestTypeOk

`func (o *UnexpandedFtpServerTest) GetRequestTypeOk() (*FtpServerRequestType, bool)`

GetRequestTypeOk returns a tuple with the RequestType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestType

`func (o *UnexpandedFtpServerTest) SetRequestType(v FtpServerRequestType)`

SetRequestType sets RequestType field to given value.


### GetUrl

`func (o *UnexpandedFtpServerTest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *UnexpandedFtpServerTest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *UnexpandedFtpServerTest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetUseActiveFtp

`func (o *UnexpandedFtpServerTest) GetUseActiveFtp() bool`

GetUseActiveFtp returns the UseActiveFtp field if non-nil, zero value otherwise.

### GetUseActiveFtpOk

`func (o *UnexpandedFtpServerTest) GetUseActiveFtpOk() (*bool, bool)`

GetUseActiveFtpOk returns a tuple with the UseActiveFtp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseActiveFtp

`func (o *UnexpandedFtpServerTest) SetUseActiveFtp(v bool)`

SetUseActiveFtp sets UseActiveFtp field to given value.

### HasUseActiveFtp

`func (o *UnexpandedFtpServerTest) HasUseActiveFtp() bool`

HasUseActiveFtp returns a boolean if a field has been set.


### GetUseExplicitFtps

`func (o *UnexpandedFtpServerTest) GetUseExplicitFtps() bool`

GetUseExplicitFtps returns the UseExplicitFtps field if non-nil, zero value otherwise.

### GetUseExplicitFtpsOk

`func (o *UnexpandedFtpServerTest) GetUseExplicitFtpsOk() (*bool, bool)`

GetUseExplicitFtpsOk returns a tuple with the UseExplicitFtps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseExplicitFtps

`func (o *UnexpandedFtpServerTest) SetUseExplicitFtps(v bool)`

SetUseExplicitFtps sets UseExplicitFtps field to given value.

### HasUseExplicitFtps

`func (o *UnexpandedFtpServerTest) HasUseExplicitFtps() bool`

HasUseExplicitFtps returns a boolean if a field has been set.


### GetUsername

`func (o *UnexpandedFtpServerTest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *UnexpandedFtpServerTest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *UnexpandedFtpServerTest) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetFixedPacketRate

`func (o *UnexpandedFtpServerTest) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *UnexpandedFtpServerTest) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *UnexpandedFtpServerTest) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *UnexpandedFtpServerTest) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *UnexpandedFtpServerTest) GetIpv6Policy() TestIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *UnexpandedFtpServerTest) GetIpv6PolicyOk() (*TestIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *UnexpandedFtpServerTest) SetIpv6Policy(v TestIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *UnexpandedFtpServerTest) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetBgpMeasurements

`func (o *UnexpandedFtpServerTest) GetBgpMeasurements() bool`

GetBgpMeasurements returns the BgpMeasurements field if non-nil, zero value otherwise.

### GetBgpMeasurementsOk

`func (o *UnexpandedFtpServerTest) GetBgpMeasurementsOk() (*bool, bool)`

GetBgpMeasurementsOk returns a tuple with the BgpMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBgpMeasurements

`func (o *UnexpandedFtpServerTest) SetBgpMeasurements(v bool)`

SetBgpMeasurements sets BgpMeasurements field to given value.

### HasBgpMeasurements

`func (o *UnexpandedFtpServerTest) HasBgpMeasurements() bool`

HasBgpMeasurements returns a boolean if a field has been set.


### GetUsePublicBgp

`func (o *UnexpandedFtpServerTest) GetUsePublicBgp() bool`

GetUsePublicBgp returns the UsePublicBgp field if non-nil, zero value otherwise.

### GetUsePublicBgpOk

`func (o *UnexpandedFtpServerTest) GetUsePublicBgpOk() (*bool, bool)`

GetUsePublicBgpOk returns a tuple with the UsePublicBgp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsePublicBgp

`func (o *UnexpandedFtpServerTest) SetUsePublicBgp(v bool)`

SetUsePublicBgp sets UsePublicBgp field to given value.

### HasUsePublicBgp

`func (o *UnexpandedFtpServerTest) HasUsePublicBgp() bool`

HasUsePublicBgp returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


