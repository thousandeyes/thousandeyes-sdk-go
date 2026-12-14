# HttpServerInstantTestResponse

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
**Headers** | Pointer to **[]string** | HTTP request headers used. | [optional] 
**RandomizedStartTime** | Pointer to **bool** | Indicates whether agents should randomize the start time in each test round. | [optional] [default to false]
**RequestMethod** | Pointer to [**RequestMethod**](RequestMethod.md) |  | [optional] 
**PostBody** | Pointer to **string** | Enter the body for the HTTP POST request in this field. No special escaping is required. If content is provided and &#x60;requestMethod&#x60; is not specified, &#x60;requestMethod&#x60; is automatically set to &#x60;post&#x60;. | [optional] 
**Ipv6Policy** | Pointer to [**TestIpv6Policy**](TestIpv6Policy.md) |  | [optional] [default to "use-agent-policy"]
**Agents** | Pointer to [**[]TestAgentResponse**](TestAgentResponse.md) | Contains list of agents. | [optional] 

## Methods

### NewHttpServerInstantTestResponse

`func NewHttpServerInstantTestResponse(url string) *HttpServerInstantTestResponse`

NewHttpServerInstantTestResponse instantiates a new HttpServerInstantTestResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpServerInstantTestResponseWithDefaults

`func NewHttpServerInstantTestResponseWithDefaults() *HttpServerInstantTestResponse`

NewHttpServerInstantTestResponseWithDefaults instantiates a new HttpServerInstantTestResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *HttpServerInstantTestResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *HttpServerInstantTestResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *HttpServerInstantTestResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *HttpServerInstantTestResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *HttpServerInstantTestResponse) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *HttpServerInstantTestResponse) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *HttpServerInstantTestResponse) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *HttpServerInstantTestResponse) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *HttpServerInstantTestResponse) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *HttpServerInstantTestResponse) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *HttpServerInstantTestResponse) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *HttpServerInstantTestResponse) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *HttpServerInstantTestResponse) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *HttpServerInstantTestResponse) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *HttpServerInstantTestResponse) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *HttpServerInstantTestResponse) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *HttpServerInstantTestResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *HttpServerInstantTestResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *HttpServerInstantTestResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *HttpServerInstantTestResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *HttpServerInstantTestResponse) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *HttpServerInstantTestResponse) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *HttpServerInstantTestResponse) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *HttpServerInstantTestResponse) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *HttpServerInstantTestResponse) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *HttpServerInstantTestResponse) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *HttpServerInstantTestResponse) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *HttpServerInstantTestResponse) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *HttpServerInstantTestResponse) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *HttpServerInstantTestResponse) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *HttpServerInstantTestResponse) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *HttpServerInstantTestResponse) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *HttpServerInstantTestResponse) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *HttpServerInstantTestResponse) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *HttpServerInstantTestResponse) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *HttpServerInstantTestResponse) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *HttpServerInstantTestResponse) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *HttpServerInstantTestResponse) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *HttpServerInstantTestResponse) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *HttpServerInstantTestResponse) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *HttpServerInstantTestResponse) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *HttpServerInstantTestResponse) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *HttpServerInstantTestResponse) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *HttpServerInstantTestResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetLabels

`func (o *HttpServerInstantTestResponse) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *HttpServerInstantTestResponse) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *HttpServerInstantTestResponse) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *HttpServerInstantTestResponse) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *HttpServerInstantTestResponse) GetTags() []TestTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *HttpServerInstantTestResponse) GetTagsOk() ([]TestTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *HttpServerInstantTestResponse) SetTags(v []TestTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *HttpServerInstantTestResponse) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *HttpServerInstantTestResponse) GetSharedWithAccounts() []SharedWithAccount`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *HttpServerInstantTestResponse) GetSharedWithAccountsOk() ([]SharedWithAccount, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *HttpServerInstantTestResponse) SetSharedWithAccounts(v []SharedWithAccount)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *HttpServerInstantTestResponse) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetAuthType

