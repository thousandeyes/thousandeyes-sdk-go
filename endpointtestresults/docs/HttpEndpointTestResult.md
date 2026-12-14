# HttpEndpointTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**TestId** | Pointer to **string** | Unique ID of endpoint test. | [optional] [readonly] 
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**ServerIp** | Pointer to **string** | IP address of destination server. | [optional] [readonly] 
**NetworkProfile** | Pointer to [**NetworkProfile**](NetworkProfile.md) |  | [optional] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 
**OriginalTargetProfile** | Pointer to [**TargetProfile**](TargetProfile.md) |  | [optional] 
**UserProfile** | Pointer to [**UserProfile**](UserProfile.md) |  | [optional] 
**VpnProfile** | Pointer to [**VpnProfile**](VpnProfile.md) |  | [optional] 
**BatteryMetrics** | Pointer to [**BatteryMetrics**](BatteryMetrics.md) |  | [optional] 
**CellularProfile** | Pointer to [**CellularProfile**](CellularProfile.md) |  | [optional] 
**Platform** | Pointer to [**Platform**](Platform.md) |  | [optional] 
**Score** | Pointer to [**EndpointHttpDataPointScore**](EndpointHttpDataPointScore.md) |  | [optional] 
**ConnectTime** | Pointer to **int32** | Time required to establish a TCP connection to the server in milliseconds. | [optional] [readonly] 
**DnsTime** | Pointer to **int32** | Time required to resolve DNS in milliseconds. | [optional] [readonly] 
**ErrorType** | Pointer to [**HttpErrorType**](HttpErrorType.md) |  | [optional] [default to "connect"]
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered. | [optional] [readonly] 
**Headers** | Pointer to [**HttpEndpointTestResultHeaders**](HttpEndpointTestResultHeaders.md) |  | [optional] 
**NumRedirects** | Pointer to **int32** | Number of redirects. | [optional] [readonly] 
**ReceiveTime** | Pointer to **int32** | Elapsed time between first and last byte of response in milliseconds. | [optional] [readonly] 
**RedirectTime** | Pointer to **int32** | Cumulative redirect timing in milliseconds. | [optional] [readonly] 
**ResponseCode** | Pointer to **int32** | HTTP response code. | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | Time to first byte in milliseconds. | [optional] [readonly] 
**SslTime** | Pointer to **int32** | Time to negotiate SSL/TLS in milliseconds. | [optional] [readonly] 
**TotalTime** | Pointer to **int32** | Total time is the response time + receive time. | [optional] [readonly] 
**WaitTime** | Pointer to **int32** | Time elapsed between completion of request and first byte of response in milliseconds. | [optional] [readonly] 
**WireSize** | Pointer to **int32** | Size of content in bytes. | [optional] [readonly] 
**Throughput** | Pointer to **int32** | Amount of data transmitted, in bytes. | [optional] [readonly] 

## Methods

### NewHttpEndpointTestResult

`func NewHttpEndpointTestResult() *HttpEndpointTestResult`

NewHttpEndpointTestResult instantiates a new HttpEndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpEndpointTestResultWithDefaults

`func NewHttpEndpointTestResultWithDefaults() *HttpEndpointTestResult`

NewHttpEndpointTestResultWithDefaults instantiates a new HttpEndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *HttpEndpointTestResult) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *HttpEndpointTestResult) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *HttpEndpointTestResult) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *HttpEndpointTestResult) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetTestId

`func (o *HttpEndpointTestResult) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *HttpEndpointTestResult) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *HttpEndpointTestResult) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *HttpEndpointTestResult) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *HttpEndpointTestResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *HttpEndpointTestResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *HttpEndpointTestResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *HttpEndpointTestResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetRoundId

`func (o *HttpEndpointTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *HttpEndpointTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *HttpEndpointTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *HttpEndpointTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetServerIp

`func (o *HttpEndpointTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *HttpEndpointTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *HttpEndpointTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *HttpEndpointTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *HttpEndpointTestResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *HttpEndpointTestResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *HttpEndpointTestResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *HttpEndpointTestResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *HttpEndpointTestResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *HttpEndpointTestResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *HttpEndpointTestResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *HttpEndpointTestResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetOriginalTargetProfile

`func (o *HttpEndpointTestResult) GetOriginalTargetProfile() TargetProfile`

GetOriginalTargetProfile returns the OriginalTargetProfile field if non-nil, zero value otherwise.

### GetOriginalTargetProfileOk

`func (o *HttpEndpointTestResult) GetOriginalTargetProfileOk() (*TargetProfile, bool)`

GetOriginalTargetProfileOk returns a tuple with the OriginalTargetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTargetProfile

`func (o *HttpEndpointTestResult) SetOriginalTargetProfile(v TargetProfile)`

SetOriginalTargetProfile sets OriginalTargetProfile field to given value.

### HasOriginalTargetProfile

`func (o *HttpEndpointTestResult) HasOriginalTargetProfile() bool`

HasOriginalTargetProfile returns a boolean if a field has been set.


### GetUserProfile

`func (o *HttpEndpointTestResult) GetUserProfile() UserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *HttpEndpointTestResult) GetUserProfileOk() (*UserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *HttpEndpointTestResult) SetUserProfile(v UserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *HttpEndpointTestResult) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetVpnProfile

`func (o *HttpEndpointTestResult) GetVpnProfile() VpnProfile`

GetVpnProfile returns the VpnProfile field if non-nil, zero value otherwise.

### GetVpnProfileOk

`func (o *HttpEndpointTestResult) GetVpnProfileOk() (*VpnProfile, bool)`

GetVpnProfileOk returns a tuple with the VpnProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfile

`func (o *HttpEndpointTestResult) SetVpnProfile(v VpnProfile)`

SetVpnProfile sets VpnProfile field to given value.

### HasVpnProfile

`func (o *HttpEndpointTestResult) HasVpnProfile() bool`

HasVpnProfile returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *HttpEndpointTestResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *HttpEndpointTestResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *HttpEndpointTestResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *HttpEndpointTestResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *HttpEndpointTestResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *HttpEndpointTestResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *HttpEndpointTestResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *HttpEndpointTestResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *HttpEndpointTestResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *HttpEndpointTestResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *HttpEndpointTestResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *HttpEndpointTestResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetScore

`func (o *HttpEndpointTestResult) GetScore() EndpointHttpDataPointScore`

GetScore returns the Score field if non-nil, zero value otherwise.

### GetScoreOk

`func (o *HttpEndpointTestResult) GetScoreOk() (*EndpointHttpDataPointScore, bool)`

GetScoreOk returns a tuple with the Score field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScore

`func (o *HttpEndpointTestResult) SetScore(v EndpointHttpDataPointScore)`

SetScore sets Score field to given value.

### HasScore

`func (o *HttpEndpointTestResult) HasScore() bool`

HasScore returns a boolean if a field has been set.


### GetConnectTime

`func (o *HttpEndpointTestResult) GetConnectTime() int32`

GetConnectTime returns the ConnectTime field if non-nil, zero value otherwise.

### GetConnectTimeOk

`func (o *HttpEndpointTestResult) GetConnectTimeOk() (*int32, bool)`

GetConnectTimeOk returns a tuple with the ConnectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectTime

`func (o *HttpEndpointTestResult) SetConnectTime(v int32)`

SetConnectTime sets ConnectTime field to given value.

### HasConnectTime

`func (o *HttpEndpointTestResult) HasConnectTime() bool`

HasConnectTime returns a boolean if a field has been set.


### GetDnsTime

`func (o *HttpEndpointTestResult) GetDnsTime() int32`

GetDnsTime returns the DnsTime field if non-nil, zero value otherwise.

### GetDnsTimeOk

`func (o *HttpEndpointTestResult) GetDnsTimeOk() (*int32, bool)`

GetDnsTimeOk returns a tuple with the DnsTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTime

`func (o *HttpEndpointTestResult) SetDnsTime(v int32)`

SetDnsTime sets DnsTime field to given value.

### HasDnsTime

`func (o *HttpEndpointTestResult) HasDnsTime() bool`

HasDnsTime returns a boolean if a field has been set.


### GetErrorType

`func (o *HttpEndpointTestResult) GetErrorType() HttpErrorType`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *HttpEndpointTestResult) GetErrorTypeOk() (*HttpErrorType, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *HttpEndpointTestResult) SetErrorType(v HttpErrorType)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *HttpEndpointTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetErrorDetails

`func (o *HttpEndpointTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *HttpEndpointTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *HttpEndpointTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *HttpEndpointTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetHeaders

`func (o *HttpEndpointTestResult) GetHeaders() HttpEndpointTestResultHeaders`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *HttpEndpointTestResult) GetHeadersOk() (*HttpEndpointTestResultHeaders, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *HttpEndpointTestResult) SetHeaders(v HttpEndpointTestResultHeaders)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *HttpEndpointTestResult) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetNumRedirects

`func (o *HttpEndpointTestResult) GetNumRedirects() int32`

GetNumRedirects returns the NumRedirects field if non-nil, zero value otherwise.

### GetNumRedirectsOk

`func (o *HttpEndpointTestResult) GetNumRedirectsOk() (*int32, bool)`

GetNumRedirectsOk returns a tuple with the NumRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumRedirects

`func (o *HttpEndpointTestResult) SetNumRedirects(v int32)`

SetNumRedirects sets NumRedirects field to given value.

### HasNumRedirects

`func (o *HttpEndpointTestResult) HasNumRedirects() bool`

HasNumRedirects returns a boolean if a field has been set.


### GetReceiveTime

`func (o *HttpEndpointTestResult) GetReceiveTime() int32`

GetReceiveTime returns the ReceiveTime field if non-nil, zero value otherwise.

### GetReceiveTimeOk

`func (o *HttpEndpointTestResult) GetReceiveTimeOk() (*int32, bool)`

GetReceiveTimeOk returns a tuple with the ReceiveTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiveTime

`func (o *HttpEndpointTestResult) SetReceiveTime(v int32)`

SetReceiveTime sets ReceiveTime field to given value.

### HasReceiveTime

`func (o *HttpEndpointTestResult) HasReceiveTime() bool`

HasReceiveTime returns a boolean if a field has been set.


### GetRedirectTime

`func (o *HttpEndpointTestResult) GetRedirectTime() int32`

GetRedirectTime returns the RedirectTime field if non-nil, zero value otherwise.

### GetRedirectTimeOk

`func (o *HttpEndpointTestResult) GetRedirectTimeOk() (*int32, bool)`

GetRedirectTimeOk returns a tuple with the RedirectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectTime

`func (o *HttpEndpointTestResult) SetRedirectTime(v int32)`

SetRedirectTime sets RedirectTime field to given value.

### HasRedirectTime

`func (o *HttpEndpointTestResult) HasRedirectTime() bool`

HasRedirectTime returns a boolean if a field has been set.


### GetResponseCode

`func (o *HttpEndpointTestResult) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *HttpEndpointTestResult) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *HttpEndpointTestResult) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *HttpEndpointTestResult) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetResponseTime

`func (o *HttpEndpointTestResult) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *HttpEndpointTestResult) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *HttpEndpointTestResult) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *HttpEndpointTestResult) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetSslTime

`func (o *HttpEndpointTestResult) GetSslTime() int32`

GetSslTime returns the SslTime field if non-nil, zero value otherwise.

### GetSslTimeOk

`func (o *HttpEndpointTestResult) GetSslTimeOk() (*int32, bool)`

GetSslTimeOk returns a tuple with the SslTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslTime

`func (o *HttpEndpointTestResult) SetSslTime(v int32)`

SetSslTime sets SslTime field to given value.

### HasSslTime

`func (o *HttpEndpointTestResult) HasSslTime() bool`

HasSslTime returns a boolean if a field has been set.


### GetTotalTime

`func (o *HttpEndpointTestResult) GetTotalTime() int32`

GetTotalTime returns the TotalTime field if non-nil, zero value otherwise.

### GetTotalTimeOk

`func (o *HttpEndpointTestResult) GetTotalTimeOk() (*int32, bool)`

GetTotalTimeOk returns a tuple with the TotalTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalTime

`func (o *HttpEndpointTestResult) SetTotalTime(v int32)`

SetTotalTime sets TotalTime field to given value.

### HasTotalTime

`func (o *HttpEndpointTestResult) HasTotalTime() bool`

HasTotalTime returns a boolean if a field has been set.


### GetWaitTime

`func (o *HttpEndpointTestResult) GetWaitTime() int32`

GetWaitTime returns the WaitTime field if non-nil, zero value otherwise.

### GetWaitTimeOk

`func (o *HttpEndpointTestResult) GetWaitTimeOk() (*int32, bool)`

GetWaitTimeOk returns a tuple with the WaitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTime

`func (o *HttpEndpointTestResult) SetWaitTime(v int32)`

SetWaitTime sets WaitTime field to given value.

### HasWaitTime

`func (o *HttpEndpointTestResult) HasWaitTime() bool`

HasWaitTime returns a boolean if a field has been set.


### GetWireSize

`func (o *HttpEndpointTestResult) GetWireSize() int32`

GetWireSize returns the WireSize field if non-nil, zero value otherwise.

### GetWireSizeOk

`func (o *HttpEndpointTestResult) GetWireSizeOk() (*int32, bool)`

GetWireSizeOk returns a tuple with the WireSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireSize

`func (o *HttpEndpointTestResult) SetWireSize(v int32)`

SetWireSize sets WireSize field to given value.

### HasWireSize

`func (o *HttpEndpointTestResult) HasWireSize() bool`

HasWireSize returns a boolean if a field has been set.


### GetThroughput

`func (o *HttpEndpointTestResult) GetThroughput() int32`

GetThroughput returns the Throughput field if non-nil, zero value otherwise.

### GetThroughputOk

`func (o *HttpEndpointTestResult) GetThroughputOk() (*int32, bool)`

GetThroughputOk returns a tuple with the Throughput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughput

`func (o *HttpEndpointTestResult) SetThroughput(v int32)`

SetThroughput sets Throughput field to given value.

### HasThroughput

`func (o *HttpEndpointTestResult) HasThroughput() bool`

HasThroughput returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


