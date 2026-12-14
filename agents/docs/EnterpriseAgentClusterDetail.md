# EnterpriseAgentClusterDetail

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
**NotificationRules** | Pointer to [**[]NotificationRules**](NotificationRules.md) | List of notification rule objects configured on agent | [optional] 
**Labels** | Pointer to [**[]AgentLabel**](AgentLabel.md) | List of labels. See &#x60;/labels&#x60; for more information. | [optional] [readonly] 
**Tags** | Pointer to [**[]AgentTag**](AgentTag.md) | List of tags. See &#x60;/tags&#x60; for more information. | [optional] [readonly] 
**AgentType** | **string** | Enterprise Cluster agent type. | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewEnterpriseAgentClusterDetail

`func NewEnterpriseAgentClusterDetail(agentType string) *EnterpriseAgentClusterDetail`

NewEnterpriseAgentClusterDetail instantiates a new EnterpriseAgentClusterDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentClusterDetailWithDefaults

`func NewEnterpriseAgentClusterDetailWithDefaults() *EnterpriseAgentClusterDetail`

NewEnterpriseAgentClusterDetailWithDefaults instantiates a new EnterpriseAgentClusterDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddresses

`func (o *EnterpriseAgentClusterDetail) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *EnterpriseAgentClusterDetail) GetIpAddressesOk() ([]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *EnterpriseAgentClusterDetail) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *EnterpriseAgentClusterDetail) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.


### GetPublicIpAddresses

`func (o *EnterpriseAgentClusterDetail) GetPublicIpAddresses() []string`

GetPublicIpAddresses returns the PublicIpAddresses field if non-nil, zero value otherwise.

### GetPublicIpAddressesOk

`func (o *EnterpriseAgentClusterDetail) GetPublicIpAddressesOk() ([]string, bool)`

GetPublicIpAddressesOk returns a tuple with the PublicIpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddresses

`func (o *EnterpriseAgentClusterDetail) SetPublicIpAddresses(v []string)`

SetPublicIpAddresses sets PublicIpAddresses field to given value.

### HasPublicIpAddresses

`func (o *EnterpriseAgentClusterDetail) HasPublicIpAddresses() bool`

HasPublicIpAddresses returns a boolean if a field has been set.


### GetNetwork

`func (o *EnterpriseAgentClusterDetail) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *EnterpriseAgentClusterDetail) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *EnterpriseAgentClusterDetail) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *EnterpriseAgentClusterDetail) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetAgentId

`func (o *EnterpriseAgentClusterDetail) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EnterpriseAgentClusterDetail) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EnterpriseAgentClusterDetail) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *EnterpriseAgentClusterDetail) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetAgentName

`func (o *EnterpriseAgentClusterDetail) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *EnterpriseAgentClusterDetail) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *EnterpriseAgentClusterDetail) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *EnterpriseAgentClusterDetail) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetLocation

`func (o *EnterpriseAgentClusterDetail) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *EnterpriseAgentClusterDetail) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *EnterpriseAgentClusterDetail) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *EnterpriseAgentClusterDetail) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetCountryId

`func (o *EnterpriseAgentClusterDetail) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *EnterpriseAgentClusterDetail) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *EnterpriseAgentClusterDetail) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *EnterpriseAgentClusterDetail) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetCoordinates

`func (o *EnterpriseAgentClusterDetail) GetCoordinates() Coordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *EnterpriseAgentClusterDetail) GetCoordinatesOk() (*Coordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *EnterpriseAgentClusterDetail) SetCoordinates(v Coordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *EnterpriseAgentClusterDetail) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetNetworkProviderInfo

`func (o *EnterpriseAgentClusterDetail) GetNetworkProviderInfo() SimpleAgentAllOfNetworkProviderInfo`

GetNetworkProviderInfo returns the NetworkProviderInfo field if non-nil, zero value otherwise.

### GetNetworkProviderInfoOk

`func (o *EnterpriseAgentClusterDetail) GetNetworkProviderInfoOk() (*SimpleAgentAllOfNetworkProviderInfo, bool)`

GetNetworkProviderInfoOk returns a tuple with the NetworkProviderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProviderInfo

`func (o *EnterpriseAgentClusterDetail) SetNetworkProviderInfo(v SimpleAgentAllOfNetworkProviderInfo)`

SetNetworkProviderInfo sets NetworkProviderInfo field to given value.

### HasNetworkProviderInfo

`func (o *EnterpriseAgentClusterDetail) HasNetworkProviderInfo() bool`

HasNetworkProviderInfo returns a boolean if a field has been set.


### GetEnabled

`func (o *EnterpriseAgentClusterDetail) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *EnterpriseAgentClusterDetail) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *EnterpriseAgentClusterDetail) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *EnterpriseAgentClusterDetail) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetVerifySslCertificates

`func (o *EnterpriseAgentClusterDetail) GetVerifySslCertificates() bool`

GetVerifySslCertificates returns the VerifySslCertificates field if non-nil, zero value otherwise.

### GetVerifySslCertificatesOk

`func (o *EnterpriseAgentClusterDetail) GetVerifySslCertificatesOk() (*bool, bool)`

GetVerifySslCertificatesOk returns a tuple with the VerifySslCertificates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifySslCertificates

`func (o *EnterpriseAgentClusterDetail) SetVerifySslCertificates(v bool)`

SetVerifySslCertificates sets VerifySslCertificates field to given value.

### HasVerifySslCertificates

`func (o *EnterpriseAgentClusterDetail) HasVerifySslCertificates() bool`

HasVerifySslCertificates returns a boolean if a field has been set.


### GetPrefix

`func (o *EnterpriseAgentClusterDetail) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *EnterpriseAgentClusterDetail) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *EnterpriseAgentClusterDetail) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *EnterpriseAgentClusterDetail) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetTestIds

`func (o *EnterpriseAgentClusterDetail) GetTestIds() []int64`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *EnterpriseAgentClusterDetail) GetTestIdsOk() ([]int64, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *EnterpriseAgentClusterDetail) SetTestIds(v []int64)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *EnterpriseAgentClusterDetail) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetTests

`func (o *EnterpriseAgentClusterDetail) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *EnterpriseAgentClusterDetail) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *EnterpriseAgentClusterDetail) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *EnterpriseAgentClusterDetail) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetClusterMembers

`func (o *EnterpriseAgentClusterDetail) GetClusterMembers() []ClusterMember`

GetClusterMembers returns the ClusterMembers field if non-nil, zero value otherwise.

### GetClusterMembersOk

`func (o *EnterpriseAgentClusterDetail) GetClusterMembersOk() ([]ClusterMember, bool)`

GetClusterMembersOk returns a tuple with the ClusterMembers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClusterMembers

`func (o *EnterpriseAgentClusterDetail) SetClusterMembers(v []ClusterMember)`

SetClusterMembers sets ClusterMembers field to given value.

### HasClusterMembers

`func (o *EnterpriseAgentClusterDetail) HasClusterMembers() bool`

HasClusterMembers returns a boolean if a field has been set.


### GetUtilization

`func (o *EnterpriseAgentClusterDetail) GetUtilization() int32`

GetUtilization returns the Utilization field if non-nil, zero value otherwise.

### GetUtilizationOk

`func (o *EnterpriseAgentClusterDetail) GetUtilizationOk() (*int32, bool)`

GetUtilizationOk returns a tuple with the Utilization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUtilization

`func (o *EnterpriseAgentClusterDetail) SetUtilization(v int32)`

SetUtilization sets Utilization field to given value.

### HasUtilization

`func (o *EnterpriseAgentClusterDetail) HasUtilization() bool`

HasUtilization returns a boolean if a field has been set.


### GetAccountGroups

`func (o *EnterpriseAgentClusterDetail) GetAccountGroups() []AccountGroup`

GetAccountGroups returns the AccountGroups field if non-nil, zero value otherwise.

### GetAccountGroupsOk

`func (o *EnterpriseAgentClusterDetail) GetAccountGroupsOk() ([]AccountGroup, bool)`

GetAccountGroupsOk returns a tuple with the AccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroups

`func (o *EnterpriseAgentClusterDetail) SetAccountGroups(v []AccountGroup)`

SetAccountGroups sets AccountGroups field to given value.

### HasAccountGroups

`func (o *EnterpriseAgentClusterDetail) HasAccountGroups() bool`

HasAccountGroups returns a boolean if a field has been set.


### GetIpv6Policy

