# EndpointHttpServerInstantTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentSelectorType** | Pointer to [**EndpointTestAgentSelectorType**](EndpointTestAgentSelectorType.md) |  | [optional] [default to "all-agents"]
**Agents** | Pointer to **[]string** | List of endpoint agent IDs (obtained from &#x60;/endpoint/agents&#x60; endpoint). Required when &#x60;agentSelectorType&#x60; is set to &#x60;specific-agent&#x60;. | [optional] 
**EndpointAgentLabels** | Pointer to **[]string** | Deprecated. Use &#x60;tagIds&#x60; instead.  List of endpoint agent label IDs (obtained from &#x60;/endpoint/labels&#x60; endpoint), required when &#x60;agentSelectorType&#x60; is set to &#x60;agent-labels&#x60;.  | [optional] 
**TagIds** | Pointer to **[]string** | List of tag IDs (obtained from &#x60;/tags&#x60; endpoint). | [optional] 
**MaxMachines** | Pointer to **int32** | Maximum number of agents which can execute the test. | [optional] [default to 25]
**TestName** | **string** | Name of the test. | 
**IpVersion** | Pointer to [**EndpointIpVersionIn**](EndpointIpVersionIn.md) |  | [optional] 
**AuthType** | Pointer to [**EndpointTestAuthType**](EndpointTestAuthType.md) |  | [optional] [default to "none"]
**HasPathTraceInSession** | Pointer to **bool** | Enables \&quot;in session\&quot; path trace. When enabled, this option initiates a TCP session with the target server and sends path trace packets within the established TCP session. | [optional] 
**HttpTimeLimit** | Pointer to **int32** | Maximum amount of time in milliseconds the agents wait before a request times out. | [optional] [default to 5000]
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**Username** | Pointer to **string** | Username for Basic/NTLM authentication. | [optional] 
**SslVersionId** | Pointer to [**TestSslVersionId**](TestSslVersionId.md) |  | [optional] [default to "0"]
**TcpProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**VerifyCertificate** | Pointer to **bool** | Flag indicating if a certificate should be verified. | [optional] [default to true]
**Url** | **string** | The test target URL. You can optionally specify the protocol (&#x60;http&#x60; or &#x60;https&#x60;).   - **Default Protocol:** If no protocol is specified, &#x60;https&#x60; is used by default.  - **Port Number:** To specify a port, append it to the URL with a colon after the hostname or IP address (e.g., &#x60;https://example.com:443&#x60;).      - If no port is specified in the URL, the &#x60;port&#x60; is determined by the default for protocol (HTTP: 80, HTTPS: 443).  | 
**HasPing** | Pointer to **bool** | Optional flag indicating if the test should run ping. | [optional] [default to true]
**HasTraceroute** | Pointer to **bool** | Optional flag indicating if the test should run traceroute. | [optional] [default to true]
**NetworkMeasurements** | Pointer to **bool** | Enable or disable network measurements. Set to true to enable or false to disable network measurements. | [optional] [default to true]
**TargetResponseTime** | Pointer to **int32** | Response time target in milliseconds. Affects the colors of agents and legends on the view page. The value is compared with actual response time in order to determine the color scale (from green to red). | [optional] [default to 1000]
**Password** | Pointer to **string** | Password for Basic/NTLM authentication. | [optional] 

## Methods

### NewEndpointHttpServerInstantTest

`func NewEndpointHttpServerInstantTest(testName string, url string) *EndpointHttpServerInstantTest`

NewEndpointHttpServerInstantTest instantiates a new EndpointHttpServerInstantTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointHttpServerInstantTestWithDefaults

`func NewEndpointHttpServerInstantTestWithDefaults() *EndpointHttpServerInstantTest`

NewEndpointHttpServerInstantTestWithDefaults instantiates a new EndpointHttpServerInstantTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointHttpServerInstantTest) GetAgentSelectorType() EndpointTestAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointHttpServerInstantTest) GetAgentSelectorTypeOk() (*EndpointTestAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointHttpServerInstantTest) SetAgentSelectorType(v EndpointTestAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointHttpServerInstantTest) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointHttpServerInstantTest) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointHttpServerInstantTest) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointHttpServerInstantTest) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointHttpServerInstantTest) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetEndpointAgentLabels

`func (o *EndpointHttpServerInstantTest) GetEndpointAgentLabels() []string`

GetEndpointAgentLabels returns the EndpointAgentLabels field if non-nil, zero value otherwise.

### GetEndpointAgentLabelsOk

`func (o *EndpointHttpServerInstantTest) GetEndpointAgentLabelsOk() ([]string, bool)`

GetEndpointAgentLabelsOk returns a tuple with the EndpointAgentLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentLabels

`func (o *EndpointHttpServerInstantTest) SetEndpointAgentLabels(v []string)`

SetEndpointAgentLabels sets EndpointAgentLabels field to given value.

### HasEndpointAgentLabels

