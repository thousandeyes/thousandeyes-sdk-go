# WebTransactionInstantTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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
**Labels** | Pointer to [**[]TestLabel**](TestLabel.md) | Labels to which the test is assigned. This field is not returned for Instant Tests. | [optional] [readonly] 
**Tags** | Pointer to [**[]TestTag**](TestTag.md) | Tags assigned to the test. Returned only when &#x60;expand&#x3D;tag&#x60; is specified. This field is not returned for Instant Tests. For more information, see &#x60;/tags&#x60;. | [optional] [readonly] 
**SharedWithAccounts** | Pointer to [**[]SharedWithAccount**](SharedWithAccount.md) |  | [optional] [readonly] 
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
**EmulatedDeviceId** | Pointer to **string** | ID of the emulated device, if specified when the test was created. | [optional] 
**TargetTime** | Pointer to **int32** | Target completion time, in seconds. Defaults to 10. Cannot exceed the &#x60;timeLimit&#x60; value. | [optional] [default to 10]
**TimeLimit** | Pointer to **int32** | Time limit for transaction in seconds. | [optional] [default to 30]
**TransactionScript** | **string** | JavaScript of a web transaction test. Quotes must be escaped (precede \&quot; characters with \\ ). | 
**FlagCollectConsoleLogs** | Pointer to **bool** | Whether to collect console logs during script execution. | [optional] [default to false]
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
**IdentifyAgentTrafficWithUserAgent** | Pointer to **bool** | Determines how agent traffic is identified:  * &#x60;false&#x60;: Adds the &#x60;x-thousandeyes-agent: yes&#x60; header. * &#x60;true&#x60;: Appends &#x60;(ThousandEyes Agent)&#x60; to the &#x60;user-agent&#x60; header.  For more information, see [Notes on Agent ID Strategy](https://docs.thousandeyes.com/product-documentation/browser-synthetics/test-settings-page-load-transaction#notes-on-agent-id-strategy).  | [optional] [default to false]
**Credentials** | Pointer to **[]string** | Contains a list of credential IDs (get &#x60;credentialId&#x60; from &#x60;/credentials&#x60; endpoint). | [optional] 

## Methods

### NewWebTransactionInstantTest

`func NewWebTransactionInstantTest(url string, transactionScript string) *WebTransactionInstantTest`

NewWebTransactionInstantTest instantiates a new WebTransactionInstantTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWebTransactionInstantTestWithDefaults

`func NewWebTransactionInstantTestWithDefaults() *WebTransactionInstantTest`

NewWebTransactionInstantTestWithDefaults instantiates a new WebTransactionInstantTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *WebTransactionInstantTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *WebTransactionInstantTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *WebTransactionInstantTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *WebTransactionInstantTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *WebTransactionInstantTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *WebTransactionInstantTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *WebTransactionInstantTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *WebTransactionInstantTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *WebTransactionInstantTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *WebTransactionInstantTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *WebTransactionInstantTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *WebTransactionInstantTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *WebTransactionInstantTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *WebTransactionInstantTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *WebTransactionInstantTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *WebTransactionInstantTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *WebTransactionInstantTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *WebTransactionInstantTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *WebTransactionInstantTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *WebTransactionInstantTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *WebTransactionInstantTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *WebTransactionInstantTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *WebTransactionInstantTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *WebTransactionInstantTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *WebTransactionInstantTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *WebTransactionInstantTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *WebTransactionInstantTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *WebTransactionInstantTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *WebTransactionInstantTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *WebTransactionInstantTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *WebTransactionInstantTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *WebTransactionInstantTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *WebTransactionInstantTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *WebTransactionInstantTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *WebTransactionInstantTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *WebTransactionInstantTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *WebTransactionInstantTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *WebTransactionInstantTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *WebTransactionInstantTest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *WebTransactionInstantTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *WebTransactionInstantTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *WebTransactionInstantTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *WebTransactionInstantTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *WebTransactionInstantTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *WebTransactionInstantTest) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *WebTransactionInstantTest) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *WebTransactionInstantTest) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *WebTransactionInstantTest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *WebTransactionInstantTest) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *WebTransactionInstantTest) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *WebTransactionInstantTest) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *WebTransactionInstantTest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *WebTransactionInstantTest) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *WebTransactionInstantTest) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *WebTransactionInstantTest) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *WebTransactionInstantTest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetAuthType

`func (o *WebTransactionInstantTest) GetAuthType() TestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *WebTransactionInstantTest) GetAuthTypeOk() (*TestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *WebTransactionInstantTest) SetAuthType(v TestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *WebTransactionInstantTest) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetBandwidthMeasurements

`func (o *WebTransactionInstantTest) GetBandwidthMeasurements() bool`

GetBandwidthMeasurements returns the BandwidthMeasurements field if non-nil, zero value otherwise.

### GetBandwidthMeasurementsOk

`func (o *WebTransactionInstantTest) GetBandwidthMeasurementsOk() (*bool, bool)`

GetBandwidthMeasurementsOk returns a tuple with the BandwidthMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthMeasurements

`func (o *WebTransactionInstantTest) SetBandwidthMeasurements(v bool)`

SetBandwidthMeasurements sets BandwidthMeasurements field to given value.

### HasBandwidthMeasurements

`func (o *WebTransactionInstantTest) HasBandwidthMeasurements() bool`

HasBandwidthMeasurements returns a boolean if a field has been set.


### GetClientCertificate

`func (o *WebTransactionInstantTest) GetClientCertificate() string`

GetClientCertificate returns the ClientCertificate field if non-nil, zero value otherwise.

### GetClientCertificateOk

`func (o *WebTransactionInstantTest) GetClientCertificateOk() (*string, bool)`

GetClientCertificateOk returns a tuple with the ClientCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCertificate

`func (o *WebTransactionInstantTest) SetClientCertificate(v string)`

SetClientCertificate sets ClientCertificate field to given value.

### HasClientCertificate

`func (o *WebTransactionInstantTest) HasClientCertificate() bool`

HasClientCertificate returns a boolean if a field has been set.


### GetContentRegex

`func (o *WebTransactionInstantTest) GetContentRegex() string`

GetContentRegex returns the ContentRegex field if non-nil, zero value otherwise.

### GetContentRegexOk

`func (o *WebTransactionInstantTest) GetContentRegexOk() (*string, bool)`

GetContentRegexOk returns a tuple with the ContentRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRegex

`func (o *WebTransactionInstantTest) SetContentRegex(v string)`

SetContentRegex sets ContentRegex field to given value.

### HasContentRegex

`func (o *WebTransactionInstantTest) HasContentRegex() bool`

HasContentRegex returns a boolean if a field has been set.


### GetCustomHeaders

`func (o *WebTransactionInstantTest) GetCustomHeaders() TestCustomHeaders`

GetCustomHeaders returns the CustomHeaders field if non-nil, zero value otherwise.

### GetCustomHeadersOk

`func (o *WebTransactionInstantTest) GetCustomHeadersOk() (*TestCustomHeaders, bool)`

GetCustomHeadersOk returns a tuple with the CustomHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomHeaders

`func (o *WebTransactionInstantTest) SetCustomHeaders(v TestCustomHeaders)`

SetCustomHeaders sets CustomHeaders field to given value.

### HasCustomHeaders

`func (o *WebTransactionInstantTest) HasCustomHeaders() bool`

HasCustomHeaders returns a boolean if a field has been set.


### GetDesiredStatusCode

`func (o *WebTransactionInstantTest) GetDesiredStatusCode() string`

GetDesiredStatusCode returns the DesiredStatusCode field if non-nil, zero value otherwise.

### GetDesiredStatusCodeOk

`func (o *WebTransactionInstantTest) GetDesiredStatusCodeOk() (*string, bool)`

GetDesiredStatusCodeOk returns a tuple with the DesiredStatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDesiredStatusCode

`func (o *WebTransactionInstantTest) SetDesiredStatusCode(v string)`

SetDesiredStatusCode sets DesiredStatusCode field to given value.

### HasDesiredStatusCode

`func (o *WebTransactionInstantTest) HasDesiredStatusCode() bool`

HasDesiredStatusCode returns a boolean if a field has been set.


### GetDistributedTracing

`func (o *WebTransactionInstantTest) GetDistributedTracing() bool`

GetDistributedTracing returns the DistributedTracing field if non-nil, zero value otherwise.

### GetDistributedTracingOk

`func (o *WebTransactionInstantTest) GetDistributedTracingOk() (*bool, bool)`

GetDistributedTracingOk returns a tuple with the DistributedTracing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistributedTracing

`func (o *WebTransactionInstantTest) SetDistributedTracing(v bool)`

SetDistributedTracing sets DistributedTracing field to given value.

### HasDistributedTracing

`func (o *WebTransactionInstantTest) HasDistributedTracing() bool`

HasDistributedTracing returns a boolean if a field has been set.


### GetDownloadLimit

`func (o *WebTransactionInstantTest) GetDownloadLimit() int32`

GetDownloadLimit returns the DownloadLimit field if non-nil, zero value otherwise.

### GetDownloadLimitOk

`func (o *WebTransactionInstantTest) GetDownloadLimitOk() (*int32, bool)`

GetDownloadLimitOk returns a tuple with the DownloadLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadLimit

`func (o *WebTransactionInstantTest) SetDownloadLimit(v int32)`

SetDownloadLimit sets DownloadLimit field to given value.

### HasDownloadLimit

`func (o *WebTransactionInstantTest) HasDownloadLimit() bool`

HasDownloadLimit returns a boolean if a field has been set.


### GetDnsOverride

`func (o *WebTransactionInstantTest) GetDnsOverride() string`

GetDnsOverride returns the DnsOverride field if non-nil, zero value otherwise.

### GetDnsOverrideOk

`func (o *WebTransactionInstantTest) GetDnsOverrideOk() (*string, bool)`

GetDnsOverrideOk returns a tuple with the DnsOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsOverride

`func (o *WebTransactionInstantTest) SetDnsOverride(v string)`

SetDnsOverride sets DnsOverride field to given value.

### HasDnsOverride

`func (o *WebTransactionInstantTest) HasDnsOverride() bool`

HasDnsOverride returns a boolean if a field has been set.


### GetHttpTargetTime

`func (o *WebTransactionInstantTest) GetHttpTargetTime() int32`

GetHttpTargetTime returns the HttpTargetTime field if non-nil, zero value otherwise.

### GetHttpTargetTimeOk

`func (o *WebTransactionInstantTest) GetHttpTargetTimeOk() (*int32, bool)`

GetHttpTargetTimeOk returns a tuple with the HttpTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTargetTime

`func (o *WebTransactionInstantTest) SetHttpTargetTime(v int32)`

SetHttpTargetTime sets HttpTargetTime field to given value.

### HasHttpTargetTime

`func (o *WebTransactionInstantTest) HasHttpTargetTime() bool`

HasHttpTargetTime returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *WebTransactionInstantTest) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *WebTransactionInstantTest) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *WebTransactionInstantTest) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *WebTransactionInstantTest) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetHttpVersion

`func (o *WebTransactionInstantTest) GetHttpVersion() int32`

GetHttpVersion returns the HttpVersion field if non-nil, zero value otherwise.

### GetHttpVersionOk

`func (o *WebTransactionInstantTest) GetHttpVersionOk() (*int32, bool)`

GetHttpVersionOk returns a tuple with the HttpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpVersion

`func (o *WebTransactionInstantTest) SetHttpVersion(v int32)`

SetHttpVersion sets HttpVersion field to given value.

### HasHttpVersion

`func (o *WebTransactionInstantTest) HasHttpVersion() bool`

HasHttpVersion returns a boolean if a field has been set.


### GetIncludeHeaders

`func (o *WebTransactionInstantTest) GetIncludeHeaders() bool`

GetIncludeHeaders returns the IncludeHeaders field if non-nil, zero value otherwise.

### GetIncludeHeadersOk

`func (o *WebTransactionInstantTest) GetIncludeHeadersOk() (*bool, bool)`

GetIncludeHeadersOk returns a tuple with the IncludeHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeHeaders

`func (o *WebTransactionInstantTest) SetIncludeHeaders(v bool)`

SetIncludeHeaders sets IncludeHeaders field to given value.

### HasIncludeHeaders

`func (o *WebTransactionInstantTest) HasIncludeHeaders() bool`

HasIncludeHeaders returns a boolean if a field has been set.


### GetMtuMeasurements

`func (o *WebTransactionInstantTest) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *WebTransactionInstantTest) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *WebTransactionInstantTest) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *WebTransactionInstantTest) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *WebTransactionInstantTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *WebTransactionInstantTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *WebTransactionInstantTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *WebTransactionInstantTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *WebTransactionInstantTest) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *WebTransactionInstantTest) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *WebTransactionInstantTest) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *WebTransactionInstantTest) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetOAuth

`func (o *WebTransactionInstantTest) GetOAuth() OAuth`

GetOAuth returns the OAuth field if non-nil, zero value otherwise.

### GetOAuthOk

`func (o *WebTransactionInstantTest) GetOAuthOk() (*OAuth, bool)`

GetOAuthOk returns a tuple with the OAuth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOAuth

`func (o *WebTransactionInstantTest) SetOAuth(v OAuth)`

SetOAuth sets OAuth field to given value.

### HasOAuth

`func (o *WebTransactionInstantTest) HasOAuth() bool`

HasOAuth returns a boolean if a field has been set.


### GetPassword

`func (o *WebTransactionInstantTest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *WebTransactionInstantTest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *WebTransactionInstantTest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *WebTransactionInstantTest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *WebTransactionInstantTest) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *WebTransactionInstantTest) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *WebTransactionInstantTest) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *WebTransactionInstantTest) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *WebTransactionInstantTest) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *WebTransactionInstantTest) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *WebTransactionInstantTest) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *WebTransactionInstantTest) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetProtocol

`func (o *WebTransactionInstantTest) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *WebTransactionInstantTest) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *WebTransactionInstantTest) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *WebTransactionInstantTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetSslVersion

`func (o *WebTransactionInstantTest) GetSslVersion() string`