`func (o *EnterpriseAgentClusterDetail) GetIpv6Policy() EnterpriseAgentIpv6Policy`

GetIpv6Policy returns the Ipv6Policy field if non-nil, zero value otherwise.

### GetIpv6PolicyOk

`func (o *EnterpriseAgentClusterDetail) GetIpv6PolicyOk() (*EnterpriseAgentIpv6Policy, bool)`

GetIpv6PolicyOk returns a tuple with the Ipv6Policy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpv6Policy

`func (o *EnterpriseAgentClusterDetail) SetIpv6Policy(v EnterpriseAgentIpv6Policy)`

SetIpv6Policy sets Ipv6Policy field to given value.

### HasIpv6Policy

`func (o *EnterpriseAgentClusterDetail) HasIpv6Policy() bool`

HasIpv6Policy returns a boolean if a field has been set.


### GetErrorDetails

`func (o *EnterpriseAgentClusterDetail) GetErrorDetails() []ErrorDetail`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *EnterpriseAgentClusterDetail) GetErrorDetailsOk() ([]ErrorDetail, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *EnterpriseAgentClusterDetail) SetErrorDetails(v []ErrorDetail)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *EnterpriseAgentClusterDetail) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetHostname

`func (o *EnterpriseAgentClusterDetail) GetHostname() string`

GetHostname returns the Hostname field if non-nil, zero value otherwise.

### GetHostnameOk

`func (o *EnterpriseAgentClusterDetail) GetHostnameOk() (*string, bool)`

GetHostnameOk returns a tuple with the Hostname field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostname

`func (o *EnterpriseAgentClusterDetail) SetHostname(v string)`

SetHostname sets Hostname field to given value.

### HasHostname

`func (o *EnterpriseAgentClusterDetail) HasHostname() bool`

HasHostname returns a boolean if a field has been set.


### GetLastSeen

`func (o *EnterpriseAgentClusterDetail) GetLastSeen() time.Time`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *EnterpriseAgentClusterDetail) GetLastSeenOk() (*time.Time, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *EnterpriseAgentClusterDetail) SetLastSeen(v time.Time)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *EnterpriseAgentClusterDetail) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.


### GetAgentState

`func (o *EnterpriseAgentClusterDetail) GetAgentState() EnterpriseAgentState`

GetAgentState returns the AgentState field if non-nil, zero value otherwise.

### GetAgentStateOk

`func (o *EnterpriseAgentClusterDetail) GetAgentStateOk() (*EnterpriseAgentState, bool)`

GetAgentStateOk returns a tuple with the AgentState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentState

`func (o *EnterpriseAgentClusterDetail) SetAgentState(v EnterpriseAgentState)`

SetAgentState sets AgentState field to given value.

### HasAgentState

`func (o *EnterpriseAgentClusterDetail) HasAgentState() bool`

HasAgentState returns a boolean if a field has been set.


### GetKeepBrowserCache

`func (o *EnterpriseAgentClusterDetail) GetKeepBrowserCache() bool`

GetKeepBrowserCache returns the KeepBrowserCache field if non-nil, zero value otherwise.

### GetKeepBrowserCacheOk

`func (o *EnterpriseAgentClusterDetail) GetKeepBrowserCacheOk() (*bool, bool)`

GetKeepBrowserCacheOk returns a tuple with the KeepBrowserCache field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeepBrowserCache

`func (o *EnterpriseAgentClusterDetail) SetKeepBrowserCache(v bool)`

SetKeepBrowserCache sets KeepBrowserCache field to given value.

### HasKeepBrowserCache

`func (o *EnterpriseAgentClusterDetail) HasKeepBrowserCache() bool`

HasKeepBrowserCache returns a boolean if a field has been set.


### GetCreatedDate

