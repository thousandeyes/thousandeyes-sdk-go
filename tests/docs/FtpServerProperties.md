# FtpServerProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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
**Type** | Pointer to **string** |  | [optional] [readonly] 

## Methods

### NewFtpServerProperties

`func NewFtpServerProperties(requestType FtpServerRequestType, url string, username string) *FtpServerProperties`

NewFtpServerProperties instantiates a new FtpServerProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFtpServerPropertiesWithDefaults

`func NewFtpServerPropertiesWithDefaults() *FtpServerProperties`

NewFtpServerPropertiesWithDefaults instantiates a new FtpServerProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBandwidthMeasurements

`func (o *FtpServerProperties) GetBandwidthMeasurements() bool`

GetBandwidthMeasurements returns the BandwidthMeasurements field if non-nil, zero value otherwise.

### GetBandwidthMeasurementsOk

`func (o *FtpServerProperties) GetBandwidthMeasurementsOk() (*bool, bool)`

GetBandwidthMeasurementsOk returns a tuple with the BandwidthMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthMeasurements

`func (o *FtpServerProperties) SetBandwidthMeasurements(v bool)`

SetBandwidthMeasurements sets BandwidthMeasurements field to given value.

### HasBandwidthMeasurements

`func (o *FtpServerProperties) HasBandwidthMeasurements() bool`

HasBandwidthMeasurements returns a boolean if a field has been set.


### GetDownloadLimit

`func (o *FtpServerProperties) GetDownloadLimit() int32`

GetDownloadLimit returns the DownloadLimit field if non-nil, zero value otherwise.

### GetDownloadLimitOk

`func (o *FtpServerProperties) GetDownloadLimitOk() (*int32, bool)`

GetDownloadLimitOk returns a tuple with the DownloadLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadLimit

`func (o *FtpServerProperties) SetDownloadLimit(v int32)`

SetDownloadLimit sets DownloadLimit field to given value.

### HasDownloadLimit

`func (o *FtpServerProperties) HasDownloadLimit() bool`

HasDownloadLimit returns a boolean if a field has been set.


### GetFtpTargetTime

`func (o *FtpServerProperties) GetFtpTargetTime() int32`

GetFtpTargetTime returns the FtpTargetTime field if non-nil, zero value otherwise.

### GetFtpTargetTimeOk

`func (o *FtpServerProperties) GetFtpTargetTimeOk() (*int32, bool)`

GetFtpTargetTimeOk returns a tuple with the FtpTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFtpTargetTime

`func (o *FtpServerProperties) SetFtpTargetTime(v int32)`

SetFtpTargetTime sets FtpTargetTime field to given value.

### HasFtpTargetTime

`func (o *FtpServerProperties) HasFtpTargetTime() bool`

HasFtpTargetTime returns a boolean if a field has been set.


### GetFtpTimeLimit

`func (o *FtpServerProperties) GetFtpTimeLimit() int32`

GetFtpTimeLimit returns the FtpTimeLimit field if non-nil, zero value otherwise.

### GetFtpTimeLimitOk

`func (o *FtpServerProperties) GetFtpTimeLimitOk() (*int32, bool)`

GetFtpTimeLimitOk returns a tuple with the FtpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFtpTimeLimit

`func (o *FtpServerProperties) SetFtpTimeLimit(v int32)`

SetFtpTimeLimit sets FtpTimeLimit field to given value.

### HasFtpTimeLimit

`func (o *FtpServerProperties) HasFtpTimeLimit() bool`

HasFtpTimeLimit returns a boolean if a field has been set.


### GetMtuMeasurements

`func (o *FtpServerProperties) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *FtpServerProperties) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *FtpServerProperties) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *FtpServerProperties) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *FtpServerProperties) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *FtpServerProperties) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *FtpServerProperties) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *FtpServerProperties) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *FtpServerProperties) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *FtpServerProperties) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *FtpServerProperties) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *FtpServerProperties) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetPassword

`func (o *FtpServerProperties) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *FtpServerProperties) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *FtpServerProperties) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *FtpServerProperties) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *FtpServerProperties) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *FtpServerProperties) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *FtpServerProperties) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *FtpServerProperties) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *FtpServerProperties) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *FtpServerProperties) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *FtpServerProperties) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *FtpServerProperties) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetProtocol

`func (o *FtpServerProperties) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *FtpServerProperties) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *FtpServerProperties) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *FtpServerProperties) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *FtpServerProperties) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *FtpServerProperties) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *FtpServerProperties) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *FtpServerProperties) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetRequestType

`func (o *FtpServerProperties) GetRequestType() FtpServerRequestType`

GetRequestType returns the RequestType field if non-nil, zero value otherwise.

### GetRequestTypeOk

`func (o *FtpServerProperties) GetRequestTypeOk() (*FtpServerRequestType, bool)`

GetRequestTypeOk returns a tuple with the RequestType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestType

`func (o *FtpServerProperties) SetRequestType(v FtpServerRequestType)`

SetRequestType sets RequestType field to given value.


### GetUrl

`func (o *FtpServerProperties) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *FtpServerProperties) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *FtpServerProperties) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetUseActiveFtp

`func (o *FtpServerProperties) GetUseActiveFtp() bool`

GetUseActiveFtp returns the UseActiveFtp field if non-nil, zero value otherwise.

### GetUseActiveFtpOk

`func (o *FtpServerProperties) GetUseActiveFtpOk() (*bool, bool)`

GetUseActiveFtpOk returns a tuple with the UseActiveFtp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseActiveFtp

`func (o *FtpServerProperties) SetUseActiveFtp(v bool)`

SetUseActiveFtp sets UseActiveFtp field to given value.

### HasUseActiveFtp

`func (o *FtpServerProperties) HasUseActiveFtp() bool`

HasUseActiveFtp returns a boolean if a field has been set.


### GetUseExplicitFtps

`func (o *FtpServerProperties) GetUseExplicitFtps() bool`

GetUseExplicitFtps returns the UseExplicitFtps field if non-nil, zero value otherwise.

### GetUseExplicitFtpsOk

`func (o *FtpServerProperties) GetUseExplicitFtpsOk() (*bool, bool)`

GetUseExplicitFtpsOk returns a tuple with the UseExplicitFtps field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseExplicitFtps

`func (o *FtpServerProperties) SetUseExplicitFtps(v bool)`

SetUseExplicitFtps sets UseExplicitFtps field to given value.

### HasUseExplicitFtps

`func (o *FtpServerProperties) HasUseExplicitFtps() bool`

HasUseExplicitFtps returns a boolean if a field has been set.


### GetUsername

`func (o *FtpServerProperties) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *FtpServerProperties) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *FtpServerProperties) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetFixedPacketRate

`func (o *FtpServerProperties) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *FtpServerProperties) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *FtpServerProperties) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *FtpServerProperties) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *FtpServerProperties) GetIpv6Policy() TestIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *FtpServerProperties) GetIpv6PolicyOk() (*TestIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *FtpServerProperties) SetIpv6Policy(v TestIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *FtpServerProperties) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetType

`func (o *FtpServerProperties) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *FtpServerProperties) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *FtpServerProperties) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *FtpServerProperties) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


