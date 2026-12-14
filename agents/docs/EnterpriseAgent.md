# EnterpriseAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentType** | [**CloudEnterpriseAgentType**](CloudEnterpriseAgentType.md) |  | 
**IpAddresses** | Pointer to **[]string** | Array of private IP addresses. | [optional] [readonly] 
**PublicIpAddresses** | Pointer to **[]string** | Array of public IP addresses. | [optional] [readonly] 
**Network** | Pointer to **string** | Network (including ASN) of agent’s public IP. | [optional] [readonly] 
**AgentId** | Pointer to **string** | Unique ID of the agent. | [optional] [readonly] 
**AgentName** | Pointer to **string** | Name of the agent. | [optional] 
**Location** | Pointer to **string** | Location of the agent. | [optional] [readonly] 
**CountryId** | Pointer to **string** | 2-digit ISO country code | [optional] [readonly] 
**Coordinates** | Pointer to [**Coordinates**](Coordinates.md) |  | [optional] 
**NetworkProviderInfo** | Pointer to [**SimpleAgentAllOfNetworkProviderInfo**](SimpleAgentAllOfNetworkProviderInfo.md) |  | [optional] 
**Enabled** | Pointer to **bool** | Flag indicating if the agent is enabled. | [optional] 
**VerifySslCertificates** | Pointer to **bool** | Flag indicating if has normal SSL operations or  if instead it&#39;s set to ignore SSL errors on browserbot-based tests. | [optional] [readonly] 
**Prefix** | Pointer to **string** | Prefix containing agents public IP address. | [optional] [readonly] 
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

### NewEnterpriseAgent

`func NewEnterpriseAgent(agentType CloudEnterpriseAgentType) *EnterpriseAgent`

NewEnterpriseAgent instantiates a new EnterpriseAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentWithDefaults

`func NewEnterpriseAgentWithDefaults() *EnterpriseAgent`

NewEnterpriseAgentWithDefaults instantiates a new EnterpriseAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentType

`func (o *EnterpriseAgent) GetAgentType() CloudEnterpriseAgentType`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *EnterpriseAgent) GetAgentTypeOk() (*CloudEnterpriseAgentType, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *EnterpriseAgent) SetAgentType(v CloudEnterpriseAgentType)`

SetAgentType sets AgentType field to given value.


### GetIpAddresses

`func (o *EnterpriseAgent) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *EnterpriseAgent) GetIpAddressesOk() ([]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *EnterpriseAgent) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *EnterpriseAgent) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.


### GetPublicIpAddresses

`func (o *EnterpriseAgent) GetPublicIpAddresses() []string`

GetPublicIpAddresses returns the PublicIpAddresses field if non-nil, zero value otherwise.

### GetPublicIpAddressesOk

`func (o *EnterpriseAgent) GetPublicIpAddressesOk() ([]string, bool)`

GetPublicIpAddressesOk returns a tuple with the PublicIpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddresses

`func (o *EnterpriseAgent) SetPublicIpAddresses(v []string)`

SetPublicIpAddresses sets PublicIpAddresses field to given value.

### HasPublicIpAddresses

`func (o *EnterpriseAgent) HasPublicIpAddresses() bool`

HasPublicIpAddresses returns a boolean if a field has been set.


### GetNetwork

`func (o *EnterpriseAgent) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *EnterpriseAgent) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *EnterpriseAgent) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *EnterpriseAgent) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetAgentId

`func (o *EnterpriseAgent) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EnterpriseAgent) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EnterpriseAgent) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *EnterpriseAgent) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetAgentName

`func (o *EnterpriseAgent) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *EnterpriseAgent) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *EnterpriseAgent) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *EnterpriseAgent) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetLocation

`func (o *EnterpriseAgent) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *EnterpriseAgent) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *EnterpriseAgent) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *EnterpriseAgent) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetCountryId

`func (o *EnterpriseAgent) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *EnterpriseAgent) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *EnterpriseAgent) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *EnterpriseAgent) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetCoordinates

`func (o *EnterpriseAgent) GetCoordinates() Coordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *EnterpriseAgent) GetCoordinatesOk() (*Coordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *EnterpriseAgent) SetCoordinates(v Coordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *EnterpriseAgent) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetNetworkProviderInfo

`func (o *EnterpriseAgent) GetNetworkProviderInfo() SimpleAgentAllOfNetworkProviderInfo`

GetNetworkProviderInfo returns the NetworkProviderInfo field if non-nil, zero value otherwise.

