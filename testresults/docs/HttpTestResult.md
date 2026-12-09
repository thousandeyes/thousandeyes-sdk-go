# HttpTestResult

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
**ResponseCode** | Pointer to **int32** | HTTP response code | [optional] 
**NumRedirects** | Pointer to **int32** | Number of redirects | [optional] 
**RedirectTime** | Pointer to **int32** | Cumulative redirect timing in milliseconds | [optional] 
**DnsTime** | Pointer to **int32** | Time required to resolve DNS in milliseconds | [optional] 
**DnsServerMeasurement** | Pointer to [**DnsServerMeasurement**](DnsServerMeasurement.md) |  | [optional] 
**SslTime** | Pointer to **int32** | Time to negotiate SSL/TLS in milliseconds | [optional] 
**ConnectTime** | Pointer to **int32** | Time required to establish a TCP connection to the server | [optional] 
**WaitTime** | Pointer to **int32** | Time elapsed between completion of request and first byte of response in milliseconds | [optional] 
**ReceiveTime** | Pointer to **int32** | Elapsed time between first and last byte of response in milliseconds | [optional] 
**WireSize** | Pointer to **int32** | Size of content in bytes | [optional] 
**ResponseTime** | Pointer to **int32** | Time to first byte in milliseconds | [optional] 
**Throughput** | Pointer to **float64** | WireSize divided by receiveTime in byter per second | [optional] 
**TotalTime** | Pointer to **int32** | response time + receive time | [optional] 
**Headers** | Pointer to [**HttpTestResultHeaders**](HttpTestResultHeaders.md) |  | [optional] 
**ErrorType** | Pointer to **string** | Type of error encountered; corresponds to phase of connection | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered | [optional] [readonly] 
**SslCipher** | Pointer to **string** | Cipher suite | [optional] 
**SslVersion** | Pointer to **string** | TLS version | [optional] 
**SslCertificates** | Pointer to [**[]SslCert**](SslCert.md) |  | [optional] 
**HealthScore** | Pointer to **float32** | A normalized value (0.0-1.0) representing the web application connection health of the test target. Returns negative values as error codes. -1.0 indicates there was insufficient data to calculate the health score. | [optional] 

## Methods

### NewHttpTestResult

`func NewHttpTestResult() *HttpTestResult`

NewHttpTestResult instantiates a new HttpTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpTestResultWithDefaults

`func NewHttpTestResultWithDefaults() *HttpTestResult`

NewHttpTestResultWithDefaults instantiates a new HttpTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *HttpTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *HttpTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *HttpTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *HttpTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *HttpTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *HttpTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *HttpTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *HttpTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *HttpTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *HttpTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *HttpTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *HttpTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *HttpTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *HttpTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *HttpTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *HttpTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *HttpTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *HttpTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *HttpTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *HttpTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *HttpTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *HttpTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *HttpTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *HttpTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServerIp

`func (o *HttpTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *HttpTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *HttpTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *HttpTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetResponseCode

`func (o *HttpTestResult) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *HttpTestResult) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *HttpTestResult) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *HttpTestResult) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetNumRedirects

`func (o *HttpTestResult) GetNumRedirects() int32`

GetNumRedirects returns the NumRedirects field if non-nil, zero value otherwise.

### GetNumRedirectsOk

`func (o *HttpTestResult) GetNumRedirectsOk() (*int32, bool)`

GetNumRedirectsOk returns a tuple with the NumRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumRedirects

`func (o *HttpTestResult) SetNumRedirects(v int32)`

SetNumRedirects sets NumRedirects field to given value.

### HasNumRedirects

`func (o *HttpTestResult) HasNumRedirects() bool`

HasNumRedirects returns a boolean if a field has been set.


### GetRedirectTime

`func (o *HttpTestResult) GetRedirectTime() int32`

GetRedirectTime returns the RedirectTime field if non-nil, zero value otherwise.

### GetRedirectTimeOk

`func (o *HttpTestResult) GetRedirectTimeOk() (*int32, bool)`

GetRedirectTimeOk returns a tuple with the RedirectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectTime

`func (o *HttpTestResult) SetRedirectTime(v int32)`

SetRedirectTime sets RedirectTime field to given value.

### HasRedirectTime

`func (o *HttpTestResult) HasRedirectTime() bool`

HasRedirectTime returns a boolean if a field has been set.


### GetDnsTime

`func (o *HttpTestResult) GetDnsTime() int32`

GetDnsTime returns the DnsTime field if non-nil, zero value otherwise.

