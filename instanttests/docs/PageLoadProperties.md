# PageLoadProperties

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthType** | Pointer to [**TestAuthType**](TestAuthType.md) |  | [optional] [default to "none"]
**BandwidthMeasurements** | Pointer to **bool** | Set to &#x60;true&#x60; to enable bandwidth measurements, only applies to Enterprise agents assigned to the test. | [optional] 
**ClientCertificate** | Pointer to **string** | String representation (containing newline characters) of client certificate, the private key must be placed first, then the certificate. | [optional] 
**ContentRegex** | Pointer to **string** | Content regex, this field does not require escaping. | [optional] 
**CustomHeaders** | Pointer to [**TestCustomHeaders**](TestCustomHeaders.md) |  | [optional] 
**DesiredStatusCode** | Pointer to **string** | Specify the HTTP status code value that indicates a successful response. The default value accepts any 2xx or 3xx status code. | [optional] [default to "default"]
**DistributedTracing** | Pointer to **bool** | Adds distributed tracing headers to API requests using B3 and W3C standards. | [optional] 
**DownloadLimit** | Pointer to **int32** | Specifies maximum number of bytes to download from the target object. | [optional] 
**DnsOverride** | Pointer to **string** | IP address to use for DNS override. | [optional] 
**HttpTargetTime** | Pointer to **int32** | Target time for HTTP server completion, specified in milliseconds. | [optional] 
**HttpTimeLimit** | Pointer to **int32** | HTTP time limit in seconds. | [optional] [default to 5]
**HttpVersion** | Pointer to **int32** | HTTP protocol version. Set to &#39;2&#39; to prefer HTTP/2, or &#39;1&#39; to use only HTTP/1.1. | [optional] [default to 2]
**IncludeHeaders** | Pointer to **bool** | Set to &#x60;true&#x60; to capture response headers for objects loaded by the test. | [optional] [default to true]
**MtuMeasurements** | Pointer to **bool** | Set &#x60;true&#x60; to measure MTU sizes on network from agents to the target. | [optional] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**NumPathTraces** | Pointer to **int32** | Number of path traces executed by the agent. | [optional] [default to 3]
**OAuth** | Pointer to [**OAuth**](OAuth.md) |  | [optional] 
**Password** | Pointer to **string** | Password for Basic/NTLM authentication. | [optional] 
**PathTraceMode** | Pointer to [**TestPathTraceMode**](TestPathTraceMode.md) |  | [optional] [default to "classic"]
**ProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**Protocol** | Pointer to [**TestProtocol**](TestProtocol.md) |  | [optional] [default to "tcp"]
**SslVersion** | Pointer to **string** | Reflects the verbose SSL protocol version used by a test. | [optional] [readonly] 
**SslVersionId** | Pointer to [**TestSslVersionId**](TestSslVersionId.md) |  | [optional] [default to "0"]
**Url** | **string** | Target for the test. | 
**UseNtlm** | Pointer to **bool** | Set to true to use NTLM, false to use Basic Authentication. Requires username and password to be set. | [optional] 
**UserAgent** | Pointer to **string** | User-agent string to be provided during the test. | [optional] 
**Username** | Pointer to **string** | Username for Basic/NTLM authentication. | [optional] 
**VerifyCertificate** | Pointer to **bool** | Ignore or acknowledge certificate errors. Set to false to ignore certificate errors. | [optional] [default to false]
**AllowUnsafeLegacyRenegotiation** | Pointer to **bool** | Allows TLS renegotiation with servers not supporting RFC 5746. Default Set to true to allow unsafe legacy renegotiation. | [optional] [default to true]
**FollowRedirects** | Pointer to **bool** | To disable following HTTP/301 or HTTP/302 redirect directives, set this parameter to &#x60;false&#x60;. | [optional] [default to true]
**FixedPacketRate** | Pointer to **int32** | Sets packets rate sent to measure the network in packets per second. | [optional] 
**OverrideAgentProxy** | Pointer to **bool** | Flag indicating if a proxy other than the default should be used. To override the default proxy for agents, set to &#x60;true&#x60; and specify a value for &#x60;overrideProxyId&#x60;. | [optional] [default to false]
**OverrideProxyId** | Pointer to **string** | ID of the proxy to be used if the default proxy is overridden. | [optional] 
**CollectProxyNetworkData** | Pointer to **bool** | Indicates whether network data to the proxy should be collected. | [optional] [default to false]
**VaultCredentials** | Pointer to [**[]TestVaultCredential**](TestVaultCredential.md) | List of credential IDs that are stored in an external vault. | [optional] 
**EmulatedDeviceId** | Pointer to **string** | ID of the emulated device, if one was given when the test was created. | [optional] 
**PageLoadTargetTime** | Pointer to **int32** | Target time for page load completion, specified in seconds and cannot exceed the &#x60;pageLoadTimeLimit&#x60;. | [optional] 
**PageLoadTimeLimit** | Pointer to **int32** | Page load time limit. Must be larger than the &#x60;httpTimeLimit&#x60;. | [optional] [default to 10]
**BlockDomains** | Pointer to **string** | Domains or full object URLs to be excluded from metrics and waterfall data for transaction tests. | [optional] 
**DisableScreenshot** | Pointer to **bool** | Enables or disables screenshots on error. Set true to not capture | [optional] [default to false]
**AllowMicAndCamera** | Pointer to **bool** | Set true allow the use of a fake mic and camera in the browser. | [optional] [default to false]
**AllowGeolocation** | Pointer to **bool** | Set true to use the agent’s geolocation by the web page. | [optional] [default to false]
**BrowserLanguage** | Pointer to **string** | Set one of the available browser language that you want to use to configure the browser. | [optional] 
**ChromeOptions** | Pointer to **string** | Command-line options passed to Chrome when running the test. | [optional] [default to ""]
**ChromePolicies** | Pointer to **string** | JSON string of Chrome policy settings to apply. | [optional] [default to "{}"]
**ChromiumTrack** | Pointer to [**TestChromiumTrack**](TestChromiumTrack.md) |  | [optional] [default to "stable"]
**PageLoadingStrategy** | Pointer to [**TestPageLoadingStrategy**](TestPageLoadingStrategy.md) |  | [optional] [default to "normal"]
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**Type** | Pointer to **string** |  | [optional] [readonly] 
**IdentifyAgentTrafficWithUserAgent** | Pointer to **bool** | Determines how agent traffic is identified:  * &#x60;false&#x60;: Adds the &#x60;x-thousandeyes-agent: yes&#x60; header. * &#x60;true&#x60;: Appends &#x60;(ThousandEyes Agent)&#x60; to the &#x60;user-agent&#x60; header.  For more information, see [Notes on Agent ID Strategy](https://docs.thousandeyes.com/product-documentation/browser-synthetics/test-settings-page-load-transaction#notes-on-agent-id-strategy).  | [optional] [default to false]

