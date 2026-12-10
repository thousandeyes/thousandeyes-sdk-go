# EndpointAgentToServerTestRequest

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
**ServerName** | Pointer to **string** | A server address without a protocol or IP address. **Deprecated, use &#x60;server&#x60; instead**. | [optional] 
**Server** | **string** | Target domain name or IP address. | 
**Port** | Pointer to **int32** | Port number. | [optional] [default to 443]
**IsPrioritized** | Pointer to **bool** | Indicates whether the test should be prioritized when the number of tests assigned to an agent exceeds the license limit. | [optional] [default to false]
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]

## Methods

### NewEndpointAgentToServerTestRequest

`func NewEndpointAgentToServerTestRequest(testName string, server string) *EndpointAgentToServerTestRequest`

NewEndpointAgentToServerTestRequest instantiates a new EndpointAgentToServerTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentToServerTestRequestWithDefaults

`func NewEndpointAgentToServerTestRequestWithDefaults() *EndpointAgentToServerTestRequest`

NewEndpointAgentToServerTestRequestWithDefaults instantiates a new EndpointAgentToServerTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointAgentToServerTestRequest) GetAgentSelectorType() EndpointTestAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointAgentToServerTestRequest) GetAgentSelectorTypeOk() (*EndpointTestAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointAgentToServerTestRequest) SetAgentSelectorType(v EndpointTestAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointAgentToServerTestRequest) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointAgentToServerTestRequest) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointAgentToServerTestRequest) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointAgentToServerTestRequest) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointAgentToServerTestRequest) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetEndpointAgentLabels

`func (o *EndpointAgentToServerTestRequest) GetEndpointAgentLabels() []string`

GetEndpointAgentLabels returns the EndpointAgentLabels field if non-nil, zero value otherwise.

### GetEndpointAgentLabelsOk

`func (o *EndpointAgentToServerTestRequest) GetEndpointAgentLabelsOk() ([]string, bool)`

GetEndpointAgentLabelsOk returns a tuple with the EndpointAgentLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentLabels

`func (o *EndpointAgentToServerTestRequest) SetEndpointAgentLabels(v []string)`

SetEndpointAgentLabels sets EndpointAgentLabels field to given value.

### HasEndpointAgentLabels

`func (o *EndpointAgentToServerTestRequest) HasEndpointAgentLabels() bool`

HasEndpointAgentLabels returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointAgentToServerTestRequest) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointAgentToServerTestRequest) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointAgentToServerTestRequest) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointAgentToServerTestRequest) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointAgentToServerTestRequest) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointAgentToServerTestRequest) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointAgentToServerTestRequest) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointAgentToServerTestRequest) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointAgentToServerTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointAgentToServerTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointAgentToServerTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.


### GetIpVersion

`func (o *EndpointAgentToServerTestRequest) GetIpVersion() EndpointIpVersionIn`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointAgentToServerTestRequest) GetIpVersionOk() (*EndpointIpVersionIn, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointAgentToServerTestRequest) SetIpVersion(v EndpointIpVersionIn)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointAgentToServerTestRequest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.


### GetServerName

`func (o *EndpointAgentToServerTestRequest) GetServerName() string`

GetServerName returns the ServerName field if non-nil, zero value otherwise.

### GetServerNameOk

`func (o *EndpointAgentToServerTestRequest) GetServerNameOk() (*string, bool)`

GetServerNameOk returns a tuple with the ServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerName

`func (o *EndpointAgentToServerTestRequest) SetServerName(v string)`

SetServerName sets ServerName field to given value.

### HasServerName

`func (o *EndpointAgentToServerTestRequest) HasServerName() bool`

HasServerName returns a boolean if a field has been set.


### GetServer

`func (o *EndpointAgentToServerTestRequest) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *EndpointAgentToServerTestRequest) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *EndpointAgentToServerTestRequest) SetServer(v string)`

SetServer sets Server field to given value.


### GetPort

`func (o *EndpointAgentToServerTestRequest) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *EndpointAgentToServerTestRequest) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *EndpointAgentToServerTestRequest) SetPort(v int32)`

SetPort sets Port field to given value.

### HasPort

`func (o *EndpointAgentToServerTestRequest) HasPort() bool`

HasPort returns a boolean if a field has been set.


### GetIsPrioritized

`func (o *EndpointAgentToServerTestRequest) GetIsPrioritized() bool`

GetIsPrioritized returns the IsPrioritized field if non-nil, zero value otherwise.

### GetIsPrioritizedOk

`func (o *EndpointAgentToServerTestRequest) GetIsPrioritizedOk() (*bool, bool)`

GetIsPrioritizedOk returns a tuple with the IsPrioritized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrioritized

`func (o *EndpointAgentToServerTestRequest) SetIsPrioritized(v bool)`

SetIsPrioritized sets IsPrioritized field to given value.

### HasIsPrioritized

`func (o *EndpointAgentToServerTestRequest) HasIsPrioritized() bool`

HasIsPrioritized returns a boolean if a field has been set.


### GetInterval

`func (o *EndpointAgentToServerTestRequest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointAgentToServerTestRequest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointAgentToServerTestRequest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointAgentToServerTestRequest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointAgentToServerTestRequest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointAgentToServerTestRequest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointAgentToServerTestRequest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointAgentToServerTestRequest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


