# EnterpriseAgentData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestIds** | Pointer to **[]int64** | List of test IDs assigned to the agent. | [optional] [readonly] 
**Tests** | Pointer to [**[]SimpleTest**](SimpleTest.md) | List of tests. See &#x60;/tests&#x60; for more information. | [optional] 
**ClusterMembers** | Pointer to [**[]ClusterMember**](ClusterMember.md) | If an enterprise agent is clustered, detailed information about each cluster member will be shown as array entries in the clusterMembers field. This field is not shown for Enterprise Agents in standalone mode, or for Cloud Agents. | [optional] [readonly] 
**Utilization** | Pointer to **int32** | Shows overall utilization percentage (online Enterprise Agents and Enterprise Clusters only). | [optional] [readonly] 
**AccountGroups** | Pointer to [**[]AccountGroup**](AccountGroup.md) | List of account groups. See /accounts-groups to pull a list of account IDs | [optional] 
**Ipv6Policy** | Pointer to [**EnterpriseAgentIpv6Policy**](EnterpriseAgentIpv6Policy.md) |  | [optional] 
**ErrorDetails** | Pointer to [**[]ErrorDetail**](ErrorDetail.md) | If an enterprise agent or a cluster member presents at least one error, the errors will be shown as an array of entries in the errorDetails field (Enterprise Agents and Enterprise Cluster members only) | [optional] [readonly] 
**Hostname** | Pointer to **string** | Fully qualified domain name of the agent (Enterprise Agents only) | [optional] [readonly] 
**LastSeen** | Pointer to **time.Time** | UTC last seen date (ISO date-time format). | [optional] [readonly] 
**AgentState** | Pointer to [**EnterpriseAgentState**](EnterpriseAgentState.md) |  | [optional] 
**KeepBrowserCache** | Pointer to **bool** | Flag indicating if the agent retains cache. | [optional] 
**CreatedDate** | Pointer to **time.Time** | UTC Agent creation date (ISO date-time format). | [optional] [readonly] 
**TargetForTests** | Pointer to **string** | Test target IP address. | [optional] 
**SerialNumber** | Pointer to **string** | Serial number of an enterprise agent or cluster member device. This field is not available for Cloud Agents. | [optional] [readonly] 
**LocalResolutionPrefixes** | Pointer to **[]string** | To perform rDNS lookups for public IP ranges, this field represents the public IP ranges. The range must be in CIDR notation; for example, 10.1.1.0/24. Maximum of 5 prefixes allowed (Enterprise Agents and Enterprise Agent clusters only). | [optional] 
**InterfaceIpMapping** | Pointer to [**[]InterfaceIpMapping**](InterfaceIpMapping.md) |  | [optional] [readonly] 

## Methods

### NewEnterpriseAgentData

`func NewEnterpriseAgentData() *EnterpriseAgentData`

NewEnterpriseAgentData instantiates a new EnterpriseAgentData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentDataWithDefaults

`func NewEnterpriseAgentDataWithDefaults() *EnterpriseAgentData`

NewEnterpriseAgentDataWithDefaults instantiates a new EnterpriseAgentData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestIds

`func (o *EnterpriseAgentData) GetTestIds() []int64`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *EnterpriseAgentData) GetTestIdsOk() ([]int64, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *EnterpriseAgentData) SetTestIds(v []int64)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *EnterpriseAgentData) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetTests

`func (o *EnterpriseAgentData) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *EnterpriseAgentData) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *EnterpriseAgentData) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *EnterpriseAgentData) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetClusterMembers

`func (o *EnterpriseAgentData) GetClusterMembers() []ClusterMember`

GetClusterMembers returns the ClusterMembers field if non-nil, zero value otherwise.

### GetClusterMembersOk

`func (o *EnterpriseAgentData) GetClusterMembersOk() ([]ClusterMember, bool)`

GetClusterMembersOk returns a tuple with the ClusterMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterMembers

`func (o *EnterpriseAgentData) SetClusterMembers(v []ClusterMember)`

SetClusterMembers sets ClusterMembers field to given value.

### HasClusterMembers

`func (o *EnterpriseAgentData) HasClusterMembers() bool`

HasClusterMembers returns a boolean if a field has been set.


### GetUtilization

`func (o *EnterpriseAgentData) GetUtilization() int32`

GetUtilization returns the Utilization field if non-nil, zero value otherwise.

### GetUtilizationOk

`func (o *EnterpriseAgentData) GetUtilizationOk() (*int32, bool)`

GetUtilizationOk returns a tuple with the Utilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtilization

`func (o *EnterpriseAgentData) SetUtilization(v int32)`

SetUtilization sets Utilization field to given value.

### HasUtilization

`func (o *EnterpriseAgentData) HasUtilization() bool`

HasUtilization returns a boolean if a field has been set.


### GetAccountGroups

`func (o *EnterpriseAgentData) GetAccountGroups() []AccountGroup`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *EnterpriseAgentData) GetAccountGroupsOk() ([]AccountGroup, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *EnterpriseAgentData) SetAccountGroups(v []AccountGroup)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *EnterpriseAgentData) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *EnterpriseAgentData) GetIpv6Policy() EnterpriseAgentIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *EnterpriseAgentData) GetIpv6PolicyOk() (*EnterpriseAgentIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *EnterpriseAgentData) SetIpv6Policy(v EnterpriseAgentIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *EnterpriseAgentData) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetErrorDetails

`func (o *EnterpriseAgentData) GetErrorDetails() []ErrorDetail`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *EnterpriseAgentData) GetErrorDetailsOk() ([]ErrorDetail, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *EnterpriseAgentData) SetErrorDetails(v []ErrorDetail)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *EnterpriseAgentData) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetHostname

`func (o *EnterpriseAgentData) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *EnterpriseAgentData) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *EnterpriseAgentData) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *EnterpriseAgentData) HasHostname() bool`

HasHostname returns a boolean if a field has been set.


### GetLastSeen

`func (o *EnterpriseAgentData) GetLastSeen() time.Time`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *EnterpriseAgentData) GetLastSeenOk() (*time.Time, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *EnterpriseAgentData) SetLastSeen(v time.Time)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *EnterpriseAgentData) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.


### GetAgentState

`func (o *EnterpriseAgentData) GetAgentState() EnterpriseAgentState`

GetAgentState returns the AgentState field if non-nil, zero value otherwise.

### GetAgentStateOk

`func (o *EnterpriseAgentData) GetAgentStateOk() (*EnterpriseAgentState, bool)`

GetAgentStateOk returns a tuple with the AgentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentState

`func (o *EnterpriseAgentData) SetAgentState(v EnterpriseAgentState)`

SetAgentState sets AgentState field to given value.

### HasAgentState

`func (o *EnterpriseAgentData) HasAgentState() bool`

HasAgentState returns a boolean if a field has been set.


### GetKeepBrowserCache

`func (o *EnterpriseAgentData) GetKeepBrowserCache() bool`

GetKeepBrowserCache returns the KeepBrowserCache field if non-nil, zero value otherwise.

### GetKeepBrowserCacheOk

`func (o *EnterpriseAgentData) GetKeepBrowserCacheOk() (*bool, bool)`

GetKeepBrowserCacheOk returns a tuple with the KeepBrowserCache field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepBrowserCache

`func (o *EnterpriseAgentData) SetKeepBrowserCache(v bool)`

SetKeepBrowserCache sets KeepBrowserCache field to given value.

### HasKeepBrowserCache

`func (o *EnterpriseAgentData) HasKeepBrowserCache() bool`

HasKeepBrowserCache returns a boolean if a field has been set.


### GetCreatedDate

`func (o *EnterpriseAgentData) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *EnterpriseAgentData) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *EnterpriseAgentData) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *EnterpriseAgentData) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetTargetForTests

`func (o *EnterpriseAgentData) GetTargetForTests() string`

GetTargetForTests returns the TargetForTests field if non-nil, zero value otherwise.

### GetTargetForTestsOk

`func (o *EnterpriseAgentData) GetTargetForTestsOk() (*string, bool)`

GetTargetForTestsOk returns a tuple with the TargetForTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetForTests

`func (o *EnterpriseAgentData) SetTargetForTests(v string)`

SetTargetForTests sets TargetForTests field to given value.

### HasTargetForTests

`func (o *EnterpriseAgentData) HasTargetForTests() bool`

HasTargetForTests returns a boolean if a field has been set.


### GetSerialNumber

`func (o *EnterpriseAgentData) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *EnterpriseAgentData) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *EnterpriseAgentData) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *EnterpriseAgentData) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.


### GetLocalResolutionPrefixes

`func (o *EnterpriseAgentData) GetLocalResolutionPrefixes() []string`

GetLocalResolutionPrefixes returns the LocalResolutionPrefixes field if non-nil, zero value otherwise.

### GetLocalResolutionPrefixesOk

`func (o *EnterpriseAgentData) GetLocalResolutionPrefixesOk() ([]string, bool)`

GetLocalResolutionPrefixesOk returns a tuple with the LocalResolutionPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalResolutionPrefixes

`func (o *EnterpriseAgentData) SetLocalResolutionPrefixes(v []string)`

SetLocalResolutionPrefixes sets LocalResolutionPrefixes field to given value.

### HasLocalResolutionPrefixes

`func (o *EnterpriseAgentData) HasLocalResolutionPrefixes() bool`

HasLocalResolutionPrefixes returns a boolean if a field has been set.


### GetInterfaceIpMapping

`func (o *EnterpriseAgentData) GetInterfaceIpMapping() []InterfaceIpMapping`

GetInterfaceIpMapping returns the InterfaceIpMapping field if non-nil, zero value otherwise.

### GetInterfaceIpMappingOk

`func (o *EnterpriseAgentData) GetInterfaceIpMappingOk() ([]InterfaceIpMapping, bool)`

GetInterfaceIpMappingOk returns a tuple with the InterfaceIpMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceIpMapping

`func (o *EnterpriseAgentData) SetInterfaceIpMapping(v []InterfaceIpMapping)`

SetInterfaceIpMapping sets InterfaceIpMapping field to given value.

### HasInterfaceIpMapping

`func (o *EnterpriseAgentData) HasInterfaceIpMapping() bool`

HasInterfaceIpMapping returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


