# SipServerTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**ServerIp** | Pointer to **string** | Target agent IP address | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**Availability** | Pointer to **float32** | availability of the service | [optional] [readonly] 
**ConnectTime** | Pointer to **int32** | Time required to establish a TCP connection to the server in milliseconds, only available when TCP is configured as protocol | [optional] [readonly] 
**DnsTime** | Pointer to **int32** | Time required to resolve DNS in milliseconds | [optional] [readonly] 
**InviteTime** | Pointer to **int32** | Time to complete INVITE in milliseconds | [optional] [readonly] 
**OptionsTime** | Pointer to **int32** | Time to complete OPTIONS in milliseconds | [optional] [readonly] 
**NumRedirects** | Pointer to **int32** | Number of redirects | [optional] [readonly] 
**OptionsRequest** | Pointer to **string** | Entire OPTIONS request | [optional] [readonly] 
**OptionsResponse** | Pointer to **string** | Entire OPTIONS response | [optional] [readonly] 
**RegisterTime** | Pointer to **int32** | Time to complete REGISTER in milliseconds | [optional] [readonly] 
**ResponseCode** | Pointer to **int32** | SIP server response code | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | Time to first byte | [optional] [readonly] 
**TotalTime** | Pointer to **int32** | Total time | [optional] [readonly] 
**WaitTime** | Pointer to **int32** | Time elapsed between completion of request and first byte of response | [optional] [readonly] 
**ErrorType** | Pointer to [**SipServerErrorType**](SipServerErrorType.md) |  | [optional] 
**ProblemDetail** | Pointer to **string** | Error details, if an error was encountered | [optional] [readonly] 

## Methods

### NewSipServerTestResult

`func NewSipServerTestResult() *SipServerTestResult`

NewSipServerTestResult instantiates a new SipServerTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSipServerTestResultWithDefaults

`func NewSipServerTestResultWithDefaults() *SipServerTestResult`

NewSipServerTestResultWithDefaults instantiates a new SipServerTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *SipServerTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *SipServerTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *SipServerTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *SipServerTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *SipServerTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *SipServerTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *SipServerTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *SipServerTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *SipServerTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SipServerTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SipServerTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SipServerTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *SipServerTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *SipServerTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *SipServerTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *SipServerTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *SipServerTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *SipServerTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *SipServerTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *SipServerTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetServerIp

`func (o *SipServerTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *SipServerTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *SipServerTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *SipServerTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetAgent

`func (o *SipServerTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *SipServerTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *SipServerTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *SipServerTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetAvailability

`func (o *SipServerTestResult) GetAvailability() float32`

GetAvailability returns the Availability field if non-nil, zero value otherwise.

### GetAvailabilityOk

`func (o *SipServerTestResult) GetAvailabilityOk() (*float32, bool)`

GetAvailabilityOk returns a tuple with the Availability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailability

`func (o *SipServerTestResult) SetAvailability(v float32)`

SetAvailability sets Availability field to given value.

### HasAvailability

`func (o *SipServerTestResult) HasAvailability() bool`

HasAvailability returns a boolean if a field has been set.


### GetConnectTime

`func (o *SipServerTestResult) GetConnectTime() int32`

GetConnectTime returns the ConnectTime field if non-nil, zero value otherwise.

### GetConnectTimeOk

`func (o *SipServerTestResult) GetConnectTimeOk() (*int32, bool)`

GetConnectTimeOk returns a tuple with the ConnectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectTime

`func (o *SipServerTestResult) SetConnectTime(v int32)`

SetConnectTime sets ConnectTime field to given value.

### HasConnectTime

`func (o *SipServerTestResult) HasConnectTime() bool`

HasConnectTime returns a boolean if a field has been set.


### GetDnsTime

`func (o *SipServerTestResult) GetDnsTime() int32`

GetDnsTime returns the DnsTime field if non-nil, zero value otherwise.

### GetDnsTimeOk

`func (o *SipServerTestResult) GetDnsTimeOk() (*int32, bool)`

GetDnsTimeOk returns a tuple with the DnsTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTime

`func (o *SipServerTestResult) SetDnsTime(v int32)`

SetDnsTime sets DnsTime field to given value.

### HasDnsTime

`func (o *SipServerTestResult) HasDnsTime() bool`

HasDnsTime returns a boolean if a field has been set.


### GetInviteTime

`func (o *SipServerTestResult) GetInviteTime() int32`

GetInviteTime returns the InviteTime field if non-nil, zero value otherwise.

### GetInviteTimeOk

`func (o *SipServerTestResult) GetInviteTimeOk() (*int32, bool)`

GetInviteTimeOk returns a tuple with the InviteTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInviteTime

`func (o *SipServerTestResult) SetInviteTime(v int32)`

SetInviteTime sets InviteTime field to given value.

### HasInviteTime

`func (o *SipServerTestResult) HasInviteTime() bool`

HasInviteTime returns a boolean if a field has been set.


### GetOptionsTime

`func (o *SipServerTestResult) GetOptionsTime() int32`

GetOptionsTime returns the OptionsTime field if non-nil, zero value otherwise.

### GetOptionsTimeOk

`func (o *SipServerTestResult) GetOptionsTimeOk() (*int32, bool)`

GetOptionsTimeOk returns a tuple with the OptionsTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionsTime

`func (o *SipServerTestResult) SetOptionsTime(v int32)`

SetOptionsTime sets OptionsTime field to given value.

### HasOptionsTime

`func (o *SipServerTestResult) HasOptionsTime() bool`

HasOptionsTime returns a boolean if a field has been set.


### GetNumRedirects

`func (o *SipServerTestResult) GetNumRedirects() int32`

GetNumRedirects returns the NumRedirects field if non-nil, zero value otherwise.

### GetNumRedirectsOk

`func (o *SipServerTestResult) GetNumRedirectsOk() (*int32, bool)`

GetNumRedirectsOk returns a tuple with the NumRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumRedirects

`func (o *SipServerTestResult) SetNumRedirects(v int32)`

SetNumRedirects sets NumRedirects field to given value.

### HasNumRedirects

`func (o *SipServerTestResult) HasNumRedirects() bool`

HasNumRedirects returns a boolean if a field has been set.


### GetOptionsRequest

`func (o *SipServerTestResult) GetOptionsRequest() string`

GetOptionsRequest returns the OptionsRequest field if non-nil, zero value otherwise.

### GetOptionsRequestOk

`func (o *SipServerTestResult) GetOptionsRequestOk() (*string, bool)`

GetOptionsRequestOk returns a tuple with the OptionsRequest field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionsRequest

`func (o *SipServerTestResult) SetOptionsRequest(v string)`

SetOptionsRequest sets OptionsRequest field to given value.

### HasOptionsRequest

`func (o *SipServerTestResult) HasOptionsRequest() bool`

HasOptionsRequest returns a boolean if a field has been set.


### GetOptionsResponse

`func (o *SipServerTestResult) GetOptionsResponse() string`

GetOptionsResponse returns the OptionsResponse field if non-nil, zero value otherwise.

### GetOptionsResponseOk

`func (o *SipServerTestResult) GetOptionsResponseOk() (*string, bool)`

GetOptionsResponseOk returns a tuple with the OptionsResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptionsResponse

`func (o *SipServerTestResult) SetOptionsResponse(v string)`

SetOptionsResponse sets OptionsResponse field to given value.

### HasOptionsResponse

`func (o *SipServerTestResult) HasOptionsResponse() bool`

HasOptionsResponse returns a boolean if a field has been set.


### GetRegisterTime

`func (o *SipServerTestResult) GetRegisterTime() int32`

GetRegisterTime returns the RegisterTime field if non-nil, zero value otherwise.

### GetRegisterTimeOk

`func (o *SipServerTestResult) GetRegisterTimeOk() (*int32, bool)`

GetRegisterTimeOk returns a tuple with the RegisterTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRegisterTime

`func (o *SipServerTestResult) SetRegisterTime(v int32)`

SetRegisterTime sets RegisterTime field to given value.

### HasRegisterTime

`func (o *SipServerTestResult) HasRegisterTime() bool`

HasRegisterTime returns a boolean if a field has been set.


### GetResponseCode

`func (o *SipServerTestResult) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *SipServerTestResult) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *SipServerTestResult) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *SipServerTestResult) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetResponseTime

`func (o *SipServerTestResult) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *SipServerTestResult) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *SipServerTestResult) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *SipServerTestResult) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetTotalTime

`func (o *SipServerTestResult) GetTotalTime() int32`

GetTotalTime returns the TotalTime field if non-nil, zero value otherwise.

### GetTotalTimeOk

`func (o *SipServerTestResult) GetTotalTimeOk() (*int32, bool)`

GetTotalTimeOk returns a tuple with the TotalTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalTime

`func (o *SipServerTestResult) SetTotalTime(v int32)`

SetTotalTime sets TotalTime field to given value.

### HasTotalTime

`func (o *SipServerTestResult) HasTotalTime() bool`

HasTotalTime returns a boolean if a field has been set.


### GetWaitTime

`func (o *SipServerTestResult) GetWaitTime() int32`

GetWaitTime returns the WaitTime field if non-nil, zero value otherwise.

### GetWaitTimeOk

`func (o *SipServerTestResult) GetWaitTimeOk() (*int32, bool)`

GetWaitTimeOk returns a tuple with the WaitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTime

`func (o *SipServerTestResult) SetWaitTime(v int32)`

SetWaitTime sets WaitTime field to given value.

### HasWaitTime

`func (o *SipServerTestResult) HasWaitTime() bool`

HasWaitTime returns a boolean if a field has been set.


### GetErrorType

`func (o *SipServerTestResult) GetErrorType() SipServerErrorType`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *SipServerTestResult) GetErrorTypeOk() (*SipServerErrorType, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *SipServerTestResult) SetErrorType(v SipServerErrorType)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *SipServerTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetProblemDetail

`func (o *SipServerTestResult) GetProblemDetail() string`

GetProblemDetail returns the ProblemDetail field if non-nil, zero value otherwise.

### GetProblemDetailOk

`func (o *SipServerTestResult) GetProblemDetailOk() (*string, bool)`

GetProblemDetailOk returns a tuple with the ProblemDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProblemDetail

`func (o *SipServerTestResult) SetProblemDetail(v string)`

SetProblemDetail sets ProblemDetail field to given value.

### HasProblemDetail

`func (o *SipServerTestResult) HasProblemDetail() bool`

HasProblemDetail returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