`func (o *HttpServerInstantTestResponse) GetAuthType() TestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *HttpServerInstantTestResponse) GetAuthTypeOk() (*TestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *HttpServerInstantTestResponse) SetAuthType(v TestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *HttpServerInstantTestResponse) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetBandwidthMeasurements

`func (o *HttpServerInstantTestResponse) GetBandwidthMeasurements() bool`

GetBandwidthMeasurements returns the BandwidthMeasurements field if non-nil, zero value otherwise.

### GetBandwidthMeasurementsOk

`func (o *HttpServerInstantTestResponse) GetBandwidthMeasurementsOk() (*bool, bool)`

GetBandwidthMeasurementsOk returns a tuple with the BandwidthMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBandwidthMeasurements

`func (o *HttpServerInstantTestResponse) SetBandwidthMeasurements(v bool)`

SetBandwidthMeasurements sets BandwidthMeasurements field to given value.

### HasBandwidthMeasurements

`func (o *HttpServerInstantTestResponse) HasBandwidthMeasurements() bool`

HasBandwidthMeasurements returns a boolean if a field has been set.


### GetClientCertificate

`func (o *HttpServerInstantTestResponse) GetClientCertificate() string`

GetClientCertificate returns the ClientCertificate field if non-nil, zero value otherwise.

### GetClientCertificateOk

`func (o *HttpServerInstantTestResponse) GetClientCertificateOk() (*string, bool)`

GetClientCertificateOk returns a tuple with the ClientCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientCertificate

`func (o *HttpServerInstantTestResponse) SetClientCertificate(v string)`

SetClientCertificate sets ClientCertificate field to given value.

### HasClientCertificate

`func (o *HttpServerInstantTestResponse) HasClientCertificate() bool`

HasClientCertificate returns a boolean if a field has been set.


### GetContentRegex

`func (o *HttpServerInstantTestResponse) GetContentRegex() string`

GetContentRegex returns the ContentRegex field if non-nil, zero value otherwise.

### GetContentRegexOk

`func (o *HttpServerInstantTestResponse) GetContentRegexOk() (*string, bool)`

GetContentRegexOk returns a tuple with the ContentRegex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContentRegex

`func (o *HttpServerInstantTestResponse) SetContentRegex(v string)`

SetContentRegex sets ContentRegex field to given value.

### HasContentRegex

`func (o *HttpServerInstantTestResponse) HasContentRegex() bool`

HasContentRegex returns a boolean if a field has been set.


### GetCustomHeaders

`func (o *HttpServerInstantTestResponse) GetCustomHeaders() TestCustomHeaders`

GetCustomHeaders returns the CustomHeaders field if non-nil, zero value otherwise.

### GetCustomHeadersOk

`func (o *HttpServerInstantTestResponse) GetCustomHeadersOk() (*TestCustomHeaders, bool)`

GetCustomHeadersOk returns a tuple with the CustomHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomHeaders

`func (o *HttpServerInstantTestResponse) SetCustomHeaders(v TestCustomHeaders)`

SetCustomHeaders sets CustomHeaders field to given value.

### HasCustomHeaders

`func (o *HttpServerInstantTestResponse) HasCustomHeaders() bool`

HasCustomHeaders returns a boolean if a field has been set.


### GetDesiredStatusCode

`func (o *HttpServerInstantTestResponse) GetDesiredStatusCode() string`

GetDesiredStatusCode returns the DesiredStatusCode field if non-nil, zero value otherwise.

### GetDesiredStatusCodeOk

`func (o *HttpServerInstantTestResponse) GetDesiredStatusCodeOk() (*string, bool)`

GetDesiredStatusCodeOk returns a tuple with the DesiredStatusCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDesiredStatusCode

`func (o *HttpServerInstantTestResponse) SetDesiredStatusCode(v string)`

SetDesiredStatusCode sets DesiredStatusCode field to given value.

### HasDesiredStatusCode

`func (o *HttpServerInstantTestResponse) HasDesiredStatusCode() bool`

HasDesiredStatusCode returns a boolean if a field has been set.


### GetDistributedTracing

`func (o *HttpServerInstantTestResponse) GetDistributedTracing() bool`

GetDistributedTracing returns the DistributedTracing field if non-nil, zero value otherwise.

### GetDistributedTracingOk

`func (o *HttpServerInstantTestResponse) GetDistributedTracingOk() (*bool, bool)`

GetDistributedTracingOk returns a tuple with the DistributedTracing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDistributedTracing

`func (o *HttpServerInstantTestResponse) SetDistributedTracing(v bool)`

SetDistributedTracing sets DistributedTracing field to given value.

### HasDistributedTracing

`func (o *HttpServerInstantTestResponse) HasDistributedTracing() bool`

HasDistributedTracing returns a boolean if a field has been set.


### GetDownloadLimit

`func (o *HttpServerInstantTestResponse) GetDownloadLimit() int32`

GetDownloadLimit returns the DownloadLimit field if non-nil, zero value otherwise.

### GetDownloadLimitOk

`func (o *HttpServerInstantTestResponse) GetDownloadLimitOk() (*int32, bool)`

GetDownloadLimitOk returns a tuple with the DownloadLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownloadLimit

`func (o *HttpServerInstantTestResponse) SetDownloadLimit(v int32)`

SetDownloadLimit sets DownloadLimit field to given value.

### HasDownloadLimit

`func (o *HttpServerInstantTestResponse) HasDownloadLimit() bool`

HasDownloadLimit returns a boolean if a field has been set.


### GetDnsOverride

`func (o *HttpServerInstantTestResponse) GetDnsOverride() string`

GetDnsOverride returns the DnsOverride field if non-nil, zero value otherwise.

### GetDnsOverrideOk

`func (o *HttpServerInstantTestResponse) GetDnsOverrideOk() (*string, bool)`

GetDnsOverrideOk returns a tuple with the DnsOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsOverride

`func (o *HttpServerInstantTestResponse) SetDnsOverride(v string)`

SetDnsOverride sets DnsOverride field to given value.

### HasDnsOverride

`func (o *HttpServerInstantTestResponse) HasDnsOverride() bool`

HasDnsOverride returns a boolean if a field has been set.


### GetHttpTargetTime

`func (o *HttpServerInstantTestResponse) GetHttpTargetTime() int32`

GetHttpTargetTime returns the HttpTargetTime field if non-nil, zero value otherwise.

### GetHttpTargetTimeOk

`func (o *HttpServerInstantTestResponse) GetHttpTargetTimeOk() (*int32, bool)`

GetHttpTargetTimeOk returns a tuple with the HttpTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTargetTime

`func (o *HttpServerInstantTestResponse) SetHttpTargetTime(v int32)`

SetHttpTargetTime sets HttpTargetTime field to given value.

### HasHttpTargetTime

`func (o *HttpServerInstantTestResponse) HasHttpTargetTime() bool`

HasHttpTargetTime returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *HttpServerInstantTestResponse) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *HttpServerInstantTestResponse) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *HttpServerInstantTestResponse) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *HttpServerInstantTestResponse) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetHttpVersion

`func (o *HttpServerInstantTestResponse) GetHttpVersion() int32`

GetHttpVersion returns the HttpVersion field if non-nil, zero value otherwise.

### GetHttpVersionOk

`func (o *HttpServerInstantTestResponse) GetHttpVersionOk() (*int32, bool)`

GetHttpVersionOk returns a tuple with the HttpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpVersion

`func (o *HttpServerInstantTestResponse) SetHttpVersion(v int32)`

SetHttpVersion sets HttpVersion field to given value.

### HasHttpVersion

`func (o *HttpServerInstantTestResponse) HasHttpVersion() bool`

HasHttpVersion returns a boolean if a field has been set.


### GetIncludeHeaders

`func (o *HttpServerInstantTestResponse) GetIncludeHeaders() bool`

GetIncludeHeaders returns the IncludeHeaders field if non-nil, zero value otherwise.

### GetIncludeHeadersOk

`func (o *HttpServerInstantTestResponse) GetIncludeHeadersOk() (*bool, bool)`

GetIncludeHeadersOk returns a tuple with the IncludeHeaders field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeHeaders

`func (o *HttpServerInstantTestResponse) SetIncludeHeaders(v bool)`

SetIncludeHeaders sets IncludeHeaders field to given value.

### HasIncludeHeaders

`func (o *HttpServerInstantTestResponse) HasIncludeHeaders() bool`

HasIncludeHeaders returns a boolean if a field has been set.


### GetMtuMeasurements

`func (o *HttpServerInstantTestResponse) GetMtuMeasurements() bool`

GetMtuMeasurements returns the MtuMeasurements field if non-nil, zero value otherwise.

### GetMtuMeasurementsOk

`func (o *HttpServerInstantTestResponse) GetMtuMeasurementsOk() (*bool, bool)`

GetMtuMeasurementsOk returns a tuple with the MtuMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMtuMeasurements

`func (o *HttpServerInstantTestResponse) SetMtuMeasurements(v bool)`

SetMtuMeasurements sets MtuMeasurements field to given value.

### HasMtuMeasurements

`func (o *HttpServerInstantTestResponse) HasMtuMeasurements() bool`

HasMtuMeasurements returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *HttpServerInstantTestResponse) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *HttpServerInstantTestResponse) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *HttpServerInstantTestResponse) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *HttpServerInstantTestResponse) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetNumPathTraces

`func (o *HttpServerInstantTestResponse) GetNumPathTraces() int32`

GetNumPathTraces returns the NumPathTraces field if non-nil, zero value otherwise.

### GetNumPathTracesOk

`func (o *HttpServerInstantTestResponse) GetNumPathTracesOk() (*int32, bool)`

GetNumPathTracesOk returns a tuple with the NumPathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumPathTraces

`func (o *HttpServerInstantTestResponse) SetNumPathTraces(v int32)`

SetNumPathTraces sets NumPathTraces field to given value.

### HasNumPathTraces

`func (o *HttpServerInstantTestResponse) HasNumPathTraces() bool`

HasNumPathTraces returns a boolean if a field has been set.


### GetOAuth

`func (o *HttpServerInstantTestResponse) GetOAuth() OAuth`

GetOAuth returns the OAuth field if non-nil, zero value otherwise.

### GetOAuthOk

`func (o *HttpServerInstantTestResponse) GetOAuthOk() (*OAuth, bool)`

GetOAuthOk returns a tuple with the OAuth field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOAuth

`func (o *HttpServerInstantTestResponse) SetOAuth(v OAuth)`

SetOAuth sets OAuth field to given value.

### HasOAuth

`func (o *HttpServerInstantTestResponse) HasOAuth() bool`

HasOAuth returns a boolean if a field has been set.


### GetPassword

`func (o *HttpServerInstantTestResponse) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *HttpServerInstantTestResponse) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *HttpServerInstantTestResponse) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *HttpServerInstantTestResponse) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetPathTraceMode

`func (o *HttpServerInstantTestResponse) GetPathTraceMode() TestPathTraceMode`

GetPathTraceMode returns the PathTraceMode field if non-nil, zero value otherwise.

### GetPathTraceModeOk

`func (o *HttpServerInstantTestResponse) GetPathTraceModeOk() (*TestPathTraceMode, bool)`

GetPathTraceModeOk returns a tuple with the PathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraceMode

`func (o *HttpServerInstantTestResponse) SetPathTraceMode(v TestPathTraceMode)`

SetPathTraceMode sets PathTraceMode field to given value.

### HasPathTraceMode

`func (o *HttpServerInstantTestResponse) HasPathTraceMode() bool`

HasPathTraceMode returns a boolean if a field has been set.


### GetProbeMode

`func (o *HttpServerInstantTestResponse) GetProbeMode() TestProbeMode`

GetProbeMode returns the ProbeMode field if non-nil, zero value otherwise.

### GetProbeModeOk

`func (o *HttpServerInstantTestResponse) GetProbeModeOk() (*TestProbeMode, bool)`

GetProbeModeOk returns a tuple with the ProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProbeMode

`func (o *HttpServerInstantTestResponse) SetProbeMode(v TestProbeMode)`

SetProbeMode sets ProbeMode field to given value.