### GetNetworkProviderInfoOk

`func (o *EnterpriseAgent) GetNetworkProviderInfoOk() (*SimpleAgentAllOfNetworkProviderInfo, bool)`

GetNetworkProviderInfoOk returns a tuple with the NetworkProviderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProviderInfo

`func (o *EnterpriseAgent) SetNetworkProviderInfo(v SimpleAgentAllOfNetworkProviderInfo)`

SetNetworkProviderInfo sets NetworkProviderInfo field to given value.

### HasNetworkProviderInfo

`func (o *EnterpriseAgent) HasNetworkProviderInfo() bool`

HasNetworkProviderInfo returns a boolean if a field has been set.


### GetEnabled

`func (o *EnterpriseAgent) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *EnterpriseAgent) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *EnterpriseAgent) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *EnterpriseAgent) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetVerifySslCertificates

`func (o *EnterpriseAgent) GetVerifySslCertificates() bool`

GetVerifySslCertificates returns the VerifySslCertificates field if non-nil, zero value otherwise.

### GetVerifySslCertificatesOk

`func (o *EnterpriseAgent) GetVerifySslCertificatesOk() (*bool, bool)`

GetVerifySslCertificatesOk returns a tuple with the VerifySslCertificates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifySslCertificates

`func (o *EnterpriseAgent) SetVerifySslCertificates(v bool)`

SetVerifySslCertificates sets VerifySslCertificates field to given value.

### HasVerifySslCertificates

`func (o *EnterpriseAgent) HasVerifySslCertificates() bool`

HasVerifySslCertificates returns a boolean if a field has been set.


### GetPrefix

`func (o *EnterpriseAgent) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *EnterpriseAgent) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *EnterpriseAgent) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *EnterpriseAgent) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetTestIds

`func (o *EnterpriseAgent) GetTestIds() []int64`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *EnterpriseAgent) GetTestIdsOk() ([]int64, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *EnterpriseAgent) SetTestIds(v []int64)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *EnterpriseAgent) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetTests

`func (o *EnterpriseAgent) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *EnterpriseAgent) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *EnterpriseAgent) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *EnterpriseAgent) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetClusterMembers

`func (o *EnterpriseAgent) GetClusterMembers() []ClusterMember`

GetClusterMembers returns the ClusterMembers field if non-nil, zero value otherwise.

### GetClusterMembersOk

`func (o *EnterpriseAgent) GetClusterMembersOk() ([]ClusterMember, bool)`

GetClusterMembersOk returns a tuple with the ClusterMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterMembers

`func (o *EnterpriseAgent) SetClusterMembers(v []ClusterMember)`

SetClusterMembers sets ClusterMembers field to given value.

### HasClusterMembers

`func (o *EnterpriseAgent) HasClusterMembers() bool`

HasClusterMembers returns a boolean if a field has been set.


### GetUtilization

`func (o *EnterpriseAgent) GetUtilization() int32`

GetUtilization returns the Utilization field if non-nil, zero value otherwise.

### GetUtilizationOk

`func (o *EnterpriseAgent) GetUtilizationOk() (*int32, bool)`

GetUtilizationOk returns a tuple with the Utilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtilization

`func (o *EnterpriseAgent) SetUtilization(v int32)`

SetUtilization sets Utilization field to given value.

### HasUtilization

`func (o *EnterpriseAgent) HasUtilization() bool`

HasUtilization returns a boolean if a field has been set.


### GetAccountGroups

`func (o *EnterpriseAgent) GetAccountGroups() []AccountGroup`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *EnterpriseAgent) GetAccountGroupsOk() ([]AccountGroup, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *EnterpriseAgent) SetAccountGroups(v []AccountGroup)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *EnterpriseAgent) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *EnterpriseAgent) GetIpv6Policy() EnterpriseAgentIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *EnterpriseAgent) GetIpv6PolicyOk() (*EnterpriseAgentIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *EnterpriseAgent) SetIpv6Policy(v EnterpriseAgentIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *EnterpriseAgent) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetErrorDetails

`func (o *EnterpriseAgent) GetErrorDetails() []ErrorDetail`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *EnterpriseAgent) GetErrorDetailsOk() ([]ErrorDetail, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *EnterpriseAgent) SetErrorDetails(v []ErrorDetail)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *EnterpriseAgent) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetHostname

`func (o *EnterpriseAgent) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *EnterpriseAgent) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *EnterpriseAgent) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *EnterpriseAgent) HasHostname() bool`

HasHostname returns a boolean if a field has been set.


### GetLastSeen

`func (o *EnterpriseAgent) GetLastSeen() time.Time`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *EnterpriseAgent) GetLastSeenOk() (*time.Time, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *EnterpriseAgent) SetLastSeen(v time.Time)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *EnterpriseAgent) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.


### GetAgentState

`func (o *EnterpriseAgent) GetAgentState() EnterpriseAgentState`

GetAgentState returns the AgentState field if non-nil, zero value otherwise.

### GetAgentStateOk

`func (o *EnterpriseAgent) GetAgentStateOk() (*EnterpriseAgentState, bool)`

GetAgentStateOk returns a tuple with the AgentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentState

`func (o *EnterpriseAgent) SetAgentState(v EnterpriseAgentState)`

SetAgentState sets AgentState field to given value.

### HasAgentState

`func (o *EnterpriseAgent) HasAgentState() bool`

HasAgentState returns a boolean if a field has been set.


### GetKeepBrowserCache

`func (o *EnterpriseAgent) GetKeepBrowserCache() bool`

GetKeepBrowserCache returns the KeepBrowserCache field if non-nil, zero value otherwise.

### GetKeepBrowserCacheOk

`func (o *EnterpriseAgent) GetKeepBrowserCacheOk() (*bool, bool)`

GetKeepBrowserCacheOk returns a tuple with the KeepBrowserCache field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepBrowserCache

`func (o *EnterpriseAgent) SetKeepBrowserCache(v bool)`

SetKeepBrowserCache sets KeepBrowserCache field to given value.

### HasKeepBrowserCache

`func (o *EnterpriseAgent) HasKeepBrowserCache() bool`

HasKeepBrowserCache returns a boolean if a field has been set.


### GetCreatedDate

`func (o *EnterpriseAgent) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *EnterpriseAgent) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *EnterpriseAgent) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *EnterpriseAgent) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetTargetForTests

`func (o *EnterpriseAgent) GetTargetForTests() string`

GetTargetForTests returns the TargetForTests field if non-nil, zero value otherwise.

### GetTargetForTestsOk

`func (o *EnterpriseAgent) GetTargetForTestsOk() (*string, bool)`

GetTargetForTestsOk returns a tuple with the TargetForTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetForTests

`func (o *EnterpriseAgent) SetTargetForTests(v string)`

SetTargetForTests sets TargetForTests field to given value.

### HasTargetForTests

`func (o *EnterpriseAgent) HasTargetForTests() bool`

HasTargetForTests returns a boolean if a field has been set.


### GetSerialNumber

`func (o *EnterpriseAgent) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *EnterpriseAgent) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *EnterpriseAgent) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *EnterpriseAgent) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.


### GetLocalResolutionPrefixes

`func (o *EnterpriseAgent) GetLocalResolutionPrefixes() []string`

GetLocalResolutionPrefixes returns the LocalResolutionPrefixes field if non-nil, zero value otherwise.

### GetLocalResolutionPrefixesOk

`func (o *EnterpriseAgent) GetLocalResolutionPrefixesOk() ([]string, bool)`

GetLocalResolutionPrefixesOk returns a tuple with the LocalResolutionPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalResolutionPrefixes

`func (o *EnterpriseAgent) SetLocalResolutionPrefixes(v []string)`

SetLocalResolutionPrefixes sets LocalResolutionPrefixes field to given value.

### HasLocalResolutionPrefixes

`func (o *EnterpriseAgent) HasLocalResolutionPrefixes() bool`

HasLocalResolutionPrefixes returns a boolean if a field has been set.


### GetInterfaceIpMapping

`func (o *EnterpriseAgent) GetInterfaceIpMapping() []InterfaceIpMapping`

GetInterfaceIpMapping returns the InterfaceIpMapping field if non-nil, zero value otherwise.

### GetInterfaceIpMappingOk

`func (o *EnterpriseAgent) GetInterfaceIpMappingOk() ([]InterfaceIpMapping, bool)`

GetInterfaceIpMappingOk returns a tuple with the InterfaceIpMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceIpMapping

`func (o *EnterpriseAgent) SetInterfaceIpMapping(v []InterfaceIpMapping)`

SetInterfaceIpMapping sets InterfaceIpMapping field to given value.

### HasInterfaceIpMapping

`func (o *EnterpriseAgent) HasInterfaceIpMapping() bool`

HasInterfaceIpMapping returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


