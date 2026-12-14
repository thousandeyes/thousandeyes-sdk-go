# EndpointHttpServerTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**Links** | Pointer to [**EndpointTestLinks**](EndpointTestLinks.md) |  | [optional] 
**AgentSelectorConfig** | Pointer to [**EndpointAgentSelectorConfig**](EndpointAgentSelectorConfig.md) |  | [optional] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**IsPrioritized** | Pointer to **bool** | Indicates whether the test should be prioritized when the number of tests assigned to an agent exceeds the license limit. | [optional] [default to false]
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**IsEnabled** | Pointer to **bool** | Indicates if test is enabled. | [optional] [default to true]
**IsSavedEvent** | Pointer to **bool** | Indicates if the test is a saved event.  **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.  | [optional] [readonly] 
**HasPathTraceInSession** | Pointer to **bool** | Enables \&quot;in session\&quot; path trace. When enabled, this option initiates a TCP session with the target server and sends path trace packets within the established TCP session. | [optional] 
**Labels** | Pointer to [**[]TestLabel**](TestLabel.md) | Labels to which the test is assigned. This field is not returned for Instant Tests. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**IpVersion** | Pointer to **string** | For reading current network test configurations, the IP version of the test. Values include V4_ONLY, V6_ONLY, V6_PREFER, and OS_DEFAULT. | [optional] 
**Server** | Pointer to **string** | Target domain name or IP address. | [optional] 
**TestId** | Pointer to **string** | Each test is assigned a unique ID to access test data from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Type** | **string** | Type of test being queried. | [readonly] 
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**AuthType** | Pointer to [**EndpointTestAuthType**](EndpointTestAuthType.md) |  | [optional] [default to "none"]
**HttpTimeLimit** | Pointer to **int32** | Maximum amount of time in milliseconds the agents wait before a request times out. | [optional] [default to 5000]
**Username** | Pointer to **string** | Username for Basic/NTLM authentication. | [optional] 
**SslVersionId** | Pointer to [**TestSslVersionId**](TestSslVersionId.md) |  | [optional] [default to "0"]
**VerifyCertificate** | Pointer to **bool** | Flag indicating if a certificate should be verified. | [optional] [default to true]
**Url** | Pointer to **string** | The test target URL. | [optional] 
**FollowRedirects** | Pointer to **bool** | To disable following HTTP/301 or HTTP/302 redirect directives, set this parameter to &#x60;false&#x60;. | [optional] [default to true]
**HttpTargetTime** | Pointer to **int32** | Target time for HTTP server completion, specified in milliseconds. | [optional] 
**HttpVersion** | Pointer to **int32** | HTTP protocol version. Set to &#39;2&#39; to prefer HTTP/2, or &#39;1&#39; to use only HTTP/1.1. | [optional] [default to 2]
**Port** | Pointer to **int32** | Port number. | [optional] [default to 443]
**SslVersion** | Pointer to **string** | Reflects the verbose SSL protocol version used by a test. | [optional] [readonly] 
**UseNtlm** | Pointer to **bool** | Set to true to use NTLM, false to use Basic Authentication. Requires username and password to be set. | [optional] 

## Methods

### NewEndpointHttpServerTest

`func NewEndpointHttpServerTest(type_ string) *EndpointHttpServerTest`

NewEndpointHttpServerTest instantiates a new EndpointHttpServerTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointHttpServerTestWithDefaults

`func NewEndpointHttpServerTestWithDefaults() *EndpointHttpServerTest`

NewEndpointHttpServerTestWithDefaults instantiates a new EndpointHttpServerTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EndpointHttpServerTest) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointHttpServerTest) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointHttpServerTest) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointHttpServerTest) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetLinks

`func (o *EndpointHttpServerTest) GetLinks() EndpointTestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EndpointHttpServerTest) GetLinksOk() (*EndpointTestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EndpointHttpServerTest) SetLinks(v EndpointTestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EndpointHttpServerTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetAgentSelectorConfig

`func (o *EndpointHttpServerTest) GetAgentSelectorConfig() EndpointAgentSelectorConfig`

GetAgentSelectorConfig returns the AgentSelectorConfig field if non-nil, zero value otherwise.

### GetAgentSelectorConfigOk

`func (o *EndpointHttpServerTest) GetAgentSelectorConfigOk() (*EndpointAgentSelectorConfig, bool)`

GetAgentSelectorConfigOk returns a tuple with the AgentSelectorConfig field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorConfig

`func (o *EndpointHttpServerTest) SetAgentSelectorConfig(v EndpointAgentSelectorConfig)`

SetAgentSelectorConfig sets AgentSelectorConfig field to given value.

### HasAgentSelectorConfig

`func (o *EndpointHttpServerTest) HasAgentSelectorConfig() bool`

HasAgentSelectorConfig returns a boolean if a field has been set.


### GetCreatedDate

`func (o *EndpointHttpServerTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *EndpointHttpServerTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *EndpointHttpServerTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *EndpointHttpServerTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *EndpointHttpServerTest) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *EndpointHttpServerTest) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *EndpointHttpServerTest) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *EndpointHttpServerTest) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *EndpointHttpServerTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointHttpServerTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointHttpServerTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointHttpServerTest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetIsEnabled

`func (o *EndpointHttpServerTest) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *EndpointHttpServerTest) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *EndpointHttpServerTest) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *EndpointHttpServerTest) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetIsSavedEvent

`func (o *EndpointHttpServerTest) GetIsSavedEvent() bool`

GetIsSavedEvent returns the IsSavedEvent field if non-nil, zero value otherwise.

### GetIsSavedEventOk

`func (o *EndpointHttpServerTest) GetIsSavedEventOk() (*bool, bool)`

GetIsSavedEventOk returns a tuple with the IsSavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSavedEvent

`func (o *EndpointHttpServerTest) SetIsSavedEvent(v bool)`

SetIsSavedEvent sets IsSavedEvent field to given value.

### HasIsSavedEvent

`func (o *EndpointHttpServerTest) HasIsSavedEvent() bool`

HasIsSavedEvent returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *EndpointHttpServerTest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *EndpointHttpServerTest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *EndpointHttpServerTest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *EndpointHttpServerTest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetLabels

`func (o *EndpointHttpServerTest) GetLabels() []TestLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *EndpointHttpServerTest) GetLabelsOk() ([]TestLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *EndpointHttpServerTest) SetLabels(v []TestLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *EndpointHttpServerTest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetModifiedDate

`func (o *EndpointHttpServerTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *EndpointHttpServerTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *EndpointHttpServerTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *EndpointHttpServerTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *EndpointHttpServerTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *EndpointHttpServerTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *EndpointHttpServerTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *EndpointHttpServerTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointHttpServerTest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointHttpServerTest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointHttpServerTest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointHttpServerTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIpVersion

`func (o *EndpointHttpServerTest) GetIpVersion() string`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointHttpServerTest) GetIpVersionOk() (*string, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointHttpServerTest) SetIpVersion(v string)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointHttpServerTest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetServer

`func (o *EndpointHttpServerTest) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *EndpointHttpServerTest) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *EndpointHttpServerTest) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *EndpointHttpServerTest) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetTestId

`func (o *EndpointHttpServerTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *EndpointHttpServerTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *EndpointHttpServerTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *EndpointHttpServerTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointHttpServerTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointHttpServerTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointHttpServerTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *EndpointHttpServerTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *EndpointHttpServerTest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointHttpServerTest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointHttpServerTest) SetType(v string)`

SetType sets Type field to given value.


### GetTcpProbeMode

`func (o *EndpointHttpServerTest) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointHttpServerTest) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointHttpServerTest) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointHttpServerTest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetAuthType

`func (o *EndpointHttpServerTest) GetAuthType() EndpointTestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *EndpointHttpServerTest) GetAuthTypeOk() (*EndpointTestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *EndpointHttpServerTest) SetAuthType(v EndpointTestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *EndpointHttpServerTest) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *EndpointHttpServerTest) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *EndpointHttpServerTest) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *EndpointHttpServerTest) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *EndpointHttpServerTest) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetUsername

`func (o *EndpointHttpServerTest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *EndpointHttpServerTest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *EndpointHttpServerTest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *EndpointHttpServerTest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetSslVersionId

`func (o *EndpointHttpServerTest) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *EndpointHttpServerTest) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *EndpointHttpServerTest) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *EndpointHttpServerTest) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *EndpointHttpServerTest) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *EndpointHttpServerTest) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *EndpointHttpServerTest) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *EndpointHttpServerTest) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetUrl

`func (o *EndpointHttpServerTest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *EndpointHttpServerTest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *EndpointHttpServerTest) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *EndpointHttpServerTest) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


### GetFollowRedirects

`func (o *EndpointHttpServerTest) GetFollowRedirects() bool`

GetFollowRedirects returns the FollowRedirects field if non-nil, zero value otherwise.

### GetFollowRedirectsOk

`func (o *EndpointHttpServerTest) GetFollowRedirectsOk() (*bool, bool)`

GetFollowRedirectsOk returns a tuple with the FollowRedirects field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFollowRedirects

`func (o *EndpointHttpServerTest) SetFollowRedirects(v bool)`

SetFollowRedirects sets FollowRedirects field to given value.

### HasFollowRedirects

`func (o *EndpointHttpServerTest) HasFollowRedirects() bool`

HasFollowRedirects returns a boolean if a field has been set.


### GetHttpTargetTime

`func (o *EndpointHttpServerTest) GetHttpTargetTime() int32`

GetHttpTargetTime returns the HttpTargetTime field if non-nil, zero value otherwise.

### GetHttpTargetTimeOk

`func (o *EndpointHttpServerTest) GetHttpTargetTimeOk() (*int32, bool)`

GetHttpTargetTimeOk returns a tuple with the HttpTargetTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTargetTime

`func (o *EndpointHttpServerTest) SetHttpTargetTime(v int32)`

SetHttpTargetTime sets HttpTargetTime field to given value.

### HasHttpTargetTime

`func (o *EndpointHttpServerTest) HasHttpTargetTime() bool`

HasHttpTargetTime returns a boolean if a field has been set.


### GetHttpVersion

`func (o *EndpointHttpServerTest) GetHttpVersion() int32`

GetHttpVersion returns the HttpVersion field if non-nil, zero value otherwise.

### GetHttpVersionOk

`func (o *EndpointHttpServerTest) GetHttpVersionOk() (*int32, bool)`

GetHttpVersionOk returns a tuple with the HttpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpVersion

`func (o *EndpointHttpServerTest) SetHttpVersion(v int32)`

SetHttpVersion sets HttpVersion field to given value.

### HasHttpVersion

`func (o *EndpointHttpServerTest) HasHttpVersion() bool`

HasHttpVersion returns a boolean if a field has been set.


### GetPort

`func (o *EndpointHttpServerTest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *EndpointHttpServerTest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *EndpointHttpServerTest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *EndpointHttpServerTest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetSslVersion

`func (o *EndpointHttpServerTest) GetSslVersion() string`

GetSslVersion returns the SslVersion field if non-nil, zero value otherwise.

### GetSslVersionOk

`func (o *EndpointHttpServerTest) GetSslVersionOk() (*string, bool)`

GetSslVersionOk returns a tuple with the SslVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersion

`func (o *EndpointHttpServerTest) SetSslVersion(v string)`

SetSslVersion sets SslVersion field to given value.

### HasSslVersion

`func (o *EndpointHttpServerTest) HasSslVersion() bool`

HasSslVersion returns a boolean if a field has been set.


### GetUseNtlm

`func (o *EndpointHttpServerTest) GetUseNtlm() bool`

GetUseNtlm returns the UseNtlm field if non-nil, zero value otherwise.

### GetUseNtlmOk

`func (o *EndpointHttpServerTest) GetUseNtlmOk() (*bool, bool)`

GetUseNtlmOk returns a tuple with the UseNtlm field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseNtlm

`func (o *EndpointHttpServerTest) SetUseNtlm(v bool)`

SetUseNtlm sets UseNtlm field to given value.

### HasUseNtlm

`func (o *EndpointHttpServerTest) HasUseNtlm() bool`

HasUseNtlm returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