## Methods

### NewPageLoadProperties

`func NewPageLoadProperties(url string) *PageLoadProperties`

NewPageLoadProperties instantiates a new PageLoadProperties object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageLoadPropertiesWithDefaults

`func NewPageLoadPropertiesWithDefaults() *PageLoadProperties`

NewPageLoadPropertiesWithDefaults instantiates a new PageLoadProperties object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthType

`func (o *PageLoadProperties) GetAuthType() TestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *PageLoadProperties) GetAuthTypeOk() (*TestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *PageLoadProperties) SetAuthType(v TestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *PageLoadProperties) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetBandwidthMeasurements

`func (o *PageLoadProperties) GetBandwidthMeasurements() bool`

GetBandwidthMeasurements returns the BandwidthMeasurements field if non-nil, zero value otherwise.

### GetBandwidthMeasurementsOk

`func (o *PageLoadProperties) GetBandwidthMeasurementsOk() (*bool, bool)`

GetBandwidthMeasurementsOk returns a tuple with the BandwidthMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthMeasurements

`func (o *PageLoadProperties) SetBandwidthMeasurements(v bool)`

SetBandwidthMeasurements sets BandwidthMeasurements field to given value.

### HasBandwidthMeasurements

`func (o *PageLoadProperties) HasBandwidthMeasurements() bool`

HasBandwidthMeasurements returns a boolean if a field has been set.


### GetClientCertificate

`func (o *PageLoadProperties) GetClientCertificate() string`

GetClientCertificate returns the ClientCertificate field if non-nil, zero value otherwise.

### GetClientCertificateOk

`func (o *PageLoadProperties) GetClientCertificateOk() (*string, bool)`

GetClientCertificateOk returns a tuple with the ClientCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCertificate

`func (o *PageLoadProperties) SetClientCertificate(v string)`

SetClientCertificate sets ClientCertificate field to given value.

### HasClientCertificate

`func (o *PageLoadProperties) HasClientCertificate() bool`

HasClientCertificate returns a boolean if a field has been set.


### GetContentRegex

`func (o *PageLoadProperties) GetContentRegex() string`

GetContentRegex returns the ContentRegex field if non-nil, zero value otherwise.

### GetContentRegexOk

`func (o *PageLoadProperties) GetContentRegexOk() (*string, bool)`

GetContentRegexOk returns a tuple with the ContentRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRegex

`func (o *PageLoadProperties) SetContentRegex(v string)`

SetContentRegex sets ContentRegex field to given value.

### HasContentRegex

`func (o *PageLoadProperties) HasContentRegex() bool`

HasContentRegex returns a boolean if a field has been set.


### GetCustomHeaders

`func (o *PageLoadProperties) GetCustomHeaders() TestCustomHeaders`

GetCustomHeaders returns the CustomHeaders field if non-nil, zero value otherwise.

### GetCustomHeadersOk

`func (o *PageLoadProperties) GetCustomHeadersOk() (*TestCustomHeaders, bool)`

GetCustomHeadersOk returns a tuple with the CustomHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomHeaders

`func (o *PageLoadProperties) SetCustomHeaders(v TestCustomHeaders)`

SetCustomHeaders sets CustomHeaders field to given value.

### HasCustomHeaders

`func (o *PageLoadProperties) HasCustomHeaders() bool`

HasCustomHeaders returns a boolean if a field has been set.


### GetDesiredStatusCode

`func (o *PageLoadProperties) GetDesiredStatusCode() string`

GetDesiredStatusCode returns the DesiredStatusCode field if non-nil, zero value otherwise.

### GetDesiredStatusCodeOk

`func (o *PageLoadProperties) GetDesiredStatusCodeOk() (*string, bool)`

GetDesiredStatusCodeOk returns a tuple with the DesiredStatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDesiredStatusCode

`func (o *PageLoadProperties) SetDesiredStatusCode(v string)`

SetDesiredStatusCode sets DesiredStatusCode field to given value.

### HasDesiredStatusCode

`func (o *PageLoadProperties) HasDesiredStatusCode() bool`

HasDesiredStatusCode returns a boolean if a field has been set.


### GetDistributedTracing

`func (o *PageLoadProperties) GetDistributedTracing() bool`

GetDistributedTracing returns the DistributedTracing field if non-nil, zero value otherwise.

### GetDistributedTracingOk

`func (o *PageLoadProperties) GetDistributedTracingOk() (*bool, bool)`

GetDistributedTracingOk returns a tuple with the DistributedTracing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistributedTracing

`func (o *PageLoadProperties) SetDistributedTracing(v bool)`

SetDistributedTracing sets DistributedTracing field to given value.

### HasDistributedTracing

`func (o *PageLoadProperties) HasDistributedTracing() bool`

HasDistributedTracing returns a boolean if a field has been set.


### GetDownloadLimit

`func (o *PageLoadProperties) GetDownloadLimit() int32`

GetDownloadLimit returns the DownloadLimit field if non-nil, zero value otherwise.

### GetDownloadLimitOk

`func (o *PageLoadProperties) GetDownloadLimitOk() (*int32, bool)`

GetDownloadLimitOk returns a tuple with the DownloadLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadLimit

`func (o *PageLoadProperties) SetDownloadLimit(v int32)`

SetDownloadLimit sets DownloadLimit field to given value.

### HasDownloadLimit

`func (o *PageLoadProperties) HasDownloadLimit() bool`

HasDownloadLimit returns a boolean if a field has been set.


### GetDnsOverride

`func (o *PageLoadProperties) GetDnsOverride() string`

GetDnsOverride returns the DnsOverride field if non-nil, zero value otherwise.

### GetDnsOverrideOk

`func (o *PageLoadProperties) GetDnsOverrideOk() (*string, bool)`

GetDnsOverrideOk returns a tuple with the DnsOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsOverride

`func (o *PageLoadProperties) SetDnsOverride(v string)`

SetDnsOverride sets DnsOverride field to given value.

### HasDnsOverride

`func (o *PageLoadProperties) HasDnsOverride() bool`

HasDnsOverride returns a boolean if a field has been set.


### GetHttpTargetTime

`func (o *PageLoadProperties) GetHttpTargetTime() int32`

GetHttpTargetTime returns the HttpTargetTime field if non-nil, zero value otherwise.

### GetHttpTargetTimeOk

`func (o *PageLoadProperties) GetHttpTargetTimeOk() (*int32, bool)`

GetHttpTargetTimeOk returns a tuple with the HttpTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTargetTime

`func (o *PageLoadProperties) SetHttpTargetTime(v int32)`

SetHttpTargetTime sets HttpTargetTime field to given value.

### HasHttpTargetTime

`func (o *PageLoadProperties) HasHttpTargetTime() bool`

HasHttpTargetTime returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *PageLoadProperties) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *PageLoadProperties) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *PageLoadProperties) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *PageLoadProperties) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetHttpVersion

`func (o *PageLoadProperties) GetHttpVersion() int32`

GetHttpVersion returns the HttpVersion field if non-nil, zero value otherwise.

### GetHttpVersionOk

`func (o *PageLoadProperties) GetHttpVersionOk() (*int32, bool)`

GetHttpVersionOk returns a tuple with the HttpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpVersion

`func (o *PageLoadProperties) SetHttpVersion(v int32)`

SetHttpVersion sets HttpVersion field to given value.

### HasHttpVersion

`func (o *PageLoadProperties) HasHttpVersion() bool`

HasHttpVersion returns a boolean if a field has been set.


### GetIncludeHeaders

`func (o *PageLoadProperties) GetIncludeHeaders() bool`

GetIncludeHeaders returns the IncludeHeaders field if non-nil, zero value otherwise.

### GetIncludeHeadersOk

`func (o *PageLoadProperties) GetIncludeHeadersOk() (*bool, bool)`

GetIncludeHeadersOk returns a tuple with the IncludeHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeHeaders

`func (o *PageLoadProperties) SetIncludeHeaders(v bool)`

SetIncludeHeaders sets IncludeHeaders field to given value.

### HasIncludeHeaders

`func (o *PageLoadProperties) HasIncludeHeaders() bool`

HasIncludeHeaders returns a boolean if a field has been set.


### GetMtuMeasurements

`func (o *PageLoadProperties) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *PageLoadProperties) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *PageLoadProperties) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *PageLoadProperties) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *PageLoadProperties) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *PageLoadProperties) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *PageLoadProperties) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *PageLoadProperties) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *PageLoadProperties) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *PageLoadProperties) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *PageLoadProperties) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *PageLoadProperties) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetOAuth

`func (o *PageLoadProperties) GetOAuth() OAuth`

GetOAuth returns the OAuth field if non-nil, zero value otherwise.

### GetOAuthOk

`func (o *PageLoadProperties) GetOAuthOk() (*OAuth, bool)`

GetOAuthOk returns a tuple with the OAuth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOAuth

`func (o *PageLoadProperties) SetOAuth(v OAuth)`

SetOAuth sets OAuth field to given value.

### HasOAuth

`func (o *PageLoadProperties) HasOAuth() bool`

HasOAuth returns a boolean if a field has been set.


### GetPassword

`func (o *PageLoadProperties) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *PageLoadProperties) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *PageLoadProperties) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *PageLoadProperties) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *PageLoadProperties) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *PageLoadProperties) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *PageLoadProperties) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *PageLoadProperties) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *PageLoadProperties) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *PageLoadProperties) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *PageLoadProperties) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *PageLoadProperties) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetProtocol

`func (o *PageLoadProperties) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *PageLoadProperties) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *PageLoadProperties) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *PageLoadProperties) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetSslVersion

`func (o *PageLoadProperties) GetSslVersion() string`

GetSslVersion returns the SslVersion field if non-nil, zero value otherwise.

### GetSslVersionOk

`func (o *PageLoadProperties) GetSslVersionOk() (*string, bool)`

