# AgentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentName** | Pointer to **string** | Name of the agent. | [optional] 
**Enabled** | Pointer to **bool** | Flag indicating if the agent is enabled. | [optional] 
**AccountGroups** | Pointer to **[]string** | Contains a list of account groups IDs. See &#x60;/accounts-groups&#x60; for a list of account IDs | [optional] 
**Ipv6Policy** | Pointer to [**AgentIpv6Policy**](AgentIpv6Policy.md) |  | [optional] 
**KeepBrowserCache** | Pointer to **bool** | Flag indicating if the agent retains cache. | [optional] 
**TargetForTests** | Pointer to **string** | Test target IP address. | [optional] 
**LocalResolutionPrefixes** | Pointer to **[]string** | Public IP ranges for rDNS lookups. The range must be in CIDR notation; for example, 10.1.1.0/24. Maximum of 5 prefixes allowed (Enterprise Agents and Enterprise Agent clusters only). | [optional] 
**Tests** | Pointer to **[]string** | Contains list of test IDs. See &#x60;/tests&#x60; to pull a list of available tests. | [optional] 

## Methods

### NewAgentRequest

`func NewAgentRequest() *AgentRequest`

NewAgentRequest instantiates a new AgentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentRequestWithDefaults

`func NewAgentRequestWithDefaults() *AgentRequest`

NewAgentRequestWithDefaults instantiates a new AgentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentName

`func (o *AgentRequest) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *AgentRequest) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *AgentRequest) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *AgentRequest) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetEnabled

`func (o *AgentRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *AgentRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *AgentRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *AgentRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetAccountGroups

`func (o *AgentRequest) GetAccountGroups() []string`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *AgentRequest) GetAccountGroupsOk() ([]string, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *AgentRequest) SetAccountGroups(v []string)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *AgentRequest) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *AgentRequest) GetIpv6Policy() AgentIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *AgentRequest) GetIpv6PolicyOk() (*AgentIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *AgentRequest) SetIpv6Policy(v AgentIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *AgentRequest) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetKeepBrowserCache

`func (o *AgentRequest) GetKeepBrowserCache() bool`

GetKeepBrowserCache returns the KeepBrowserCache field if non-nil, zero value otherwise.

### GetKeepBrowserCacheOk

`func (o *AgentRequest) GetKeepBrowserCacheOk() (*bool, bool)`

GetKeepBrowserCacheOk returns a tuple with the KeepBrowserCache field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepBrowserCache

`func (o *AgentRequest) SetKeepBrowserCache(v bool)`

SetKeepBrowserCache sets KeepBrowserCache field to given value.

### HasKeepBrowserCache

`func (o *AgentRequest) HasKeepBrowserCache() bool`

HasKeepBrowserCache returns a boolean if a field has been set.


### GetTargetForTests

`func (o *AgentRequest) GetTargetForTests() string`

GetTargetForTests returns the TargetForTests field if non-nil, zero value otherwise.

### GetTargetForTestsOk

`func (o *AgentRequest) GetTargetForTestsOk() (*string, bool)`

GetTargetForTestsOk returns a tuple with the TargetForTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetForTests

`func (o *AgentRequest) SetTargetForTests(v string)`

SetTargetForTests sets TargetForTests field to given value.

### HasTargetForTests

`func (o *AgentRequest) HasTargetForTests() bool`

HasTargetForTests returns a boolean if a field has been set.


### GetLocalResolutionPrefixes

`func (o *AgentRequest) GetLocalResolutionPrefixes() []string`

GetLocalResolutionPrefixes returns the LocalResolutionPrefixes field if non-nil, zero value otherwise.

### GetLocalResolutionPrefixesOk

`func (o *AgentRequest) GetLocalResolutionPrefixesOk() ([]string, bool)`

GetLocalResolutionPrefixesOk returns a tuple with the LocalResolutionPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalResolutionPrefixes

`func (o *AgentRequest) SetLocalResolutionPrefixes(v []string)`

SetLocalResolutionPrefixes sets LocalResolutionPrefixes field to given value.

### HasLocalResolutionPrefixes

`func (o *AgentRequest) HasLocalResolutionPrefixes() bool`

HasLocalResolutionPrefixes returns a boolean if a field has been set.


### GetTests

`func (o *AgentRequest) GetTests() []string`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *AgentRequest) GetTestsOk() ([]string, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *AgentRequest) SetTests(v []string)`

SetTests sets Tests field to given value.

### HasTests

`func (o *AgentRequest) HasTests() bool`

HasTests returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