GetSslVersion returns the SslVersion field if non-nil, zero value otherwise.

### GetSslVersionOk

`func (o *WebTransactionInstantTest) GetSslVersionOk() (*string, bool)`

GetSslVersionOk returns a tuple with the SslVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersion

`func (o *WebTransactionInstantTest) SetSslVersion(v string)`

SetSslVersion sets SslVersion field to given value.

### HasSslVersion

`func (o *WebTransactionInstantTest) HasSslVersion() bool`

HasSslVersion returns a boolean if a field has been set.


### GetSslVersionId

`func (o *WebTransactionInstantTest) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *WebTransactionInstantTest) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *WebTransactionInstantTest) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *WebTransactionInstantTest) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetUrl

`func (o *WebTransactionInstantTest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *WebTransactionInstantTest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *WebTransactionInstantTest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetUseNtlm

`func (o *WebTransactionInstantTest) GetUseNtlm() bool`

GetUseNtlm returns the UseNtlm field if non-nil, zero value otherwise.

### GetUseNtlmOk

`func (o *WebTransactionInstantTest) GetUseNtlmOk() (*bool, bool)`

GetUseNtlmOk returns a tuple with the UseNtlm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseNtlm

`func (o *WebTransactionInstantTest) SetUseNtlm(v bool)`

SetUseNtlm sets UseNtlm field to given value.

### HasUseNtlm

`func (o *WebTransactionInstantTest) HasUseNtlm() bool`

HasUseNtlm returns a boolean if a field has been set.


### GetUserAgent

`func (o *WebTransactionInstantTest) GetUserAgent() string`

GetUserAgent returns the UserAgent field if non-nil, zero value otherwise.

### GetUserAgentOk

`func (o *WebTransactionInstantTest) GetUserAgentOk() (*string, bool)`

GetUserAgentOk returns a tuple with the UserAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserAgent

`func (o *WebTransactionInstantTest) SetUserAgent(v string)`

SetUserAgent sets UserAgent field to given value.

### HasUserAgent

`func (o *WebTransactionInstantTest) HasUserAgent() bool`

HasUserAgent returns a boolean if a field has been set.


### GetUsername

`func (o *WebTransactionInstantTest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *WebTransactionInstantTest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *WebTransactionInstantTest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *WebTransactionInstantTest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *WebTransactionInstantTest) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *WebTransactionInstantTest) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *WebTransactionInstantTest) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *WebTransactionInstantTest) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetAllowUnsafeLegacyRenegotiation

`func (o *WebTransactionInstantTest) GetAllowUnsafeLegacyRenegotiation() bool`

GetAllowUnsafeLegacyRenegotiation returns the AllowUnsafeLegacyRenegotiation field if non-nil, zero value otherwise.

### GetAllowUnsafeLegacyRenegotiationOk

`func (o *WebTransactionInstantTest) GetAllowUnsafeLegacyRenegotiationOk() (*bool, bool)`

GetAllowUnsafeLegacyRenegotiationOk returns a tuple with the AllowUnsafeLegacyRenegotiation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowUnsafeLegacyRenegotiation

`func (o *WebTransactionInstantTest) SetAllowUnsafeLegacyRenegotiation(v bool)`

SetAllowUnsafeLegacyRenegotiation sets AllowUnsafeLegacyRenegotiation field to given value.

### HasAllowUnsafeLegacyRenegotiation

`func (o *WebTransactionInstantTest) HasAllowUnsafeLegacyRenegotiation() bool`

HasAllowUnsafeLegacyRenegotiation returns a boolean if a field has been set.


### GetFollowRedirects

`func (o *WebTransactionInstantTest) GetFollowRedirects() bool`

GetFollowRedirects returns the FollowRedirects field if non-nil, zero value otherwise.

### GetFollowRedirectsOk

`func (o *WebTransactionInstantTest) GetFollowRedirectsOk() (*bool, bool)`

GetFollowRedirectsOk returns a tuple with the FollowRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollowRedirects

`func (o *WebTransactionInstantTest) SetFollowRedirects(v bool)`

SetFollowRedirects sets FollowRedirects field to given value.

### HasFollowRedirects

`func (o *WebTransactionInstantTest) HasFollowRedirects() bool`

HasFollowRedirects returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *WebTransactionInstantTest) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *WebTransactionInstantTest) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *WebTransactionInstantTest) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *WebTransactionInstantTest) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetOverrideAgentProxy

`func (o *WebTransactionInstantTest) GetOverrideAgentProxy() bool`

GetOverrideAgentProxy returns the OverrideAgentProxy field if non-nil, zero value otherwise.

### GetOverrideAgentProxyOk

`func (o *WebTransactionInstantTest) GetOverrideAgentProxyOk() (*bool, bool)`

GetOverrideAgentProxyOk returns a tuple with the OverrideAgentProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideAgentProxy

`func (o *WebTransactionInstantTest) SetOverrideAgentProxy(v bool)`

SetOverrideAgentProxy sets OverrideAgentProxy field to given value.

### HasOverrideAgentProxy

`func (o *WebTransactionInstantTest) HasOverrideAgentProxy() bool`

HasOverrideAgentProxy returns a boolean if a field has been set.


### GetOverrideProxyId

`func (o *WebTransactionInstantTest) GetOverrideProxyId() string`

GetOverrideProxyId returns the OverrideProxyId field if non-nil, zero value otherwise.

### GetOverrideProxyIdOk

`func (o *WebTransactionInstantTest) GetOverrideProxyIdOk() (*string, bool)`

GetOverrideProxyIdOk returns a tuple with the OverrideProxyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideProxyId

`func (o *WebTransactionInstantTest) SetOverrideProxyId(v string)`

SetOverrideProxyId sets OverrideProxyId field to given value.

### HasOverrideProxyId

`func (o *WebTransactionInstantTest) HasOverrideProxyId() bool`

HasOverrideProxyId returns a boolean if a field has been set.


### GetCollectProxyNetworkData

`func (o *WebTransactionInstantTest) GetCollectProxyNetworkData() bool`

GetCollectProxyNetworkData returns the CollectProxyNetworkData field if non-nil, zero value otherwise.

### GetCollectProxyNetworkDataOk

`func (o *WebTransactionInstantTest) GetCollectProxyNetworkDataOk() (*bool, bool)`

GetCollectProxyNetworkDataOk returns a tuple with the CollectProxyNetworkData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectProxyNetworkData

`func (o *WebTransactionInstantTest) SetCollectProxyNetworkData(v bool)`

SetCollectProxyNetworkData sets CollectProxyNetworkData field to given value.

### HasCollectProxyNetworkData

`func (o *WebTransactionInstantTest) HasCollectProxyNetworkData() bool`

HasCollectProxyNetworkData returns a boolean if a field has been set.


### GetVaultCredentials

`func (o *WebTransactionInstantTest) GetVaultCredentials() []TestVaultCredential`

GetVaultCredentials returns the VaultCredentials field if non-nil, zero value otherwise.

### GetVaultCredentialsOk

`func (o *WebTransactionInstantTest) GetVaultCredentialsOk() ([]TestVaultCredential, bool)`

GetVaultCredentialsOk returns a tuple with the VaultCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultCredentials

`func (o *WebTransactionInstantTest) SetVaultCredentials(v []TestVaultCredential)`

SetVaultCredentials sets VaultCredentials field to given value.

### HasVaultCredentials

`func (o *WebTransactionInstantTest) HasVaultCredentials() bool`

HasVaultCredentials returns a boolean if a field has been set.


### GetEmulatedDeviceId

`func (o *WebTransactionInstantTest) GetEmulatedDeviceId() string`

GetEmulatedDeviceId returns the EmulatedDeviceId field if non-nil, zero value otherwise.

### GetEmulatedDeviceIdOk

`func (o *WebTransactionInstantTest) GetEmulatedDeviceIdOk() (*string, bool)`

GetEmulatedDeviceIdOk returns a tuple with the EmulatedDeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmulatedDeviceId

`func (o *WebTransactionInstantTest) SetEmulatedDeviceId(v string)`

SetEmulatedDeviceId sets EmulatedDeviceId field to given value.

### HasEmulatedDeviceId

`func (o *WebTransactionInstantTest) HasEmulatedDeviceId() bool`

HasEmulatedDeviceId returns a boolean if a field has been set.


### GetTargetTime

`func (o *WebTransactionInstantTest) GetTargetTime() int32`

GetTargetTime returns the TargetTime field if non-nil, zero value otherwise.

### GetTargetTimeOk

`func (o *WebTransactionInstantTest) GetTargetTimeOk() (*int32, bool)`

GetTargetTimeOk returns a tuple with the TargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetTime

`func (o *WebTransactionInstantTest) SetTargetTime(v int32)`

SetTargetTime sets TargetTime field to given value.

### HasTargetTime

`func (o *WebTransactionInstantTest) HasTargetTime() bool`

HasTargetTime returns a boolean if a field has been set.


### GetTimeLimit

`func (o *WebTransactionInstantTest) GetTimeLimit() int32`

GetTimeLimit returns the TimeLimit field if non-nil, zero value otherwise.

### GetTimeLimitOk

`func (o *WebTransactionInstantTest) GetTimeLimitOk() (*int32, bool)`

GetTimeLimitOk returns a tuple with the TimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeLimit

`func (o *WebTransactionInstantTest) SetTimeLimit(v int32)`

SetTimeLimit sets TimeLimit field to given value.

### HasTimeLimit

`func (o *WebTransactionInstantTest) HasTimeLimit() bool`

HasTimeLimit returns a boolean if a field has been set.


### GetTransactionScript

`func (o *WebTransactionInstantTest) GetTransactionScript() string`

GetTransactionScript returns the TransactionScript field if non-nil, zero value otherwise.

### GetTransactionScriptOk

`func (o *WebTransactionInstantTest) GetTransactionScriptOk() (*string, bool)`

GetTransactionScriptOk returns a tuple with the TransactionScript field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionScript

`func (o *WebTransactionInstantTest) SetTransactionScript(v string)`

SetTransactionScript sets TransactionScript field to given value.


### GetFlagCollectConsoleLogs

`func (o *WebTransactionInstantTest) GetFlagCollectConsoleLogs() bool`

GetFlagCollectConsoleLogs returns the FlagCollectConsoleLogs field if non-nil, zero value otherwise.

### GetFlagCollectConsoleLogsOk

`func (o *WebTransactionInstantTest) GetFlagCollectConsoleLogsOk() (*bool, bool)`

GetFlagCollectConsoleLogsOk returns a tuple with the FlagCollectConsoleLogs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagCollectConsoleLogs

`func (o *WebTransactionInstantTest) SetFlagCollectConsoleLogs(v bool)`

SetFlagCollectConsoleLogs sets FlagCollectConsoleLogs field to given value.

### HasFlagCollectConsoleLogs

`func (o *WebTransactionInstantTest) HasFlagCollectConsoleLogs() bool`

HasFlagCollectConsoleLogs returns a boolean if a field has been set.


### GetBlockDomains

`func (o *WebTransactionInstantTest) GetBlockDomains() string`

GetBlockDomains returns the BlockDomains field if non-nil, zero value otherwise.

### GetBlockDomainsOk

`func (o *WebTransactionInstantTest) GetBlockDomainsOk() (*string, bool)`

GetBlockDomainsOk returns a tuple with the BlockDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockDomains

`func (o *WebTransactionInstantTest) SetBlockDomains(v string)`

SetBlockDomains sets BlockDomains field to given value.

### HasBlockDomains

`func (o *WebTransactionInstantTest) HasBlockDomains() bool`

HasBlockDomains returns a boolean if a field has been set.


### GetDisableScreenshot

`func (o *WebTransactionInstantTest) GetDisableScreenshot() bool`

GetDisableScreenshot returns the DisableScreenshot field if non-nil, zero value otherwise.

### GetDisableScreenshotOk

`func (o *WebTransactionInstantTest) GetDisableScreenshotOk() (*bool, bool)`

GetDisableScreenshotOk returns a tuple with the DisableScreenshot field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisableScreenshot

`func (o *WebTransactionInstantTest) SetDisableScreenshot(v bool)`

SetDisableScreenshot sets DisableScreenshot field to given value.

### HasDisableScreenshot

`func (o *WebTransactionInstantTest) HasDisableScreenshot() bool`

HasDisableScreenshot returns a boolean if a field has been set.


### GetAllowMicAndCamera

`func (o *WebTransactionInstantTest) GetAllowMicAndCamera() bool`

GetAllowMicAndCamera returns the AllowMicAndCamera field if non-nil, zero value otherwise.

### GetAllowMicAndCameraOk

`func (o *WebTransactionInstantTest) GetAllowMicAndCameraOk() (*bool, bool)`

GetAllowMicAndCameraOk returns a tuple with the AllowMicAndCamera field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowMicAndCamera

`func (o *WebTransactionInstantTest) SetAllowMicAndCamera(v bool)`

SetAllowMicAndCamera sets AllowMicAndCamera field to given value.

### HasAllowMicAndCamera

`func (o *WebTransactionInstantTest) HasAllowMicAndCamera() bool`

HasAllowMicAndCamera returns a boolean if a field has been set.


### GetAllowGeolocation

`func (o *WebTransactionInstantTest) GetAllowGeolocation() bool`

GetAllowGeolocation returns the AllowGeolocation field if non-nil, zero value otherwise.

### GetAllowGeolocationOk

`func (o *WebTransactionInstantTest) GetAllowGeolocationOk() (*bool, bool)`

GetAllowGeolocationOk returns a tuple with the AllowGeolocation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowGeolocation

`func (o *WebTransactionInstantTest) SetAllowGeolocation(v bool)`

SetAllowGeolocation sets AllowGeolocation field to given value.

### HasAllowGeolocation

`func (o *WebTransactionInstantTest) HasAllowGeolocation() bool`

HasAllowGeolocation returns a boolean if a field has been set.


### GetBrowserLanguage

`func (o *WebTransactionInstantTest) GetBrowserLanguage() string`

GetBrowserLanguage returns the BrowserLanguage field if non-nil, zero value otherwise.

### GetBrowserLanguageOk

`func (o *WebTransactionInstantTest) GetBrowserLanguageOk() (*string, bool)`

GetBrowserLanguageOk returns a tuple with the BrowserLanguage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowserLanguage

`func (o *WebTransactionInstantTest) SetBrowserLanguage(v string)`

SetBrowserLanguage sets BrowserLanguage field to given value.

### HasBrowserLanguage

`func (o *WebTransactionInstantTest) HasBrowserLanguage() bool`

HasBrowserLanguage returns a boolean if a field has been set.


### GetChromeOptions

`func (o *WebTransactionInstantTest) GetChromeOptions() string`

GetChromeOptions returns the ChromeOptions field if non-nil, zero value otherwise.

### GetChromeOptionsOk

`func (o *WebTransactionInstantTest) GetChromeOptionsOk() (*string, bool)`

GetChromeOptionsOk returns a tuple with the ChromeOptions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromeOptions

`func (o *WebTransactionInstantTest) SetChromeOptions(v string)`

SetChromeOptions sets ChromeOptions field to given value.

### HasChromeOptions

`func (o *WebTransactionInstantTest) HasChromeOptions() bool`

HasChromeOptions returns a boolean if a field has been set.


### GetChromePolicies

`func (o *WebTransactionInstantTest) GetChromePolicies() string`

GetChromePolicies returns the ChromePolicies field if non-nil, zero value otherwise.

### GetChromePoliciesOk

`func (o *WebTransactionInstantTest) GetChromePoliciesOk() (*string, bool)`

GetChromePoliciesOk returns a tuple with the ChromePolicies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromePolicies

`func (o *WebTransactionInstantTest) SetChromePolicies(v string)`

SetChromePolicies sets ChromePolicies field to given value.

### HasChromePolicies

`func (o *WebTransactionInstantTest) HasChromePolicies() bool`

HasChromePolicies returns a boolean if a field has been set.


### GetChromiumTrack

`func (o *WebTransactionInstantTest) GetChromiumTrack() TestChromiumTrack`

GetChromiumTrack returns the ChromiumTrack field if non-nil, zero value otherwise.

### GetChromiumTrackOk

`func (o *WebTransactionInstantTest) GetChromiumTrackOk() (*TestChromiumTrack, bool)`

GetChromiumTrackOk returns a tuple with the ChromiumTrack field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChromiumTrack

`func (o *WebTransactionInstantTest) SetChromiumTrack(v TestChromiumTrack)`

SetChromiumTrack sets ChromiumTrack field to given value.

### HasChromiumTrack

`func (o *WebTransactionInstantTest) HasChromiumTrack() bool`

HasChromiumTrack returns a boolean if a field has been set.


### GetPageLoadingStrategy

`func (o *WebTransactionInstantTest) GetPageLoadingStrategy() TestPageLoadingStrategy`

GetPageLoadingStrategy returns the PageLoadingStrategy field if non-nil, zero value otherwise.

### GetPageLoadingStrategyOk

`func (o *WebTransactionInstantTest) GetPageLoadingStrategyOk() (*TestPageLoadingStrategy, bool)`

GetPageLoadingStrategyOk returns a tuple with the PageLoadingStrategy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageLoadingStrategy

`func (o *WebTransactionInstantTest) SetPageLoadingStrategy(v TestPageLoadingStrategy)`

SetPageLoadingStrategy sets PageLoadingStrategy field to given value.

### HasPageLoadingStrategy

`func (o *WebTransactionInstantTest) HasPageLoadingStrategy() bool`

HasPageLoadingStrategy returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *WebTransactionInstantTest) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *WebTransactionInstantTest) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *WebTransactionInstantTest) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *WebTransactionInstantTest) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetIdentifyAgentTrafficWithUserAgent

`func (o *WebTransactionInstantTest) GetIdentifyAgentTrafficWithUserAgent() bool`

GetIdentifyAgentTrafficWithUserAgent returns the IdentifyAgentTrafficWithUserAgent field if non-nil, zero value otherwise.

### GetIdentifyAgentTrafficWithUserAgentOk

`func (o *WebTransactionInstantTest) GetIdentifyAgentTrafficWithUserAgentOk() (*bool, bool)`

GetIdentifyAgentTrafficWithUserAgentOk returns a tuple with the IdentifyAgentTrafficWithUserAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIdentifyAgentTrafficWithUserAgent

`func (o *WebTransactionInstantTest) SetIdentifyAgentTrafficWithUserAgent(v bool)`

SetIdentifyAgentTrafficWithUserAgent sets IdentifyAgentTrafficWithUserAgent field to given value.

### HasIdentifyAgentTrafficWithUserAgent

`func (o *WebTransactionInstantTest) HasIdentifyAgentTrafficWithUserAgent() bool`

HasIdentifyAgentTrafficWithUserAgent returns a boolean if a field has been set.


### GetCredentials

`func (o *WebTransactionInstantTest) GetCredentials() []string`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *WebTransactionInstantTest) GetCredentialsOk() ([]string, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *WebTransactionInstantTest) SetCredentials(v []string)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *WebTransactionInstantTest) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


