# FtpServerTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ServerIp** | Pointer to **string** | IP address of destination server | [optional] [readonly] 
**ResponseCode** | Pointer to **int32** | FTP response code | [optional] [readonly] 
**DnsTime** | Pointer to **float32** | Time required to resolve DNS  in milliseconds | [optional] [readonly] 
**ConnectTime** | Pointer to **float32** | Time required to establish a TCP connection to the server in milliseconds | [optional] [readonly] 
**NegotiationTime** | Pointer to **float32** | Time negotiate the connection and authenticate with the destination server in milliseconds | [optional] [readonly] 
**WaitTime** | Pointer to **float32** | Time elapsed between completion of request and first byte of response in milliseconds | [optional] [readonly] 
**ResponseTime** | Pointer to **float32** | Sum of DNS, connect, negotiation and wait times in milliseconds | [optional] [readonly] 
**TransferTime** | Pointer to **float32** | Elapsed time between first and last byte of the transfer in milliseconds | [optional] [readonly] 
**WireSize** | Pointer to **int32** | Size of content in bytes | [optional] [readonly] 
**TotalTime** | Pointer to **float32** | Sum of response + transfer time in milliseconds | [optional] [readonly] 
**ErrorType** | Pointer to **string** | Type of error encountered; corresponds to phase of connection | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered | [optional] [readonly] 
**Throughput** | Pointer to **int32** | WireSize divided by receiveTime in byter per second | [optional] [readonly] 

## Methods

### NewFtpServerTestResult

`func NewFtpServerTestResult() *FtpServerTestResult`

NewFtpServerTestResult instantiates a new FtpServerTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewFtpServerTestResultWithDefaults

`func NewFtpServerTestResultWithDefaults() *FtpServerTestResult`

NewFtpServerTestResultWithDefaults instantiates a new FtpServerTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *FtpServerTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *FtpServerTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *FtpServerTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *FtpServerTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *FtpServerTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *FtpServerTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *FtpServerTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *FtpServerTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *FtpServerTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *FtpServerTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *FtpServerTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *FtpServerTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *FtpServerTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *FtpServerTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *FtpServerTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *FtpServerTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *FtpServerTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *FtpServerTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *FtpServerTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *FtpServerTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *FtpServerTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *FtpServerTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *FtpServerTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *FtpServerTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServerIp

`func (o *FtpServerTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *FtpServerTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *FtpServerTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *FtpServerTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetResponseCode

`func (o *FtpServerTestResult) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *FtpServerTestResult) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *FtpServerTestResult) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *FtpServerTestResult) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetDnsTime

`func (o *FtpServerTestResult) GetDnsTime() float32`

GetDnsTime returns the DnsTime field if non-nil, zero value otherwise.

### GetDnsTimeOk

`func (o *FtpServerTestResult) GetDnsTimeOk() (*float32, bool)`

GetDnsTimeOk returns a tuple with the DnsTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTime

`func (o *FtpServerTestResult) SetDnsTime(v float32)`

SetDnsTime sets DnsTime field to given value.

### HasDnsTime

`func (o *FtpServerTestResult) HasDnsTime() bool`

HasDnsTime returns a boolean if a field has been set.


### GetConnectTime

`func (o *FtpServerTestResult) GetConnectTime() float32`

GetConnectTime returns the ConnectTime field if non-nil, zero value otherwise.

### GetConnectTimeOk

`func (o *FtpServerTestResult) GetConnectTimeOk() (*float32, bool)`

GetConnectTimeOk returns a tuple with the ConnectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectTime

`func (o *FtpServerTestResult) SetConnectTime(v float32)`

SetConnectTime sets ConnectTime field to given value.

### HasConnectTime

`func (o *FtpServerTestResult) HasConnectTime() bool`

HasConnectTime returns a boolean if a field has been set.


### GetNegotiationTime

`func (o *FtpServerTestResult) GetNegotiationTime() float32`

GetNegotiationTime returns the NegotiationTime field if non-nil, zero value otherwise.

