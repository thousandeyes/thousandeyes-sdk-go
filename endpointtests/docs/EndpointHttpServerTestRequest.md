# EndpointHttpServerTestRequest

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
**IsPrioritized** | Pointer to **bool** | Indicates whether the test should be prioritized when the number of tests assigned to an agent exceeds the license limit. | [optional] [default to false]
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]

## Methods

### NewEndpointHttpServerTestRequest

`func NewEndpointHttpServerTestRequest(testName string, url string) *EndpointHttpServerTestRequest`

NewEndpointHttpServerTestRequest instantiates a new EndpointHttpServerTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointHttpServerTestRequestWithDefaults

`func NewEndpointHttpServerTestRequestWithDefaults() *EndpointHttpServerTestRequest`

NewEndpointHttpServerTestRequestWithDefaults instantiates a new EndpointHttpServerTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointHttpServerTestRequest) GetAgentSelectorType() EndpointTestAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointHttpServerTestRequest) GetAgentSelectorTypeOk() (*EndpointTestAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointHttpServerTestRequest) SetAgentSelectorType(v EndpointTestAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointHttpServerTestRequest) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointHttpServerTestRequest) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointHttpServerTestRequest) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointHttpServerTestRequest) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointHttpServerTestRequest) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetEndpointAgentLabels

`func (o *EndpointHttpServerTestRequest) GetEndpointAgentLabels() []string`

GetEndpointAgentLabels returns the EndpointAgentLabels field if non-nil, zero value otherwise.

### GetEndpointAgentLabelsOk

`func (o *EndpointHttpServerTestRequest) GetEndpointAgentLabelsOk() ([]string, bool)`

GetEndpointAgentLabelsOk returns a tuple with the EndpointAgentLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentLabels

`func (o *EndpointHttpServerTestRequest) SetEndpointAgentLabels(v []string)`

SetEndpointAgentLabels sets EndpointAgentLabels field to given value.

### HasEndpointAgentLabels

`func (o *EndpointHttpServerTestRequest) HasEndpointAgentLabels() bool`

HasEndpointAgentLabels returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointHttpServerTestRequest) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointHttpServerTestRequest) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointHttpServerTestRequest) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointHttpServerTestRequest) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointHttpServerTestRequest) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointHttpServerTestRequest) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointHttpServerTestRequest) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointHttpServerTestRequest) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointHttpServerTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointHttpServerTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointHttpServerTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.


### GetIpVersion

`func (o *EndpointHttpServerTestRequest) GetIpVersion() EndpointIpVersionIn`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointHttpServerTestRequest) GetIpVersionOk() (*EndpointIpVersionIn, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointHttpServerTestRequest) SetIpVersion(v EndpointIpVersionIn)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointHttpServerTestRequest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetAuthType

`func (o *EndpointHttpServerTestRequest) GetAuthType() EndpointTestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *EndpointHttpServerTestRequest) GetAuthTypeOk() (*EndpointTestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *EndpointHttpServerTestRequest) SetAuthType(v EndpointTestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *EndpointHttpServerTestRequest) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *EndpointHttpServerTestRequest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *EndpointHttpServerTestRequest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *EndpointHttpServerTestRequest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *EndpointHttpServerTestRequest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *EndpointHttpServerTestRequest) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *EndpointHttpServerTestRequest) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *EndpointHttpServerTestRequest) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *EndpointHttpServerTestRequest) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointHttpServerTestRequest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointHttpServerTestRequest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointHttpServerTestRequest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointHttpServerTestRequest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetUsername

`func (o *EndpointHttpServerTestRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *EndpointHttpServerTestRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *EndpointHttpServerTestRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *EndpointHttpServerTestRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetSslVersionId

`func (o *EndpointHttpServerTestRequest) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *EndpointHttpServerTestRequest) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *EndpointHttpServerTestRequest) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *EndpointHttpServerTestRequest) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *EndpointHttpServerTestRequest) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointHttpServerTestRequest) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointHttpServerTestRequest) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointHttpServerTestRequest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *EndpointHttpServerTestRequest) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *EndpointHttpServerTestRequest) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *EndpointHttpServerTestRequest) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *EndpointHttpServerTestRequest) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetUrl

`func (o *EndpointHttpServerTestRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *EndpointHttpServerTestRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *EndpointHttpServerTestRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetHasPing

`func (o *EndpointHttpServerTestRequest) GetHasPing() bool`

GetHasPing returns the HasPing field if non-nil, zero value otherwise.

### GetHasPingOk

`func (o *EndpointHttpServerTestRequest) GetHasPingOk() (*bool, bool)`

GetHasPingOk returns a tuple with the HasPing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPing

`func (o *EndpointHttpServerTestRequest) SetHasPing(v bool)`

SetHasPing sets HasPing field to given value.

### HasHasPing

`func (o *EndpointHttpServerTestRequest) HasHasPing() bool`

HasHasPing returns a boolean if a field has been set.


### GetHasTraceroute

`func (o *EndpointHttpServerTestRequest) GetHasTraceroute() bool`

GetHasTraceroute returns the HasTraceroute field if non-nil, zero value otherwise.

### GetHasTracerouteOk

`func (o *EndpointHttpServerTestRequest) GetHasTracerouteOk() (*bool, bool)`

GetHasTracerouteOk returns a tuple with the HasTraceroute field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasTraceroute

`func (o *EndpointHttpServerTestRequest) SetHasTraceroute(v bool)`

SetHasTraceroute sets HasTraceroute field to given value.

### HasHasTraceroute

`func (o *EndpointHttpServerTestRequest) HasHasTraceroute() bool`

HasHasTraceroute returns a boolean if a field has been set.


### GetNetworkMeasurements

`func (o *EndpointHttpServerTestRequest) GetNetworkMeasurements() bool`

GetNetworkMeasurements returns the NetworkMeasurements field if non-nil, zero value otherwise.

### GetNetworkMeasurementsOk

`func (o *EndpointHttpServerTestRequest) GetNetworkMeasurementsOk() (*bool, bool)`

GetNetworkMeasurementsOk returns a tuple with the NetworkMeasurements field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkMeasurements

`func (o *EndpointHttpServerTestRequest) SetNetworkMeasurements(v bool)`

SetNetworkMeasurements sets NetworkMeasurements field to given value.

### HasNetworkMeasurements

`func (o *EndpointHttpServerTestRequest) HasNetworkMeasurements() bool`

HasNetworkMeasurements returns a boolean if a field has been set.


### GetTargetResponseTime

`func (o *EndpointHttpServerTestRequest) GetTargetResponseTime() int32`

GetTargetResponseTime returns the TargetResponseTime field if non-nil, zero value otherwise.

### GetTargetResponseTimeOk

`func (o *EndpointHttpServerTestRequest) GetTargetResponseTimeOk() (*int32, bool)`

GetTargetResponseTimeOk returns a tuple with the TargetResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetResponseTime

`func (o *EndpointHttpServerTestRequest) SetTargetResponseTime(v int32)`

SetTargetResponseTime sets TargetResponseTime field to given value.

### HasTargetResponseTime

`func (o *EndpointHttpServerTestRequest) HasTargetResponseTime() bool`

HasTargetResponseTime returns a boolean if a field has been set.


### GetPassword

`func (o *EndpointHttpServerTestRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *EndpointHttpServerTestRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *EndpointHttpServerTestRequest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *EndpointHttpServerTestRequest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *EndpointHttpServerTestRequest) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *EndpointHttpServerTestRequest) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *EndpointHttpServerTestRequest) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *EndpointHttpServerTestRequest) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *EndpointHttpServerTestRequest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointHttpServerTestRequest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointHttpServerTestRequest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointHttpServerTestRequest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