`func (o *EnterpriseAgentClusterDetail) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *EnterpriseAgentClusterDetail) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *EnterpriseAgentClusterDetail) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *EnterpriseAgentClusterDetail) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetTargetForTests

`func (o *EnterpriseAgentClusterDetail) GetTargetForTests() string`

GetTargetForTests returns the TargetForTests field if non-nil, zero value otherwise.

### GetTargetForTestsOk

`func (o *EnterpriseAgentClusterDetail) GetTargetForTestsOk() (*string, bool)`

GetTargetForTestsOk returns a tuple with the TargetForTests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetForTests

`func (o *EnterpriseAgentClusterDetail) SetTargetForTests(v string)`

SetTargetForTests sets TargetForTests field to given value.

### HasTargetForTests

`func (o *EnterpriseAgentClusterDetail) HasTargetForTests() bool`

HasTargetForTests returns a boolean if a field has been set.


### GetSerialNumber

`func (o *EnterpriseAgentClusterDetail) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *EnterpriseAgentClusterDetail) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *EnterpriseAgentClusterDetail) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *EnterpriseAgentClusterDetail) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.


### GetLocalResolutionPrefixes

`func (o *EnterpriseAgentClusterDetail) GetLocalResolutionPrefixes() []string`

GetLocalResolutionPrefixes returns the LocalResolutionPrefixes field if non-nil, zero value otherwise.

### GetLocalResolutionPrefixesOk

`func (o *EnterpriseAgentClusterDetail) GetLocalResolutionPrefixesOk() ([]string, bool)`

GetLocalResolutionPrefixesOk returns a tuple with the LocalResolutionPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalResolutionPrefixes

`func (o *EnterpriseAgentClusterDetail) SetLocalResolutionPrefixes(v []string)`

SetLocalResolutionPrefixes sets LocalResolutionPrefixes field to given value.

### HasLocalResolutionPrefixes

`func (o *EnterpriseAgentClusterDetail) HasLocalResolutionPrefixes() bool`

HasLocalResolutionPrefixes returns a boolean if a field has been set.


### GetInterfaceIpMapping

`func (o *EnterpriseAgentClusterDetail) GetInterfaceIpMapping() []InterfaceIpMapping`

GetInterfaceIpMapping returns the InterfaceIpMapping field if non-nil, zero value otherwise.

### GetInterfaceIpMappingOk

`func (o *EnterpriseAgentClusterDetail) GetInterfaceIpMappingOk() ([]InterfaceIpMapping, bool)`

GetInterfaceIpMappingOk returns a tuple with the InterfaceIpMapping field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfaceIpMapping

`func (o *EnterpriseAgentClusterDetail) SetInterfaceIpMapping(v []InterfaceIpMapping)`

SetInterfaceIpMapping sets InterfaceIpMapping field to given value.

### HasInterfaceIpMapping

`func (o *EnterpriseAgentClusterDetail) HasInterfaceIpMapping() bool`

HasInterfaceIpMapping returns a boolean if a field has been set.


### GetNotificationRules

`func (o *EnterpriseAgentClusterDetail) GetNotificationRules() []NotificationRules`

GetNotificationRules returns the NotificationRules field if non-nil, zero value otherwise.

### GetNotificationRulesOk

`func (o *EnterpriseAgentClusterDetail) GetNotificationRulesOk() ([]NotificationRules, bool)`

GetNotificationRulesOk returns a tuple with the NotificationRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationRules

`func (o *EnterpriseAgentClusterDetail) SetNotificationRules(v []NotificationRules)`

SetNotificationRules sets NotificationRules field to given value.

### HasNotificationRules

`func (o *EnterpriseAgentClusterDetail) HasNotificationRules() bool`

HasNotificationRules returns a boolean if a field has been set.


### GetLabels

`func (o *EnterpriseAgentClusterDetail) GetLabels() []AgentLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *EnterpriseAgentClusterDetail) GetLabelsOk() ([]AgentLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *EnterpriseAgentClusterDetail) SetLabels(v []AgentLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *EnterpriseAgentClusterDetail) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *EnterpriseAgentClusterDetail) GetTags() []AgentTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *EnterpriseAgentClusterDetail) GetTagsOk() ([]AgentTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *EnterpriseAgentClusterDetail) SetTags(v []AgentTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *EnterpriseAgentClusterDetail) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetAgentType

`func (o *EnterpriseAgentClusterDetail) GetAgentType() string`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *EnterpriseAgentClusterDetail) GetAgentTypeOk() (*string, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *EnterpriseAgentClusterDetail) SetAgentType(v string)`

SetAgentType sets AgentType field to given value.


### GetLinks

`func (o *EnterpriseAgentClusterDetail) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EnterpriseAgentClusterDetail) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EnterpriseAgentClusterDetail) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EnterpriseAgentClusterDetail) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


