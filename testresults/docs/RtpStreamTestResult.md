# RtpStreamTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ServerIp** | Pointer to **string** | Target agent IP address | [optional] [readonly] 
**Dscp** | Pointer to **string** | DSCP value received by the server from the agent | [optional] [readonly] 
**DscpName** | Pointer to **string** | Name of DSCP value received by the server from the agent | [optional] [readonly] 
**Mos** | Pointer to **float32** | Mean opinion score for agent’s stream | [optional] [readonly] 
**CodecName** | Pointer to **string** | Name of codec used by agen | [optional] [readonly] 
**CodecMaxMos** | Pointer to **float32** | Maximum value of Mean Opinion Score based on codec selection | [optional] [readonly] 
**Loss** | Pointer to **float32** | Percentage value of packets sent from agent not received by server | [optional] [readonly] 
**Discards** | Pointer to **float32** | Percentage of packets discarded | [optional] [readonly] 
**Latency** | Pointer to **int32** | Time to send packets from source to server in milliseconds | [optional] [readonly] 
**Pdv** | Pointer to **int32** | Variation in packet delay in milliseconds | [optional] [readonly] 
**ErrorDetail** | Pointer to **string** | Error details, if an error was encountered | [optional] [readonly] 

## Methods

### NewRtpStreamTestResult

`func NewRtpStreamTestResult() *RtpStreamTestResult`

NewRtpStreamTestResult instantiates a new RtpStreamTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRtpStreamTestResultWithDefaults

`func NewRtpStreamTestResultWithDefaults() *RtpStreamTestResult`

NewRtpStreamTestResultWithDefaults instantiates a new RtpStreamTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *RtpStreamTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *RtpStreamTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *RtpStreamTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *RtpStreamTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *RtpStreamTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *RtpStreamTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *RtpStreamTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *RtpStreamTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *RtpStreamTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *RtpStreamTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *RtpStreamTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *RtpStreamTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *RtpStreamTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *RtpStreamTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *RtpStreamTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *RtpStreamTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *RtpStreamTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *RtpStreamTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *RtpStreamTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *RtpStreamTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *RtpStreamTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *RtpStreamTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *RtpStreamTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *RtpStreamTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServerIp

`func (o *RtpStreamTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *RtpStreamTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *RtpStreamTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *RtpStreamTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetDscp

`func (o *RtpStreamTestResult) GetDscp() string`

GetDscp returns the Dscp field if non-nil, zero value otherwise.

### GetDscpOk

`func (o *RtpStreamTestResult) GetDscpOk() (*string, bool)`

GetDscpOk returns a tuple with the Dscp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscp

`func (o *RtpStreamTestResult) SetDscp(v string)`

SetDscp sets Dscp field to given value.

### HasDscp

`func (o *RtpStreamTestResult) HasDscp() bool`

HasDscp returns a boolean if a field has been set.


### GetDscpName

`func (o *RtpStreamTestResult) GetDscpName() string`

GetDscpName returns the DscpName field if non-nil, zero value otherwise.

### GetDscpNameOk

`func (o *RtpStreamTestResult) GetDscpNameOk() (*string, bool)`

GetDscpNameOk returns a tuple with the DscpName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDscpName

`func (o *RtpStreamTestResult) SetDscpName(v string)`

SetDscpName sets DscpName field to given value.

### HasDscpName

`func (o *RtpStreamTestResult) HasDscpName() bool`

HasDscpName returns a boolean if a field has been set.


### GetMos

`func (o *RtpStreamTestResult) GetMos() float32`

GetMos returns the Mos field if non-nil, zero value otherwise.

### GetMosOk

`func (o *RtpStreamTestResult) GetMosOk() (*float32, bool)`

GetMosOk returns a tuple with the Mos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMos

`func (o *RtpStreamTestResult) SetMos(v float32)`

SetMos sets Mos field to given value.

### HasMos

`func (o *RtpStreamTestResult) HasMos() bool`

HasMos returns a boolean if a field has been set.


### GetCodecName

`func (o *RtpStreamTestResult) GetCodecName() string`

GetCodecName returns the CodecName field if non-nil, zero value otherwise.

### GetCodecNameOk

`func (o *RtpStreamTestResult) GetCodecNameOk() (*string, bool)`

GetCodecNameOk returns a tuple with the CodecName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodecName

`func (o *RtpStreamTestResult) SetCodecName(v string)`

SetCodecName sets CodecName field to given value.

### HasCodecName

`func (o *RtpStreamTestResult) HasCodecName() bool`

HasCodecName returns a boolean if a field has been set.


### GetCodecMaxMos

`func (o *RtpStreamTestResult) GetCodecMaxMos() float32`

GetCodecMaxMos returns the CodecMaxMos field if non-nil, zero value otherwise.

### GetCodecMaxMosOk

`func (o *RtpStreamTestResult) GetCodecMaxMosOk() (*float32, bool)`

GetCodecMaxMosOk returns a tuple with the CodecMaxMos field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodecMaxMos

`func (o *RtpStreamTestResult) SetCodecMaxMos(v float32)`

SetCodecMaxMos sets CodecMaxMos field to given value.

### HasCodecMaxMos

`func (o *RtpStreamTestResult) HasCodecMaxMos() bool`

HasCodecMaxMos returns a boolean if a field has been set.


### GetLoss

`func (o *RtpStreamTestResult) GetLoss() float32`

GetLoss returns the Loss field if non-nil, zero value otherwise.

### GetLossOk

`func (o *RtpStreamTestResult) GetLossOk() (*float32, bool)`

GetLossOk returns a tuple with the Loss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoss

`func (o *RtpStreamTestResult) SetLoss(v float32)`

SetLoss sets Loss field to given value.

### HasLoss

`func (o *RtpStreamTestResult) HasLoss() bool`

HasLoss returns a boolean if a field has been set.


### GetDiscards

`func (o *RtpStreamTestResult) GetDiscards() float32`

GetDiscards returns the Discards field if non-nil, zero value otherwise.

### GetDiscardsOk

`func (o *RtpStreamTestResult) GetDiscardsOk() (*float32, bool)`

GetDiscardsOk returns a tuple with the Discards field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDiscards

`func (o *RtpStreamTestResult) SetDiscards(v float32)`

SetDiscards sets Discards field to given value.

### HasDiscards

`func (o *RtpStreamTestResult) HasDiscards() bool`

HasDiscards returns a boolean if a field has been set.


### GetLatency

`func (o *RtpStreamTestResult) GetLatency() int32`

GetLatency returns the Latency field if non-nil, zero value otherwise.

### GetLatencyOk

`func (o *RtpStreamTestResult) GetLatencyOk() (*int32, bool)`

GetLatencyOk returns a tuple with the Latency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLatency

`func (o *RtpStreamTestResult) SetLatency(v int32)`

SetLatency sets Latency field to given value.

### HasLatency

`func (o *RtpStreamTestResult) HasLatency() bool`

HasLatency returns a boolean if a field has been set.


### GetPdv

`func (o *RtpStreamTestResult) GetPdv() int32`

GetPdv returns the Pdv field if non-nil, zero value otherwise.

### GetPdvOk

`func (o *RtpStreamTestResult) GetPdvOk() (*int32, bool)`

GetPdvOk returns a tuple with the Pdv field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPdv

`func (o *RtpStreamTestResult) SetPdv(v int32)`

SetPdv sets Pdv field to given value.

### HasPdv

`func (o *RtpStreamTestResult) HasPdv() bool`

HasPdv returns a boolean if a field has been set.


### GetErrorDetail

`func (o *RtpStreamTestResult) GetErrorDetail() string`

GetErrorDetail returns the ErrorDetail field if non-nil, zero value otherwise.

### GetErrorDetailOk

`func (o *RtpStreamTestResult) GetErrorDetailOk() (*string, bool)`

GetErrorDetailOk returns a tuple with the ErrorDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetail

`func (o *RtpStreamTestResult) SetErrorDetail(v string)`

SetErrorDetail sets ErrorDetail field to given value.

### HasErrorDetail

`func (o *RtpStreamTestResult) HasErrorDetail() bool`

HasErrorDetail returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


