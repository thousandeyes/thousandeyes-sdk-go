# SimpleEnterpriseAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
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

### NewSimpleEnterpriseAgent

`func NewSimpleEnterpriseAgent() *SimpleEnterpriseAgent`

NewSimpleEnterpriseAgent instantiates a new SimpleEnterpriseAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSimpleEnterpriseAgentWithDefaults

`func NewSimpleEnterpriseAgentWithDefaults() *SimpleEnterpriseAgent`

NewSimpleEnterpriseAgentWithDefaults instantiates a new SimpleEnterpriseAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddresses

`func (o *SimpleEnterpriseAgent) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *SimpleEnterpriseAgent) GetIpAddressesOk() ([]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *SimpleEnterpriseAgent) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *SimpleEnterpriseAgent) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.


### GetPublicIpAddresses

`func (o *SimpleEnterpriseAgent) GetPublicIpAddresses() []string`

GetPublicIpAddresses returns the PublicIpAddresses field if non-nil, zero value otherwise.

### GetPublicIpAddressesOk

`func (o *SimpleEnterpriseAgent) GetPublicIpAddressesOk() ([]string, bool)`

GetPublicIpAddressesOk returns a tuple with the PublicIpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddresses

`func (o *SimpleEnterpriseAgent) SetPublicIpAddresses(v []string)`

SetPublicIpAddresses sets PublicIpAddresses field to given value.

### HasPublicIpAddresses

`func (o *SimpleEnterpriseAgent) HasPublicIpAddresses() bool`

HasPublicIpAddresses returns a boolean if a field has been set.


### GetNetwork

`func (o *SimpleEnterpriseAgent) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *SimpleEnterpriseAgent) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *SimpleEnterpriseAgent) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *SimpleEnterpriseAgent) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetAgentId

`func (o *SimpleEnterpriseAgent) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *SimpleEnterpriseAgent) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *SimpleEnterpriseAgent) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *SimpleEnterpriseAgent) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetAgentName

`func (o *SimpleEnterpriseAgent) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *SimpleEnterpriseAgent) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *SimpleEnterpriseAgent) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *SimpleEnterpriseAgent) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetLocation

`func (o *SimpleEnterpriseAgent) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *SimpleEnterpriseAgent) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *SimpleEnterpriseAgent) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *SimpleEnterpriseAgent) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetCountryId

`func (o *SimpleEnterpriseAgent) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *SimpleEnterpriseAgent) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *SimpleEnterpriseAgent) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *SimpleEnterpriseAgent) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetCoordinates

`func (o *SimpleEnterpriseAgent) GetCoordinates() Coordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *SimpleEnterpriseAgent) GetCoordinatesOk() (*Coordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *SimpleEnterpriseAgent) SetCoordinates(v Coordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *SimpleEnterpriseAgent) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetNetworkProviderInfo

`func (o *SimpleEnterpriseAgent) GetNetworkProviderInfo() SimpleAgentAllOfNetworkProviderInfo`

GetNetworkProviderInfo returns the NetworkProviderInfo field if non-nil, zero value otherwise.

### GetNetworkProviderInfoOk

`func (o *SimpleEnterpriseAgent) GetNetworkProviderInfoOk() (*SimpleAgentAllOfNetworkProviderInfo, bool)`

GetNetworkProviderInfoOk returns a tuple with the NetworkProviderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProviderInfo

`func (o *SimpleEnterpriseAgent) SetNetworkProviderInfo(v SimpleAgentAllOfNetworkProviderInfo)`

SetNetworkProviderInfo sets NetworkProviderInfo field to given value.

### HasNetworkProviderInfo

`func (o *SimpleEnterpriseAgent) HasNetworkProviderInfo() bool`

HasNetworkProviderInfo returns a boolean if a field has been set.


### GetEnabled

`func (o *SimpleEnterpriseAgent) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SimpleEnterpriseAgent) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SimpleEnterpriseAgent) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SimpleEnterpriseAgent) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetVerifySslCertificates

`func (o *SimpleEnterpriseAgent) GetVerifySslCertificates() bool`

GetVerifySslCertificates returns the VerifySslCertificates field if non-nil, zero value otherwise.

### GetVerifySslCertificatesOk

