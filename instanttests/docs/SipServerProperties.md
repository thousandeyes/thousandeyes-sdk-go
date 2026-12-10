# SipServerProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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
**Type** | Pointer to **string** |  | [optional] [readonly] 

## Methods

### NewSipServerProperties

`func NewSipServerProperties() *SipServerProperties`

NewSipServerProperties instantiates a new SipServerProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSipServerPropertiesWithDefaults

`func NewSipServerPropertiesWithDefaults() *SipServerProperties`

NewSipServerPropertiesWithDefaults instantiates a new SipServerProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMtuMeasurements

`func (o *SipServerProperties) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *SipServerProperties) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *SipServerProperties) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *SipServerProperties) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *SipServerProperties) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *SipServerProperties) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *SipServerProperties) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *SipServerProperties) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *SipServerProperties) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *SipServerProperties) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *SipServerProperties) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *SipServerProperties) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetOptionsRegex

`func (o *SipServerProperties) GetOptionsRegex() string`

GetOptionsRegex returns the OptionsRegex field if non-nil, zero value otherwise.

### GetOptionsRegexOk

`func (o *SipServerProperties) GetOptionsRegexOk() (*string, bool)`

GetOptionsRegexOk returns a tuple with the OptionsRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionsRegex

`func (o *SipServerProperties) SetOptionsRegex(v string)`

SetOptionsRegex sets OptionsRegex field to given value.

### HasOptionsRegex

`func (o *SipServerProperties) HasOptionsRegex() bool`

HasOptionsRegex returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *SipServerProperties) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *SipServerProperties) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *SipServerProperties) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *SipServerProperties) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *SipServerProperties) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *SipServerProperties) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *SipServerProperties) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *SipServerProperties) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *SipServerProperties) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *SipServerProperties) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *SipServerProperties) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *SipServerProperties) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetRegisterEnabled

`func (o *SipServerProperties) GetRegisterEnabled() bool`

GetRegisterEnabled returns the RegisterEnabled field if non-nil, zero value otherwise.

### GetRegisterEnabledOk

`func (o *SipServerProperties) GetRegisterEnabledOk() (*bool, bool)`

GetRegisterEnabledOk returns a tuple with the RegisterEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegisterEnabled

`func (o *SipServerProperties) SetRegisterEnabled(v bool)`

SetRegisterEnabled sets RegisterEnabled field to given value.

### HasRegisterEnabled

`func (o *SipServerProperties) HasRegisterEnabled() bool`

HasRegisterEnabled returns a boolean if a field has been set.


### GetSipTargetTime

`func (o *SipServerProperties) GetSipTargetTime() int32`

GetSipTargetTime returns the SipTargetTime field if non-nil, zero value otherwise.

### GetSipTargetTimeOk

`func (o *SipServerProperties) GetSipTargetTimeOk() (*int32, bool)`

GetSipTargetTimeOk returns a tuple with the SipTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSipTargetTime

`func (o *SipServerProperties) SetSipTargetTime(v int32)`

SetSipTargetTime sets SipTargetTime field to given value.

### HasSipTargetTime

`func (o *SipServerProperties) HasSipTargetTime() bool`

HasSipTargetTime returns a boolean if a field has been set.


### GetSipTimeLimit

`func (o *SipServerProperties) GetSipTimeLimit() int32`

GetSipTimeLimit returns the SipTimeLimit field if non-nil, zero value otherwise.

### GetSipTimeLimitOk

`func (o *SipServerProperties) GetSipTimeLimitOk() (*int32, bool)`

GetSipTimeLimitOk returns a tuple with the SipTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSipTimeLimit

`func (o *SipServerProperties) SetSipTimeLimit(v int32)`

SetSipTimeLimit sets SipTimeLimit field to given value.

### HasSipTimeLimit

`func (o *SipServerProperties) HasSipTimeLimit() bool`

HasSipTimeLimit returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *SipServerProperties) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *SipServerProperties) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *SipServerProperties) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *SipServerProperties) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *SipServerProperties) GetIpv6Policy() TestIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *SipServerProperties) GetIpv6PolicyOk() (*TestIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *SipServerProperties) SetIpv6Policy(v TestIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *SipServerProperties) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetType

`func (o *SipServerProperties) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SipServerProperties) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SipServerProperties) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *SipServerProperties) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