GetSslVersionOk returns a tuple with the SslVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersion

`func (o *PageLoadProperties) SetSslVersion(v string)`

SetSslVersion sets SslVersion field to given value.

### HasSslVersion

`func (o *PageLoadProperties) HasSslVersion() bool`

HasSslVersion returns a boolean if a field has been set.


### GetSslVersionId

`func (o *PageLoadProperties) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *PageLoadProperties) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *PageLoadProperties) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *PageLoadProperties) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetUrl

`func (o *PageLoadProperties) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *PageLoadProperties) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *PageLoadProperties) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetUseNtlm

`func (o *PageLoadProperties) GetUseNtlm() bool`

GetUseNtlm returns the UseNtlm field if non-nil, zero value otherwise.

### GetUseNtlmOk

`func (o *PageLoadProperties) GetUseNtlmOk() (*bool, bool)`

GetUseNtlmOk returns a tuple with the UseNtlm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseNtlm

`func (o *PageLoadProperties) SetUseNtlm(v bool)`

SetUseNtlm sets UseNtlm field to given value.

### HasUseNtlm

`func (o *PageLoadProperties) HasUseNtlm() bool`

HasUseNtlm returns a boolean if a field has been set.


### GetUserAgent

`func (o *PageLoadProperties) GetUserAgent() string`