`func (o *SimpleEnterpriseAgent) GetVerifySslCertificatesOk() (*bool, bool)`

GetVerifySslCertificatesOk returns a tuple with the VerifySslCertificates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifySslCertificates

`func (o *SimpleEnterpriseAgent) SetVerifySslCertificates(v bool)`

SetVerifySslCertificates sets VerifySslCertificates field to given value.

### HasVerifySslCertificates

`func (o *SimpleEnterpriseAgent) HasVerifySslCertificates() bool`

HasVerifySslCertificates returns a boolean if a field has been set.


### GetPrefix

`func (o *SimpleEnterpriseAgent) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *SimpleEnterpriseAgent) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *SimpleEnterpriseAgent) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *SimpleEnterpriseAgent) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetTestIds

`func (o *SimpleEnterpriseAgent) GetTestIds() []int64`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *SimpleEnterpriseAgent) GetTestIdsOk() ([]int64, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *SimpleEnterpriseAgent) SetTestIds(v []int64)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *SimpleEnterpriseAgent) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetTests

`func (o *SimpleEnterpriseAgent) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *SimpleEnterpriseAgent) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *SimpleEnterpriseAgent) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *SimpleEnterpriseAgent) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetClusterMembers

`func (o *SimpleEnterpriseAgent) GetClusterMembers() []ClusterMember`

GetClusterMembers returns the ClusterMembers field if non-nil, zero value otherwise.

### GetClusterMembersOk

`func (o *SimpleEnterpriseAgent) GetClusterMembersOk() ([]ClusterMember, bool)`

GetClusterMembersOk returns a tuple with the ClusterMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterMembers

`func (o *SimpleEnterpriseAgent) SetClusterMembers(v []ClusterMember)`

SetClusterMembers sets ClusterMembers field to given value.

### HasClusterMembers

`func (o *SimpleEnterpriseAgent) HasClusterMembers() bool`

HasClusterMembers returns a boolean if a field has been set.


### GetUtilization

`func (o *SimpleEnterpriseAgent) GetUtilization() int32`

GetUtilization returns the Utilization field if non-nil, zero value otherwise.

### GetUtilizationOk

`func (o *SimpleEnterpriseAgent) GetUtilizationOk() (*int32, bool)`

GetUtilizationOk returns a tuple with the Utilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtilization

`func (o *SimpleEnterpriseAgent) SetUtilization(v int32)`

SetUtilization sets Utilization field to given value.

### HasUtilization

`func (o *SimpleEnterpriseAgent) HasUtilization() bool`

HasUtilization returns a boolean if a field has been set.


### GetAccountGroups

`func (o *SimpleEnterpriseAgent) GetAccountGroups() []AccountGroup`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *SimpleEnterpriseAgent) GetAccountGroupsOk() ([]AccountGroup, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *SimpleEnterpriseAgent) SetAccountGroups(v []AccountGroup)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *SimpleEnterpriseAgent) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *SimpleEnterpriseAgent) GetIpv6Policy() EnterpriseAgentIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *SimpleEnterpriseAgent) GetIpv6PolicyOk() (*EnterpriseAgentIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *SimpleEnterpriseAgent) SetIpv6Policy(v EnterpriseAgentIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *SimpleEnterpriseAgent) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetErrorDetails

`func (o *SimpleEnterpriseAgent) GetErrorDetails() []ErrorDetail`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *SimpleEnterpriseAgent) GetErrorDetailsOk() ([]ErrorDetail, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *SimpleEnterpriseAgent) SetErrorDetails(v []ErrorDetail)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *SimpleEnterpriseAgent) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetHostname

`func (o *SimpleEnterpriseAgent) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *SimpleEnterpriseAgent) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *SimpleEnterpriseAgent) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *SimpleEnterpriseAgent) HasHostname() bool`

HasHostname returns a boolean if a field has been set.


### GetLastSeen

`func (o *SimpleEnterpriseAgent) GetLastSeen() time.Time`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *SimpleEnterpriseAgent) GetLastSeenOk() (*time.Time, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *SimpleEnterpriseAgent) SetLastSeen(v time.Time)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *SimpleEnterpriseAgent) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.


### GetAgentState

`func (o *SimpleEnterpriseAgent) GetAgentState() EnterpriseAgentState`