### HasProbeMode

`func (o *HttpServerInstantTestResponse) HasProbeMode() bool`

HasProbeMode returns a boolean if a field has been set.


### GetProtocol

`func (o *HttpServerInstantTestResponse) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *HttpServerInstantTestResponse) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *HttpServerInstantTestResponse) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *HttpServerInstantTestResponse) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetSslVersion

`func (o *HttpServerInstantTestResponse) GetSslVersion() string`

GetSslVersion returns the SslVersion field if non-nil, zero value otherwise.

### GetSslVersionOk

`func (o *HttpServerInstantTestResponse) GetSslVersionOk() (*string, bool)`

GetSslVersionOk returns a tuple with the SslVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersion

`func (o *HttpServerInstantTestResponse) SetSslVersion(v string)`

SetSslVersion sets SslVersion field to given value.

### HasSslVersion

`func (o *HttpServerInstantTestResponse) HasSslVersion() bool`

HasSslVersion returns a boolean if a field has been set.


### GetSslVersionId

`func (o *HttpServerInstantTestResponse) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *HttpServerInstantTestResponse) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *HttpServerInstantTestResponse) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *HttpServerInstantTestResponse) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetUrl

`func (o *HttpServerInstantTestResponse) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *HttpServerInstantTestResponse) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *HttpServerInstantTestResponse) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetUseNtlm

`func (o *HttpServerInstantTestResponse) GetUseNtlm() bool`

GetUseNtlm returns the UseNtlm field if non-nil, zero value otherwise.

### GetUseNtlmOk

`func (o *HttpServerInstantTestResponse) GetUseNtlmOk() (*bool, bool)`

GetUseNtlmOk returns a tuple with the UseNtlm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseNtlm

`func (o *HttpServerInstantTestResponse) SetUseNtlm(v bool)`

SetUseNtlm sets UseNtlm field to given value.

### HasUseNtlm

`func (o *HttpServerInstantTestResponse) HasUseNtlm() bool`

HasUseNtlm returns a boolean if a field has been set.


### GetUserAgent

`func (o *HttpServerInstantTestResponse) GetUserAgent() string`

GetUserAgent returns the UserAgent field if non-nil, zero value otherwise.

### GetUserAgentOk

`func (o *HttpServerInstantTestResponse) GetUserAgentOk() (*string, bool)`

GetUserAgentOk returns a tuple with the UserAgent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserAgent

`func (o *HttpServerInstantTestResponse) SetUserAgent(v string)`

SetUserAgent sets UserAgent field to given value.

### HasUserAgent

`func (o *HttpServerInstantTestResponse) HasUserAgent() bool`

HasUserAgent returns a boolean if a field has been set.


### GetUsername

`func (o *HttpServerInstantTestResponse) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *HttpServerInstantTestResponse) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *HttpServerInstantTestResponse) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *HttpServerInstantTestResponse) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *HttpServerInstantTestResponse) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *HttpServerInstantTestResponse) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *HttpServerInstantTestResponse) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *HttpServerInstantTestResponse) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetAllowUnsafeLegacyRenegotiation

