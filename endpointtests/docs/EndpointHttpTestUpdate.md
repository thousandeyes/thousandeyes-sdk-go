# EndpointHttpTestUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**IsEnabled** | Pointer to **bool** | Indicates if test is enabled. | [optional] [default to true]
**TcpProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]
**AgentSelectorType** | Pointer to [**EndpointTestPatchAgentSelectorType**](EndpointTestPatchAgentSelectorType.md) |  | [optional] 
**Agents** | Pointer to **[]string** | Replacement agent UUIDs. Only valid for specific-agents. | [optional] 
**TagIds** | Pointer to **[]string** | Replacement tag IDs, resolved in the caller&#39;s account group. Only valid for agent-tags, or an existing tag selector when the type is omitted. | [optional] 
**MaxMachines** | Pointer to **NullableInt32** | Maximum number of agents executing the test, subject to the account&#39;s scheduled or dynamic test limit. | [optional] 
**Url** | Pointer to **string** | The test target URL. You can optionally specify the protocol (&#x60;http&#x60; or &#x60;https&#x60;).   - **Default Protocol:** If no protocol is specified, &#x60;https&#x60; is used by default.  - **Port Number:** To specify a port, append it to the URL with a colon after the hostname or IP address (e.g., &#x60;https://example.com:443&#x60;).      - If no port is specified in the URL, the &#x60;port&#x60; is determined by the default for protocol (HTTP: 80, HTTPS: 443).  | [optional] 

## Methods

### NewEndpointHttpTestUpdate

`func NewEndpointHttpTestUpdate() *EndpointHttpTestUpdate`

NewEndpointHttpTestUpdate instantiates a new EndpointHttpTestUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointHttpTestUpdateWithDefaults

`func NewEndpointHttpTestUpdateWithDefaults() *EndpointHttpTestUpdate`

NewEndpointHttpTestUpdateWithDefaults instantiates a new EndpointHttpTestUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *EndpointHttpTestUpdate) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *EndpointHttpTestUpdate) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *EndpointHttpTestUpdate) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *EndpointHttpTestUpdate) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetTestName

`func (o *EndpointHttpTestUpdate) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *EndpointHttpTestUpdate) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *EndpointHttpTestUpdate) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *EndpointHttpTestUpdate) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointHttpTestUpdate) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointHttpTestUpdate) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointHttpTestUpdate) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointHttpTestUpdate) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIsEnabled

`func (o *EndpointHttpTestUpdate) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *EndpointHttpTestUpdate) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *EndpointHttpTestUpdate) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *EndpointHttpTestUpdate) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *EndpointHttpTestUpdate) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointHttpTestUpdate) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointHttpTestUpdate) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointHttpTestUpdate) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetAgentSelectorType

`func (o *EndpointHttpTestUpdate) GetAgentSelectorType() EndpointTestPatchAgentSelectorType`

GetAgentSelectorType returns the AgentSelectorType field if non-nil, zero value otherwise.

### GetAgentSelectorTypeOk

`func (o *EndpointHttpTestUpdate) GetAgentSelectorTypeOk() (*EndpointTestPatchAgentSelectorType, bool)`

GetAgentSelectorTypeOk returns a tuple with the AgentSelectorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentSelectorType

`func (o *EndpointHttpTestUpdate) SetAgentSelectorType(v EndpointTestPatchAgentSelectorType)`

SetAgentSelectorType sets AgentSelectorType field to given value.

### HasAgentSelectorType

`func (o *EndpointHttpTestUpdate) HasAgentSelectorType() bool`

HasAgentSelectorType returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointHttpTestUpdate) GetAgents() []string`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointHttpTestUpdate) GetAgentsOk() ([]string, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointHttpTestUpdate) SetAgents(v []string)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointHttpTestUpdate) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetTagIds

`func (o *EndpointHttpTestUpdate) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *EndpointHttpTestUpdate) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *EndpointHttpTestUpdate) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *EndpointHttpTestUpdate) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetMaxMachines

`func (o *EndpointHttpTestUpdate) GetMaxMachines() int32`

GetMaxMachines returns the MaxMachines field if non-nil, zero value otherwise.

### GetMaxMachinesOk

`func (o *EndpointHttpTestUpdate) GetMaxMachinesOk() (*int32, bool)`

GetMaxMachinesOk returns a tuple with the MaxMachines field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxMachines

`func (o *EndpointHttpTestUpdate) SetMaxMachines(v int32)`

SetMaxMachines sets MaxMachines field to given value.

### HasMaxMachines

`func (o *EndpointHttpTestUpdate) HasMaxMachines() bool`

HasMaxMachines returns a boolean if a field has been set.

### SetMaxMachinesNil

`func (o *EndpointHttpTestUpdate) SetMaxMachinesNil()`

SetMaxMachinesNil sets the value for MaxMachines to be an explicit nil

### UnsetMaxMachines

`func (o *EndpointHttpTestUpdate) UnsetMaxMachines()`

UnsetMaxMachines ensures that no value is present for MaxMachines, not even an explicit nil

### GetUrl

`func (o *EndpointHttpTestUpdate) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *EndpointHttpTestUpdate) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *EndpointHttpTestUpdate) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *EndpointHttpTestUpdate) HasUrl() bool`

HasUrl returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