`func (o *EndpointHttpServerInstantTest) HasEndpointAgentLabels() bool`

HasEndpointAgentLabels returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointHttpServerInstantTest) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointHttpServerInstantTest) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointHttpServerInstantTest) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointHttpServerInstantTest) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointHttpServerInstantTest) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointHttpServerInstantTest) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointHttpServerInstantTest) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointHttpServerInstantTest) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointHttpServerInstantTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointHttpServerInstantTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointHttpServerInstantTest) SetTestName(v string)`

SetTestName sets TestName field to given value.


### GetIpVersion

`func (o *EndpointHttpServerInstantTest) GetIpVersion() EndpointIpVersionIn`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointHttpServerInstantTest) GetIpVersionOk() (*EndpointIpVersionIn, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointHttpServerInstantTest) SetIpVersion(v EndpointIpVersionIn)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointHttpServerInstantTest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetAuthType

`func (o *EndpointHttpServerInstantTest) GetAuthType() EndpointTestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *EndpointHttpServerInstantTest) GetAuthTypeOk() (*EndpointTestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *EndpointHttpServerInstantTest) SetAuthType(v EndpointTestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *EndpointHttpServerInstantTest) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *EndpointHttpServerInstantTest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *EndpointHttpServerInstantTest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *EndpointHttpServerInstantTest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *EndpointHttpServerInstantTest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *EndpointHttpServerInstantTest) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *EndpointHttpServerInstantTest) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *EndpointHttpServerInstantTest) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *EndpointHttpServerInstantTest) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointHttpServerInstantTest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointHttpServerInstantTest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointHttpServerInstantTest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointHttpServerInstantTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetUsername

`func (o *EndpointHttpServerInstantTest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *EndpointHttpServerInstantTest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *EndpointHttpServerInstantTest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *EndpointHttpServerInstantTest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetSslVersionId

`func (o *EndpointHttpServerInstantTest) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *EndpointHttpServerInstantTest) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *EndpointHttpServerInstantTest) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *EndpointHttpServerInstantTest) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *EndpointHttpServerInstantTest) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointHttpServerInstantTest) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointHttpServerInstantTest) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointHttpServerInstantTest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *EndpointHttpServerInstantTest) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *EndpointHttpServerInstantTest) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *EndpointHttpServerInstantTest) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *EndpointHttpServerInstantTest) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetUrl

`func (o *EndpointHttpServerInstantTest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *EndpointHttpServerInstantTest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *EndpointHttpServerInstantTest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetHasPing

`func (o *EndpointHttpServerInstantTest) GetHasPing() bool`

GetHasPing returns the HasPing field if non-nil, zero value otherwise.

### GetHasPingOk

`func (o *EndpointHttpServerInstantTest) GetHasPingOk() (*bool, bool)`

GetHasPingOk returns a tuple with the HasPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPing

`func (o *EndpointHttpServerInstantTest) SetHasPing(v bool)`

SetHasPing sets HasPing field to given value.

### HasHasPing

`func (o *EndpointHttpServerInstantTest) HasHasPing() bool`

HasHasPing returns a boolean if a field has been set.


### GetHasTraceroute

`func (o *EndpointHttpServerInstantTest) GetHasTraceroute() bool`

GetHasTraceroute returns the HasTraceroute field if non-nil, zero value otherwise.

### GetHasTracerouteOk

`func (o *EndpointHttpServerInstantTest) GetHasTracerouteOk() (*bool, bool)`

GetHasTracerouteOk returns a tuple with the HasTraceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasTraceroute

`func (o *EndpointHttpServerInstantTest) SetHasTraceroute(v bool)`

SetHasTraceroute sets HasTraceroute field to given value.

### HasHasTraceroute

`func (o *EndpointHttpServerInstantTest) HasHasTraceroute() bool`

HasHasTraceroute returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *EndpointHttpServerInstantTest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *EndpointHttpServerInstantTest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *EndpointHttpServerInstantTest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *EndpointHttpServerInstantTest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetTargetResponseTime

`func (o *EndpointHttpServerInstantTest) GetTargetResponseTime() int32`

GetTargetResponseTime returns the TargetResponseTime field if non-nil, zero value otherwise.

### GetTargetResponseTimeOk

`func (o *EndpointHttpServerInstantTest) GetTargetResponseTimeOk() (*int32, bool)`

GetTargetResponseTimeOk returns a tuple with the TargetResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetResponseTime

`func (o *EndpointHttpServerInstantTest) SetTargetResponseTime(v int32)`

SetTargetResponseTime sets TargetResponseTime field to given value.

### HasTargetResponseTime

`func (o *EndpointHttpServerInstantTest) HasTargetResponseTime() bool`

HasTargetResponseTime returns a boolean if a field has been set.


### GetPassword

`func (o *EndpointHttpServerInstantTest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *EndpointHttpServerInstantTest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *EndpointHttpServerInstantTest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *EndpointHttpServerInstantTest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