`func (o *HttpServerInstantTestResponse) GetAllowUnsafeLegacyRenegotiation() bool`

GetAllowUnsafeLegacyRenegotiation returns the AllowUnsafeLegacyRenegotiation field if non-nil, zero value otherwise.

### GetAllowUnsafeLegacyRenegotiationOk

`func (o *HttpServerInstantTestResponse) GetAllowUnsafeLegacyRenegotiationOk() (*bool, bool)`

GetAllowUnsafeLegacyRenegotiationOk returns a tuple with the AllowUnsafeLegacyRenegotiation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowUnsafeLegacyRenegotiation

`func (o *HttpServerInstantTestResponse) SetAllowUnsafeLegacyRenegotiation(v bool)`

SetAllowUnsafeLegacyRenegotiation sets AllowUnsafeLegacyRenegotiation field to given value.

### HasAllowUnsafeLegacyRenegotiation

`func (o *HttpServerInstantTestResponse) HasAllowUnsafeLegacyRenegotiation() bool`

HasAllowUnsafeLegacyRenegotiation returns a boolean if a field has been set.


### GetFollowRedirects

`func (o *HttpServerInstantTestResponse) GetFollowRedirects() bool`

GetFollowRedirects returns the FollowRedirects field if non-nil, zero value otherwise.