### GetDnsTimeOk

`func (o *HttpTestResult) GetDnsTimeOk() (*int32, bool)`

GetDnsTimeOk returns a tuple with the DnsTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTime

`func (o *HttpTestResult) SetDnsTime(v int32)`

SetDnsTime sets DnsTime field to given value.

### HasDnsTime

`func (o *HttpTestResult) HasDnsTime() bool`

HasDnsTime returns a boolean if a field has been set.


### GetDnsServerMeasurement

`func (o *HttpTestResult) GetDnsServerMeasurement() DnsServerMeasurement`

GetDnsServerMeasurement returns the DnsServerMeasurement field if non-nil, zero value otherwise.

### GetDnsServerMeasurementOk

`func (o *HttpTestResult) GetDnsServerMeasurementOk() (*DnsServerMeasurement, bool)`

GetDnsServerMeasurementOk returns a tuple with the DnsServerMeasurement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsServerMeasurement

`func (o *HttpTestResult) SetDnsServerMeasurement(v DnsServerMeasurement)`

SetDnsServerMeasurement sets DnsServerMeasurement field to given value.

### HasDnsServerMeasurement

`func (o *HttpTestResult) HasDnsServerMeasurement() bool`

HasDnsServerMeasurement returns a boolean if a field has been set.


### GetSslTime

`func (o *HttpTestResult) GetSslTime() int32`

GetSslTime returns the SslTime field if non-nil, zero value otherwise.

### GetSslTimeOk

`func (o *HttpTestResult) GetSslTimeOk() (*int32, bool)`

GetSslTimeOk returns a tuple with the SslTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslTime

`func (o *HttpTestResult) SetSslTime(v int32)`

SetSslTime sets SslTime field to given value.

### HasSslTime

`func (o *HttpTestResult) HasSslTime() bool`

HasSslTime returns a boolean if a field has been set.


### GetConnectTime

`func (o *HttpTestResult) GetConnectTime() int32`

GetConnectTime returns the ConnectTime field if non-nil, zero value otherwise.

### GetConnectTimeOk

`func (o *HttpTestResult) GetConnectTimeOk() (*int32, bool)`

GetConnectTimeOk returns a tuple with the ConnectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectTime

`func (o *HttpTestResult) SetConnectTime(v int32)`

SetConnectTime sets ConnectTime field to given value.

### HasConnectTime

`func (o *HttpTestResult) HasConnectTime() bool`

HasConnectTime returns a boolean if a field has been set.


### GetWaitTime

`func (o *HttpTestResult) GetWaitTime() int32`

GetWaitTime returns the WaitTime field if non-nil, zero value otherwise.

### GetWaitTimeOk

`func (o *HttpTestResult) GetWaitTimeOk() (*int32, bool)`

GetWaitTimeOk returns a tuple with the WaitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTime

`func (o *HttpTestResult) SetWaitTime(v int32)`

SetWaitTime sets WaitTime field to given value.

### HasWaitTime

`func (o *HttpTestResult) HasWaitTime() bool`

HasWaitTime returns a boolean if a field has been set.


### GetReceiveTime

`func (o *HttpTestResult) GetReceiveTime() int32`

GetReceiveTime returns the ReceiveTime field if non-nil, zero value otherwise.

### GetReceiveTimeOk

`func (o *HttpTestResult) GetReceiveTimeOk() (*int32, bool)`

GetReceiveTimeOk returns a tuple with the ReceiveTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiveTime

`func (o *HttpTestResult) SetReceiveTime(v int32)`

SetReceiveTime sets ReceiveTime field to given value.

### HasReceiveTime

`func (o *HttpTestResult) HasReceiveTime() bool`

HasReceiveTime returns a boolean if a field has been set.


### GetWireSize

`func (o *HttpTestResult) GetWireSize() int32`

GetWireSize returns the WireSize field if non-nil, zero value otherwise.

### GetWireSizeOk

`func (o *HttpTestResult) GetWireSizeOk() (*int32, bool)`

GetWireSizeOk returns a tuple with the WireSize field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWireSize

`func (o *HttpTestResult) SetWireSize(v int32)`

SetWireSize sets WireSize field to given value.

### HasWireSize

`func (o *HttpTestResult) HasWireSize() bool`

HasWireSize returns a boolean if a field has been set.


### GetResponseTime