### GetNegotiationTimeOk

`func (o *FtpServerTestResult) GetNegotiationTimeOk() (*float32, bool)`

GetNegotiationTimeOk returns a tuple with the NegotiationTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNegotiationTime

`func (o *FtpServerTestResult) SetNegotiationTime(v float32)`

SetNegotiationTime sets NegotiationTime field to given value.

### HasNegotiationTime

`func (o *FtpServerTestResult) HasNegotiationTime() bool`

HasNegotiationTime returns a boolean if a field has been set.


### GetWaitTime

`func (o *FtpServerTestResult) GetWaitTime() float32`

GetWaitTime returns the WaitTime field if non-nil, zero value otherwise.

### GetWaitTimeOk

`func (o *FtpServerTestResult) GetWaitTimeOk() (*float32, bool)`

GetWaitTimeOk returns a tuple with the WaitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTime

`func (o *FtpServerTestResult) SetWaitTime(v float32)`

SetWaitTime sets WaitTime field to given value.

### HasWaitTime

`func (o *FtpServerTestResult) HasWaitTime() bool`

HasWaitTime returns a boolean if a field has been set.


### GetResponseTime

`func (o *FtpServerTestResult) GetResponseTime() float32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *FtpServerTestResult) GetResponseTimeOk() (*float32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *FtpServerTestResult) SetResponseTime(v float32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *FtpServerTestResult) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetTransferTime

`func (o *FtpServerTestResult) GetTransferTime() float32`

GetTransferTime returns the TransferTime field if non-nil, zero value otherwise.

### GetTransferTimeOk

`func (o *FtpServerTestResult) GetTransferTimeOk() (*float32, bool)`

GetTransferTimeOk returns a tuple with the TransferTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransferTime

`func (o *FtpServerTestResult) SetTransferTime(v float32)`

SetTransferTime sets TransferTime field to given value.

### HasTransferTime

`func (o *FtpServerTestResult) HasTransferTime() bool`

HasTransferTime returns a boolean if a field has been set.


### GetWireSize

`func (o *FtpServerTestResult) GetWireSize() int32`

GetWireSize returns the WireSize field if non-nil, zero value otherwise.

### GetWireSizeOk

`func (o *FtpServerTestResult) GetWireSizeOk() (*int32, bool)`

GetWireSizeOk returns a tuple with the WireSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireSize

`func (o *FtpServerTestResult) SetWireSize(v int32)`

SetWireSize sets WireSize field to given value.

### HasWireSize

`func (o *FtpServerTestResult) HasWireSize() bool`

HasWireSize returns a boolean if a field has been set.


### GetTotalTime

`func (o *FtpServerTestResult) GetTotalTime() float32`

GetTotalTime returns the TotalTime field if non-nil, zero value otherwise.

### GetTotalTimeOk

`func (o *FtpServerTestResult) GetTotalTimeOk() (*float32, bool)`

GetTotalTimeOk returns a tuple with the TotalTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalTime

`func (o *FtpServerTestResult) SetTotalTime(v float32)`

SetTotalTime sets TotalTime field to given value.

### HasTotalTime

`func (o *FtpServerTestResult) HasTotalTime() bool`

HasTotalTime returns a boolean if a field has been set.


### GetErrorType

`func (o *FtpServerTestResult) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *FtpServerTestResult) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *FtpServerTestResult) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *FtpServerTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetErrorDetails

`func (o *FtpServerTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *FtpServerTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *FtpServerTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *FtpServerTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetThroughput

`func (o *FtpServerTestResult) GetThroughput() int32`

GetThroughput returns the Throughput field if non-nil, zero value otherwise.

### GetThroughputOk

`func (o *FtpServerTestResult) GetThroughputOk() (*int32, bool)`

GetThroughputOk returns a tuple with the Throughput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughput

`func (o *FtpServerTestResult) SetThroughput(v int32)`

SetThroughput sets Throughput field to given value.

### HasThroughput

`func (o *FtpServerTestResult) HasThroughput() bool`

HasThroughput returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