### GetFollowRedirectsOk

`func (o *HttpServerInstantTestResponse) GetFollowRedirectsOk() (*bool, bool)`

GetFollowRedirectsOk returns a tuple with the FollowRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollowRedirects

`func (o *HttpServerInstantTestResponse) SetFollowRedirects(v bool)`

SetFollowRedirects sets FollowRedirects field to given value.

### HasFollowRedirects

`func (o *HttpServerInstantTestResponse) HasFollowRedirects() bool`

HasFollowRedirects returns a boolean if a field has been set.


### GetFixedPacketRate

`func (o *HttpServerInstantTestResponse) GetFixedPacketRate() int32`

GetFixedPacketRate returns the FixedPacketRate field if non-nil, zero value otherwise.

### GetFixedPacketRateOk

`func (o *HttpServerInstantTestResponse) GetFixedPacketRateOk() (*int32, bool)`

GetFixedPacketRateOk returns a tuple with the FixedPacketRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFixedPacketRate

`func (o *HttpServerInstantTestResponse) SetFixedPacketRate(v int32)`

SetFixedPacketRate sets FixedPacketRate field to given value.

### HasFixedPacketRate

`func (o *HttpServerInstantTestResponse) HasFixedPacketRate() bool`

HasFixedPacketRate returns a boolean if a field has been set.


### GetOverrideAgentProxy

`func (o *HttpServerInstantTestResponse) GetOverrideAgentProxy() bool`

GetOverrideAgentProxy returns the OverrideAgentProxy field if non-nil, zero value otherwise.

### GetOverrideAgentProxyOk

`func (o *HttpServerInstantTestResponse) GetOverrideAgentProxyOk() (*bool, bool)`

GetOverrideAgentProxyOk returns a tuple with the OverrideAgentProxy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideAgentProxy

`func (o *HttpServerInstantTestResponse) SetOverrideAgentProxy(v bool)`

SetOverrideAgentProxy sets OverrideAgentProxy field to given value.

### HasOverrideAgentProxy

`func (o *HttpServerInstantTestResponse) HasOverrideAgentProxy() bool`

HasOverrideAgentProxy returns a boolean if a field has been set.


### GetOverrideProxyId

`func (o *HttpServerInstantTestResponse) GetOverrideProxyId() string`

GetOverrideProxyId returns the OverrideProxyId field if non-nil, zero value otherwise.

### GetOverrideProxyIdOk

`func (o *HttpServerInstantTestResponse) GetOverrideProxyIdOk() (*string, bool)`

GetOverrideProxyIdOk returns a tuple with the OverrideProxyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideProxyId

`func (o *HttpServerInstantTestResponse) SetOverrideProxyId(v string)`

SetOverrideProxyId sets OverrideProxyId field to given value.

### HasOverrideProxyId

`func (o *HttpServerInstantTestResponse) HasOverrideProxyId() bool`

HasOverrideProxyId returns a boolean if a field has been set.


### GetCollectProxyNetworkData

`func (o *HttpServerInstantTestResponse) GetCollectProxyNetworkData() bool`

GetCollectProxyNetworkData returns the CollectProxyNetworkData field if non-nil, zero value otherwise.

### GetCollectProxyNetworkDataOk

`func (o *HttpServerInstantTestResponse) GetCollectProxyNetworkDataOk() (*bool, bool)`

GetCollectProxyNetworkDataOk returns a tuple with the CollectProxyNetworkData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectProxyNetworkData

`func (o *HttpServerInstantTestResponse) SetCollectProxyNetworkData(v bool)`