GetAgentState returns the AgentState field if non-nil, zero value otherwise.

### GetAgentStateOk

`func (o *SimpleEnterpriseAgent) GetAgentStateOk() (*EnterpriseAgentState, bool)`

GetAgentStateOk returns a tuple with the AgentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentState

`func (o *SimpleEnterpriseAgent) SetAgentState(v EnterpriseAgentState)`

SetAgentState sets AgentState field to given value.

### HasAgentState

`func (o *SimpleEnterpriseAgent) HasAgentState() bool`

HasAgentState returns a boolean if a field has been set.


### GetKeepBrowserCache

`func (o *SimpleEnterpriseAgent) GetKeepBrowserCache() bool`

GetKeepBrowserCache returns the KeepBrowserCache field if non-nil, zero value otherwise.

### GetKeepBrowserCacheOk

`func (o *SimpleEnterpriseAgent) GetKeepBrowserCacheOk() (*bool, bool)`

GetKeepBrowserCacheOk returns a tuple with the KeepBrowserCache field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepBrowserCache

`func (o *SimpleEnterpriseAgent) SetKeepBrowserCache(v bool)`

SetKeepBrowserCache sets KeepBrowserCache field to given value.

### HasKeepBrowserCache

`func (o *SimpleEnterpriseAgent) HasKeepBrowserCache() bool`

HasKeepBrowserCache returns a boolean if a field has been set.


### GetCreatedDate

`func (o *SimpleEnterpriseAgent) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *SimpleEnterpriseAgent) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *SimpleEnterpriseAgent) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *SimpleEnterpriseAgent) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetTargetForTests

`func (o *SimpleEnterpriseAgent) GetTargetForTests() string`

GetTargetForTests returns the TargetForTests field if non-nil, zero value otherwise.

### GetTargetForTestsOk

`func (o *SimpleEnterpriseAgent) GetTargetForTestsOk() (*string, bool)`

GetTargetForTestsOk returns a tuple with the TargetForTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetForTests

`func (o *SimpleEnterpriseAgent) SetTargetForTests(v string)`

SetTargetForTests sets TargetForTests field to given value.

### HasTargetForTests

`func (o *SimpleEnterpriseAgent) HasTargetForTests() bool`

HasTargetForTests returns a boolean if a field has been set.


### GetSerialNumber

`func (o *SimpleEnterpriseAgent) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *SimpleEnterpriseAgent) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *SimpleEnterpriseAgent) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *SimpleEnterpriseAgent) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.


### GetLocalResolutionPrefixes

`func (o *SimpleEnterpriseAgent) GetLocalResolutionPrefixes() []string`

GetLocalResolutionPrefixes returns the LocalResolutionPrefixes field if non-nil, zero value otherwise.

### GetLocalResolutionPrefixesOk

`func (o *SimpleEnterpriseAgent) GetLocalResolutionPrefixesOk() ([]string, bool)`

GetLocalResolutionPrefixesOk returns a tuple with the LocalResolutionPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalResolutionPrefixes

`func (o *SimpleEnterpriseAgent) SetLocalResolutionPrefixes(v []string)`

SetLocalResolutionPrefixes sets LocalResolutionPrefixes field to given value.

### HasLocalResolutionPrefixes

`func (o *SimpleEnterpriseAgent) HasLocalResolutionPrefixes() bool`

HasLocalResolutionPrefixes returns a boolean if a field has been set.


### GetInterfaceIpMapping

`func (o *SimpleEnterpriseAgent) GetInterfaceIpMapping() []InterfaceIpMapping`

GetInterfaceIpMapping returns the InterfaceIpMapping field if non-nil, zero value otherwise.

### GetInterfaceIpMappingOk

`func (o *SimpleEnterpriseAgent) GetInterfaceIpMappingOk() ([]InterfaceIpMapping, bool)`

GetInterfaceIpMappingOk returns a tuple with the InterfaceIpMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceIpMapping

`func (o *SimpleEnterpriseAgent) SetInterfaceIpMapping(v []InterfaceIpMapping)`

SetInterfaceIpMapping sets InterfaceIpMapping field to given value.

### HasInterfaceIpMapping

`func (o *SimpleEnterpriseAgent) HasInterfaceIpMapping() bool`

HasInterfaceIpMapping returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


