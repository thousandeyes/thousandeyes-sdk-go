# DynamicTestRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentSelectorType** | Pointer to [**EndpointTestAgentSelectorType**](EndpointTestAgentSelectorType.md) |  | [optional] [default to "all-agents"]
**Agents** | Pointer to **[]string** | List of endpoint agent IDs (obtained from &#x60;/endpoint/agents&#x60; endpoint). Required when &#x60;agentSelectorType&#x60; is set to &#x60;specific-agent&#x60;. | [optional] 
**EndpointAgentLabels** | Pointer to **[]string** | Deprecated. Use &#x60;tagIds&#x60; instead.  List of endpoint agent label IDs (obtained from &#x60;/endpoint/labels&#x60; endpoint), required when &#x60;agentSelectorType&#x60; is set to &#x60;agent-labels&#x60;.  | [optional] 
**TagIds** | Pointer to **[]string** | List of tag IDs (obtained from &#x60;/tags&#x60; endpoint). | [optional] 
**IsPrioritized** | Pointer to **bool** | Indicates whether the test should be prioritized when the number of tests assigned to an agent exceeds the license limit. | [optional] [default to false]
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**MaxMachines** | Pointer to **int32** | Maximum number of agents which can execute the test. | [optional] [default to 25]
**Application** | **string** | Which supported application to monitor, can be one of &#x60;webex&#x60;, &#x60;zoom&#x60;, &#x60;microsoft-teams&#x60;. | 
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**TcpProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**TestName** | **string** | Name of the test. | 
**HasPathTraceInSession** | Pointer to **bool** | Enables \&quot;in session\&quot; path trace. When enabled, this option initiates a TCP session with the target server and sends path trace packets within the established TCP session. | [optional] 
**IpVersion** | Pointer to [**EndpointIpVersionIn**](EndpointIpVersionIn.md) |  | [optional] 

## Methods

### NewDynamicTestRequest

`func NewDynamicTestRequest(application string, testName string) *DynamicTestRequest`

NewDynamicTestRequest instantiates a new DynamicTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDynamicTestRequestWithDefaults

`func NewDynamicTestRequestWithDefaults() *DynamicTestRequest`

NewDynamicTestRequestWithDefaults instantiates a new DynamicTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *DynamicTestRequest) GetAgentSelectorType() EndpointTestAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *DynamicTestRequest) GetAgentSelectorTypeOk() (*EndpointTestAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *DynamicTestRequest) SetAgentSelectorType(v EndpointTestAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *DynamicTestRequest) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *DynamicTestRequest) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *DynamicTestRequest) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *DynamicTestRequest) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *DynamicTestRequest) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetEndpointAgentLabels

`func (o *DynamicTestRequest) GetEndpointAgentLabels() []string`

GetEndpointAgentLabels returns the EndpointAgentLabels field if non-nil, zero value otherwise.

### GetEndpointAgentLabelsOk

`func (o *DynamicTestRequest) GetEndpointAgentLabelsOk() ([]string, bool)`

GetEndpointAgentLabelsOk returns a tuple with the EndpointAgentLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentLabels

`func (o *DynamicTestRequest) SetEndpointAgentLabels(v []string)`

SetEndpointAgentLabels sets EndpointAgentLabels field to given value.

### HasEndpointAgentLabels

`func (o *DynamicTestRequest) HasEndpointAgentLabels() bool`

HasEndpointAgentLabels returns a boolean if a field has been set.


### GetTagIds

`func (o *DynamicTestRequest) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *DynamicTestRequest) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *DynamicTestRequest) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *DynamicTestRequest) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *DynamicTestRequest) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *DynamicTestRequest) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *DynamicTestRequest) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *DynamicTestRequest) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *DynamicTestRequest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *DynamicTestRequest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *DynamicTestRequest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *DynamicTestRequest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetMaxMachines

`func (o *DynamicTestRequest) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *DynamicTestRequest) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *DynamicTestRequest) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *DynamicTestRequest) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetApplication

`func (o *DynamicTestRequest) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *DynamicTestRequest) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *DynamicTestRequest) SetApplication(v string)`

SetApplication sets Application field to given value.


### GetProtocol

`func (o *DynamicTestRequest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *DynamicTestRequest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *DynamicTestRequest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *DynamicTestRequest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *DynamicTestRequest) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *DynamicTestRequest) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *DynamicTestRequest) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *DynamicTestRequest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetTestName

`func (o *DynamicTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *DynamicTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *DynamicTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.


### GetHasPathTraceInSession

`func (o *DynamicTestRequest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *DynamicTestRequest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *DynamicTestRequest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *DynamicTestRequest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetIpVersion

`func (o *DynamicTestRequest) GetIpVersion() EndpointIpVersionIn`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *DynamicTestRequest) GetIpVersionOk() (*EndpointIpVersionIn, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *DynamicTestRequest) SetIpVersion(v EndpointIpVersionIn)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *DynamicTestRequest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