GetUserAgent returns the UserAgent field if non-nil, zero value otherwise.

### GetUserAgentOk

`func (o *PageLoadProperties) GetUserAgentOk() (*string, bool)`

GetUserAgentOk returns a tuple with the UserAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserAgent

`func (o *PageLoadProperties) SetUserAgent(v string)`

SetUserAgent sets UserAgent field to given value.

### HasUserAgent

`func (o *PageLoadProperties) HasUserAgent() bool`

HasUserAgent returns a boolean if a field has been set.


### GetUsername

`func (o *PageLoadProperties) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *PageLoadProperties) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *PageLoadProperties) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *PageLoadProperties) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *PageLoadProperties) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *PageLoadProperties) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *PageLoadProperties) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *PageLoadProperties) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetAllowUnsafeLegacyRenegotiation

`func (o *PageLoadProperties) GetAllowUnsafeLegacyRenegotiation() bool`

GetAllowUnsafeLegacyRenegotiation returns the AllowUnsafeLegacyRenegotiation field if non-nil, zero value otherwise.

### GetAllowUnsafeLegacyRenegotiationOk

`func (o *PageLoadProperties) GetAllowUnsafeLegacyRenegotiationOk() (*bool, bool)`

GetAllowUnsafeLegacyRenegotiationOk returns a tuple with the AllowUnsafeLegacyRenegotiation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowUnsafeLegacyRenegotiation

`func (o *PageLoadProperties) SetAllowUnsafeLegacyRenegotiation(v bool)`

SetAllowUnsafeLegacyRenegotiation sets AllowUnsafeLegacyRenegotiation field to given value.

### HasAllowUnsafeLegacyRenegotiation

`func (o *PageLoadProperties) HasAllowUnsafeLegacyRenegotiation() bool`

HasAllowUnsafeLegacyRenegotiation returns a boolean if a field has been set.


### GetFollowRedirects

`func (o *PageLoadProperties) GetFollowRedirects() bool`

GetFollowRedirects returns the FollowRedirects field if non-nil, zero value otherwise.

### GetFollowRedirectsOk

`func (o *PageLoadProperties) GetFollowRedirectsOk() (*bool, bool)`

GetFollowRedirectsOk returns a tuple with the FollowRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollowRedirects

`func (o *PageLoadProperties) SetFollowRedirects(v bool)`

SetFollowRedirects sets FollowRedirects field to given value.

### HasFollowRedirects

`func (o *PageLoadProperties) HasFollowRedirects() bool`

HasFollowRedirects returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *PageLoadProperties) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *PageLoadProperties) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *PageLoadProperties) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *PageLoadProperties) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetOverrideAgentProxy

`func (o *PageLoadProperties) GetOverrideAgentProxy() bool`

GetOverrideAgentProxy returns the OverrideAgentProxy field if non-nil, zero value otherwise.

### GetOverrideAgentProxyOk

`func (o *PageLoadProperties) GetOverrideAgentProxyOk() (*bool, bool)`

GetOverrideAgentProxyOk returns a tuple with the OverrideAgentProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideAgentProxy

`func (o *PageLoadProperties) SetOverrideAgentProxy(v bool)`

SetOverrideAgentProxy sets OverrideAgentProxy field to given value.

### HasOverrideAgentProxy

`func (o *PageLoadProperties) HasOverrideAgentProxy() bool`

HasOverrideAgentProxy returns a boolean if a field has been set.


### GetOverrideProxyId

`func (o *PageLoadProperties) GetOverrideProxyId() string`

GetOverrideProxyId returns the OverrideProxyId field if non-nil, zero value otherwise.

### GetOverrideProxyIdOk

`func (o *PageLoadProperties) GetOverrideProxyIdOk() (*string, bool)`

GetOverrideProxyIdOk returns a tuple with the OverrideProxyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideProxyId

`func (o *PageLoadProperties) SetOverrideProxyId(v string)`

SetOverrideProxyId sets OverrideProxyId field to given value.

### HasOverrideProxyId

`func (o *PageLoadProperties) HasOverrideProxyId() bool`

HasOverrideProxyId returns a boolean if a field has been set.


### GetCollectProxyNetworkData

`func (o *PageLoadProperties) GetCollectProxyNetworkData() bool`

GetCollectProxyNetworkData returns the CollectProxyNetworkData field if non-nil, zero value otherwise.

### GetCollectProxyNetworkDataOk

`func (o *PageLoadProperties) GetCollectProxyNetworkDataOk() (*bool, bool)`

GetCollectProxyNetworkDataOk returns a tuple with the CollectProxyNetworkData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectProxyNetworkData

`func (o *PageLoadProperties) SetCollectProxyNetworkData(v bool)`

SetCollectProxyNetworkData sets CollectProxyNetworkData field to given value.

### HasCollectProxyNetworkData

`func (o *PageLoadProperties) HasCollectProxyNetworkData() bool`

HasCollectProxyNetworkData returns a boolean if a field has been set.


### GetVaultCredentials

`func (o *PageLoadProperties) GetVaultCredentials() []TestVaultCredential`

GetVaultCredentials returns the VaultCredentials field if non-nil, zero value otherwise.

### GetVaultCredentialsOk

`func (o *PageLoadProperties) GetVaultCredentialsOk() ([]TestVaultCredential, bool)`

GetVaultCredentialsOk returns a tuple with the VaultCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultCredentials

`func (o *PageLoadProperties) SetVaultCredentials(v []TestVaultCredential)`

SetVaultCredentials sets VaultCredentials field to given value.

### HasVaultCredentials

`func (o *PageLoadProperties) HasVaultCredentials() bool`

HasVaultCredentials returns a boolean if a field has been set.


### GetEmulatedDeviceId

`func (o *PageLoadProperties) GetEmulatedDeviceId() string`

GetEmulatedDeviceId returns the EmulatedDeviceId field if non-nil, zero value otherwise.

### GetEmulatedDeviceIdOk

`func (o *PageLoadProperties) GetEmulatedDeviceIdOk() (*string, bool)`

GetEmulatedDeviceIdOk returns a tuple with the EmulatedDeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmulatedDeviceId

`func (o *PageLoadProperties) SetEmulatedDeviceId(v string)`

SetEmulatedDeviceId sets EmulatedDeviceId field to given value.

### HasEmulatedDeviceId

`func (o *PageLoadProperties) HasEmulatedDeviceId() bool`

HasEmulatedDeviceId returns a boolean if a field has been set.


### GetPageLoadTargetTime

`func (o *PageLoadProperties) GetPageLoadTargetTime() int32`

GetPageLoadTargetTime returns the PageLoadTargetTime field if non-nil, zero value otherwise.

### GetPageLoadTargetTimeOk

`func (o *PageLoadProperties) GetPageLoadTargetTimeOk() (*int32, bool)`

GetPageLoadTargetTimeOk returns a tuple with the PageLoadTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageLoadTargetTime

`func (o *PageLoadProperties) SetPageLoadTargetTime(v int32)`

SetPageLoadTargetTime sets PageLoadTargetTime field to given value.

### HasPageLoadTargetTime

`func (o *PageLoadProperties) HasPageLoadTargetTime() bool`

HasPageLoadTargetTime returns a boolean if a field has been set.


### GetPageLoadTimeLimit

`func (o *PageLoadProperties) GetPageLoadTimeLimit() int32`

GetPageLoadTimeLimit returns the PageLoadTimeLimit field if non-nil, zero value otherwise.

### GetPageLoadTimeLimitOk

`func (o *PageLoadProperties) GetPageLoadTimeLimitOk() (*int32, bool)`

GetPageLoadTimeLimitOk returns a tuple with the PageLoadTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageLoadTimeLimit

`func (o *PageLoadProperties) SetPageLoadTimeLimit(v int32)`

SetPageLoadTimeLimit sets PageLoadTimeLimit field to given value.

### HasPageLoadTimeLimit

`func (o *PageLoadProperties) HasPageLoadTimeLimit() bool`

HasPageLoadTimeLimit returns a boolean if a field has been set.


### GetBlockDomains

`func (o *PageLoadProperties) GetBlockDomains() string`

GetBlockDomains returns the BlockDomains field if non-nil, zero value otherwise.

### GetBlockDomainsOk

`func (o *PageLoadProperties) GetBlockDomainsOk() (*string, bool)`

GetBlockDomainsOk returns a tuple with the BlockDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockDomains

`func (o *PageLoadProperties) SetBlockDomains(v string)`

SetBlockDomains sets BlockDomains field to given value.

### HasBlockDomains

`func (o *PageLoadProperties) HasBlockDomains() bool`

HasBlockDomains returns a boolean if a field has been set.


### GetDisableScreenshot

`func (o *PageLoadProperties) GetDisableScreenshot() bool`

GetDisableScreenshot returns the DisableScreenshot field if non-nil, zero value otherwise.

### GetDisableScreenshotOk

`func (o *PageLoadProperties) GetDisableScreenshotOk() (*bool, bool)`

GetDisableScreenshotOk returns a tuple with the DisableScreenshot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableScreenshot

`func (o *PageLoadProperties) SetDisableScreenshot(v bool)`

SetDisableScreenshot sets DisableScreenshot field to given value.

### HasDisableScreenshot

`func (o *PageLoadProperties) HasDisableScreenshot() bool`

HasDisableScreenshot returns a boolean if a field has been set.


### GetAllowMicAndCamera

`func (o *PageLoadProperties) GetAllowMicAndCamera() bool`

GetAllowMicAndCamera returns the AllowMicAndCamera field if non-nil, zero value otherwise.

### GetAllowMicAndCameraOk

`func (o *PageLoadProperties) GetAllowMicAndCameraOk() (*bool, bool)`

GetAllowMicAndCameraOk returns a tuple with the AllowMicAndCamera field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMicAndCamera

`func (o *PageLoadProperties) SetAllowMicAndCamera(v bool)`

SetAllowMicAndCamera sets AllowMicAndCamera field to given value.

### HasAllowMicAndCamera

`func (o *PageLoadProperties) HasAllowMicAndCamera() bool`

HasAllowMicAndCamera returns a boolean if a field has been set.


### GetAllowGeolocation

`func (o *PageLoadProperties) GetAllowGeolocation() bool`

GetAllowGeolocation returns the AllowGeolocation field if non-nil, zero value otherwise.

### GetAllowGeolocationOk

`func (o *PageLoadProperties) GetAllowGeolocationOk() (*bool, bool)`

GetAllowGeolocationOk returns a tuple with the AllowGeolocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowGeolocation

`func (o *PageLoadProperties) SetAllowGeolocation(v bool)`

SetAllowGeolocation sets AllowGeolocation field to given value.

### HasAllowGeolocation

`func (o *PageLoadProperties) HasAllowGeolocation() bool`

HasAllowGeolocation returns a boolean if a field has been set.


### GetBrowserLanguage

`func (o *PageLoadProperties) GetBrowserLanguage() string`

GetBrowserLanguage returns the BrowserLanguage field if non-nil, zero value otherwise.

### GetBrowserLanguageOk

`func (o *PageLoadProperties) GetBrowserLanguageOk() (*string, bool)`

GetBrowserLanguageOk returns a tuple with the BrowserLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowserLanguage

`func (o *PageLoadProperties) SetBrowserLanguage(v string)`

SetBrowserLanguage sets BrowserLanguage field to given value.

### HasBrowserLanguage

`func (o *PageLoadProperties) HasBrowserLanguage() bool`

HasBrowserLanguage returns a boolean if a field has been set.


### GetChromeOptions

`func (o *PageLoadProperties) GetChromeOptions() string`

GetChromeOptions returns the ChromeOptions field if non-nil, zero value otherwise.

### GetChromeOptionsOk

`func (o *PageLoadProperties) GetChromeOptionsOk() (*string, bool)`

GetChromeOptionsOk returns a tuple with the ChromeOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromeOptions

`func (o *PageLoadProperties) SetChromeOptions(v string)`

SetChromeOptions sets ChromeOptions field to given value.

### HasChromeOptions

`func (o *PageLoadProperties) HasChromeOptions() bool`

HasChromeOptions returns a boolean if a field has been set.


### GetChromePolicies

`func (o *PageLoadProperties) GetChromePolicies() string`

GetChromePolicies returns the ChromePolicies field if non-nil, zero value otherwise.

### GetChromePoliciesOk

`func (o *PageLoadProperties) GetChromePoliciesOk() (*string, bool)`

GetChromePoliciesOk returns a tuple with the ChromePolicies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromePolicies

`func (o *PageLoadProperties) SetChromePolicies(v string)`

SetChromePolicies sets ChromePolicies field to given value.

### HasChromePolicies

`func (o *PageLoadProperties) HasChromePolicies() bool`

HasChromePolicies returns a boolean if a field has been set.


### GetChromiumTrack

`func (o *PageLoadProperties) GetChromiumTrack() TestChromiumTrack`

GetChromiumTrack returns the ChromiumTrack field if non-nil, zero value otherwise.

### GetChromiumTrackOk

`func (o *PageLoadProperties) GetChromiumTrackOk() (*TestChromiumTrack, bool)`

GetChromiumTrackOk returns a tuple with the ChromiumTrack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromiumTrack

`func (o *PageLoadProperties) SetChromiumTrack(v TestChromiumTrack)`

SetChromiumTrack sets ChromiumTrack field to given value.

### HasChromiumTrack

`func (o *PageLoadProperties) HasChromiumTrack() bool`

HasChromiumTrack returns a boolean if a field has been set.


### GetPageLoadingStrategy

`func (o *PageLoadProperties) GetPageLoadingStrategy() TestPageLoadingStrategy`

GetPageLoadingStrategy returns the PageLoadingStrategy field if non-nil, zero value otherwise.

### GetPageLoadingStrategyOk

`func (o *PageLoadProperties) GetPageLoadingStrategyOk() (*TestPageLoadingStrategy, bool)`

GetPageLoadingStrategyOk returns a tuple with the PageLoadingStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageLoadingStrategy

`func (o *PageLoadProperties) SetPageLoadingStrategy(v TestPageLoadingStrategy)`

SetPageLoadingStrategy sets PageLoadingStrategy field to given value.

### HasPageLoadingStrategy

`func (o *PageLoadProperties) HasPageLoadingStrategy() bool`

HasPageLoadingStrategy returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *PageLoadProperties) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *PageLoadProperties) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *PageLoadProperties) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *PageLoadProperties) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetType

`func (o *PageLoadProperties) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PageLoadProperties) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PageLoadProperties) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *PageLoadProperties) HasType() bool`

HasType returns a boolean if a field has been set.


### GetIdentifyAgentTrafficWithUserAgent

`func (o *PageLoadProperties) GetIdentifyAgentTrafficWithUserAgent() bool`

GetIdentifyAgentTrafficWithUserAgent returns the IdentifyAgentTrafficWithUserAgent field if non-nil, zero value otherwise.

### GetIdentifyAgentTrafficWithUserAgentOk

`func (o *PageLoadProperties) GetIdentifyAgentTrafficWithUserAgentOk() (*bool, bool)`

GetIdentifyAgentTrafficWithUserAgentOk returns a tuple with the IdentifyAgentTrafficWithUserAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifyAgentTrafficWithUserAgent

`func (o *PageLoadProperties) SetIdentifyAgentTrafficWithUserAgent(v bool)`

SetIdentifyAgentTrafficWithUserAgent sets IdentifyAgentTrafficWithUserAgent field to given value.

### HasIdentifyAgentTrafficWithUserAgent

`func (o *PageLoadProperties) HasIdentifyAgentTrafficWithUserAgent() bool`

HasIdentifyAgentTrafficWithUserAgent returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