SetCollectProxyNetworkData sets CollectProxyNetworkData field to given value.

### HasCollectProxyNetworkData

`func (o *HttpServerInstantTestResponse) HasCollectProxyNetworkData() bool`

HasCollectProxyNetworkData returns a boolean if a field has been set.


### GetVaultCredentials

`func (o *HttpServerInstantTestResponse) GetVaultCredentials() []TestVaultCredential`

GetVaultCredentials returns the VaultCredentials field if non-nil, zero value otherwise.

### GetVaultCredentialsOk

`func (o *HttpServerInstantTestResponse) GetVaultCredentialsOk() ([]TestVaultCredential, bool)`

GetVaultCredentialsOk returns a tuple with the VaultCredentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVaultCredentials

`func (o *HttpServerInstantTestResponse) SetVaultCredentials(v []TestVaultCredential)`

SetVaultCredentials sets VaultCredentials field to given value.

### HasVaultCredentials

`func (o *HttpServerInstantTestResponse) HasVaultCredentials() bool`

HasVaultCredentials returns a boolean if a field has been set.


### GetHeaders

`func (o *HttpServerInstantTestResponse) GetHeaders() []string`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *HttpServerInstantTestResponse) GetHeadersOk() ([]string, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *HttpServerInstantTestResponse) SetHeaders(v []string)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *HttpServerInstantTestResponse) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetRandomizedStartTime

`func (o *HttpServerInstantTestResponse) GetRandomizedStartTime() bool`

GetRandomizedStartTime returns the RandomizedStartTime field if non-nil, zero value otherwise.

### GetRandomizedStartTimeOk

`func (o *HttpServerInstantTestResponse) GetRandomizedStartTimeOk() (*bool, bool)`

GetRandomizedStartTimeOk returns a tuple with the RandomizedStartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRandomizedStartTime

`func (o *HttpServerInstantTestResponse) SetRandomizedStartTime(v bool)`

SetRandomizedStartTime sets RandomizedStartTime field to given value.

### HasRandomizedStartTime

`func (o *HttpServerInstantTestResponse) HasRandomizedStartTime() bool`

HasRandomizedStartTime returns a boolean if a field has been set.


### GetRequestMethod

`func (o *HttpServerInstantTestResponse) GetRequestMethod() RequestMethod`

GetRequestMethod returns the RequestMethod field if non-nil, zero value otherwise.

### GetRequestMethodOk

`func (o *HttpServerInstantTestResponse) GetRequestMethodOk() (*RequestMethod, bool)`

GetRequestMethodOk returns a tuple with the RequestMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestMethod

`func (o *HttpServerInstantTestResponse) SetRequestMethod(v RequestMethod)`

SetRequestMethod sets RequestMethod field to given value.

### HasRequestMethod

`func (o *HttpServerInstantTestResponse) HasRequestMethod() bool`

HasRequestMethod returns a boolean if a field has been set.


### GetPostBody

`func (o *HttpServerInstantTestResponse) GetPostBody() string`

GetPostBody returns the PostBody field if non-nil, zero value otherwise.

### GetPostBodyOk

`func (o *HttpServerInstantTestResponse) GetPostBodyOk() (*string, bool)`

GetPostBodyOk returns a tuple with the PostBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPostBody

`func (o *HttpServerInstantTestResponse) SetPostBody(v string)`

SetPostBody sets PostBody field to given value.

### HasPostBody

`func (o *HttpServerInstantTestResponse) HasPostBody() bool`

HasPostBody returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *HttpServerInstantTestResponse) GetIpv6Policy() TestIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *HttpServerInstantTestResponse) GetIpv6PolicyOk() (*TestIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *HttpServerInstantTestResponse) SetIpv6Policy(v TestIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *HttpServerInstantTestResponse) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetAgents

`func (o *HttpServerInstantTestResponse) GetAgents() []TestAgentResponse`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *HttpServerInstantTestResponse) GetAgentsOk() ([]TestAgentResponse, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *HttpServerInstantTestResponse) SetAgents(v []TestAgentResponse)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *HttpServerInstantTestResponse) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