`func (o *HttpTestResult) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *HttpTestResult) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *HttpTestResult) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *HttpTestResult) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetThroughput

`func (o *HttpTestResult) GetThroughput() float64`

GetThroughput returns the Throughput field if non-nil, zero value otherwise.

### GetThroughputOk

`func (o *HttpTestResult) GetThroughputOk() (*float64, bool)`

GetThroughputOk returns a tuple with the Throughput field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThroughput

`func (o *HttpTestResult) SetThroughput(v float64)`

SetThroughput sets Throughput field to given value.

### HasThroughput

`func (o *HttpTestResult) HasThroughput() bool`

HasThroughput returns a boolean if a field has been set.


### GetTotalTime

`func (o *HttpTestResult) GetTotalTime() int32`

GetTotalTime returns the TotalTime field if non-nil, zero value otherwise.

### GetTotalTimeOk

`func (o *HttpTestResult) GetTotalTimeOk() (*int32, bool)`

GetTotalTimeOk returns a tuple with the TotalTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalTime

`func (o *HttpTestResult) SetTotalTime(v int32)`

SetTotalTime sets TotalTime field to given value.

### HasTotalTime

`func (o *HttpTestResult) HasTotalTime() bool`

HasTotalTime returns a boolean if a field has been set.


### GetHeaders

`func (o *HttpTestResult) GetHeaders() HttpTestResultHeaders`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *HttpTestResult) GetHeadersOk() (*HttpTestResultHeaders, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *HttpTestResult) SetHeaders(v HttpTestResultHeaders)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *HttpTestResult) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetErrorType

`func (o *HttpTestResult) GetErrorType() string`

GetErrorType returns the ErrorType field if non-nil, zero value otherwise.

### GetErrorTypeOk

`func (o *HttpTestResult) GetErrorTypeOk() (*string, bool)`

GetErrorTypeOk returns a tuple with the ErrorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorType

`func (o *HttpTestResult) SetErrorType(v string)`

SetErrorType sets ErrorType field to given value.

### HasErrorType

`func (o *HttpTestResult) HasErrorType() bool`

HasErrorType returns a boolean if a field has been set.


### GetErrorDetails

`func (o *HttpTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *HttpTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *HttpTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *HttpTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetSslCipher

`func (o *HttpTestResult) GetSslCipher() string`

GetSslCipher returns the SslCipher field if non-nil, zero value otherwise.

### GetSslCipherOk

`func (o *HttpTestResult) GetSslCipherOk() (*string, bool)`

GetSslCipherOk returns a tuple with the SslCipher field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslCipher

`func (o *HttpTestResult) SetSslCipher(v string)`

SetSslCipher sets SslCipher field to given value.

### HasSslCipher

`func (o *HttpTestResult) HasSslCipher() bool`

HasSslCipher returns a boolean if a field has been set.


### GetSslVersion

`func (o *HttpTestResult) GetSslVersion() string`

GetSslVersion returns the SslVersion field if non-nil, zero value otherwise.

### GetSslVersionOk

`func (o *HttpTestResult) GetSslVersionOk() (*string, bool)`

GetSslVersionOk returns a tuple with the SslVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersion

`func (o *HttpTestResult) SetSslVersion(v string)`

SetSslVersion sets SslVersion field to given value.

### HasSslVersion

`func (o *HttpTestResult) HasSslVersion() bool`

HasSslVersion returns a boolean if a field has been set.


### GetSslCertificates

`func (o *HttpTestResult) GetSslCertificates() []SslCert`

GetSslCertificates returns the SslCertificates field if non-nil, zero value otherwise.

### GetSslCertificatesOk

`func (o *HttpTestResult) GetSslCertificatesOk() ([]SslCert, bool)`

GetSslCertificatesOk returns a tuple with the SslCertificates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslCertificates

`func (o *HttpTestResult) SetSslCertificates(v []SslCert)`

SetSslCertificates sets SslCertificates field to given value.

### HasSslCertificates

`func (o *HttpTestResult) HasSslCertificates() bool`

HasSslCertificates returns a boolean if a field has been set.


### GetHealthScore

`func (o *HttpTestResult) GetHealthScore() float32`

GetHealthScore returns the HealthScore field if non-nil, zero value otherwise.

### GetHealthScoreOk

`func (o *HttpTestResult) GetHealthScoreOk() (*float32, bool)`

GetHealthScoreOk returns a tuple with the HealthScore field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHealthScore

`func (o *HttpTestResult) SetHealthScore(v float32)`

SetHealthScore sets HealthScore field to given value.

### HasHealthScore

`func (o *HttpTestResult) HasHealthScore() bool`

HasHealthScore returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


