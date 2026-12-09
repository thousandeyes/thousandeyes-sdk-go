# EndpointInstantTest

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

## Methods

### NewEndpointInstantTest

`func NewEndpointInstantTest(testName string) *EndpointInstantTest`

NewEndpointInstantTest instantiates a new EndpointInstantTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointInstantTestWithDefaults

`func NewEndpointInstantTestWithDefaults() *EndpointInstantTest`

NewEndpointInstantTestWithDefaults instantiates a new EndpointInstantTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentSelectorType

`func (o *EndpointInstantTest) GetAgentSelectorType() EndpointTestAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointInstantTest) GetAgentSelectorTypeOk() (*EndpointTestAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointInstantTest) SetAgentSelectorType(v EndpointTestAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointInstantTest) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointInstantTest) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointInstantTest) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointInstantTest) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointInstantTest) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetEndpointAgentLabels

`func (o *EndpointInstantTest) GetEndpointAgentLabels() []string`

GetEndpointAgentLabels returns the EndpointAgentLabels field if non-nil, zero value otherwise.

### GetEndpointAgentLabelsOk

`func (o *EndpointInstantTest) GetEndpointAgentLabelsOk() ([]string, bool)`

GetEndpointAgentLabelsOk returns a tuple with the EndpointAgentLabels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentLabels

`func (o *EndpointInstantTest) SetEndpointAgentLabels(v []string)`

SetEndpointAgentLabels sets EndpointAgentLabels field to given value.

### HasEndpointAgentLabels

`func (o *EndpointInstantTest) HasEndpointAgentLabels() bool`

HasEndpointAgentLabels returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointInstantTest) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointInstantTest) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointInstantTest) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointInstantTest) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointInstantTest) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointInstantTest) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointInstantTest) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointInstantTest) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointInstantTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointInstantTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointInstantTest) SetTestName(v string)`

SetTestName sets TestName field to given value.


### GetIpVersion

`func (o *EndpointInstantTest) GetIpVersion() EndpointIpVersionIn`

GetIpVersion returns the IpVersion field if non-nil, zero value otherwise.

### GetIpVersionOk

`func (o *EndpointInstantTest) GetIpVersionOk() (*EndpointIpVersionIn, bool)`

GetIpVersionOk returns a tuple with the IpVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpVersion

`func (o *EndpointInstantTest) SetIpVersion(v EndpointIpVersionIn)`

SetIpVersion sets IpVersion field to given value.

### HasIpVersion

`func (o *EndpointInstantTest) HasIpVersion() bool`

HasIpVersion returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


