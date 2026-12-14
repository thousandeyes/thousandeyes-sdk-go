# CloudAgentDetail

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
**AgentType** | **string** | Cloud agent type. | 
**Tests** | Pointer to [**[]SimpleTest**](SimpleTest.md) | List of tests. See &#x60;/tests&#x60; for more information. | [optional] 
**Labels** | Pointer to [**[]AgentLabel**](AgentLabel.md) | List of labels - see &#x60;/labels&#x60; for more information. | [optional] [readonly] 
**Tags** | Pointer to [**[]AgentTag**](AgentTag.md) | List of tags. See &#x60;/tags&#x60; for more information. | [optional] [readonly] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewCloudAgentDetail

`func NewCloudAgentDetail(agentType string) *CloudAgentDetail`

NewCloudAgentDetail instantiates a new CloudAgentDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloudAgentDetailWithDefaults

`func NewCloudAgentDetailWithDefaults() *CloudAgentDetail`

NewCloudAgentDetailWithDefaults instantiates a new CloudAgentDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddresses

`func (o *CloudAgentDetail) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *CloudAgentDetail) GetIpAddressesOk() ([]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *CloudAgentDetail) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *CloudAgentDetail) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.


### GetPublicIpAddresses

`func (o *CloudAgentDetail) GetPublicIpAddresses() []string`

GetPublicIpAddresses returns the PublicIpAddresses field if non-nil, zero value otherwise.

### GetPublicIpAddressesOk

`func (o *CloudAgentDetail) GetPublicIpAddressesOk() ([]string, bool)`

GetPublicIpAddressesOk returns a tuple with the PublicIpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddresses

`func (o *CloudAgentDetail) SetPublicIpAddresses(v []string)`

SetPublicIpAddresses sets PublicIpAddresses field to given value.

### HasPublicIpAddresses

`func (o *CloudAgentDetail) HasPublicIpAddresses() bool`

HasPublicIpAddresses returns a boolean if a field has been set.


### GetNetwork

`func (o *CloudAgentDetail) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *CloudAgentDetail) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *CloudAgentDetail) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *CloudAgentDetail) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetAgentId

`func (o *CloudAgentDetail) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *CloudAgentDetail) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *CloudAgentDetail) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *CloudAgentDetail) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetAgentName

`func (o *CloudAgentDetail) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *CloudAgentDetail) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *CloudAgentDetail) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *CloudAgentDetail) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetLocation

`func (o *CloudAgentDetail) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *CloudAgentDetail) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *CloudAgentDetail) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *CloudAgentDetail) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetCountryId

`func (o *CloudAgentDetail) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *CloudAgentDetail) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *CloudAgentDetail) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *CloudAgentDetail) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetCoordinates

`func (o *CloudAgentDetail) GetCoordinates() Coordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *CloudAgentDetail) GetCoordinatesOk() (*Coordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *CloudAgentDetail) SetCoordinates(v Coordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *CloudAgentDetail) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetNetworkProviderInfo

`func (o *CloudAgentDetail) GetNetworkProviderInfo() SimpleAgentAllOfNetworkProviderInfo`

GetNetworkProviderInfo returns the NetworkProviderInfo field if non-nil, zero value otherwise.

### GetNetworkProviderInfoOk

`func (o *CloudAgentDetail) GetNetworkProviderInfoOk() (*SimpleAgentAllOfNetworkProviderInfo, bool)`

GetNetworkProviderInfoOk returns a tuple with the NetworkProviderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProviderInfo

`func (o *CloudAgentDetail) SetNetworkProviderInfo(v SimpleAgentAllOfNetworkProviderInfo)`

SetNetworkProviderInfo sets NetworkProviderInfo field to given value.

### HasNetworkProviderInfo

`func (o *CloudAgentDetail) HasNetworkProviderInfo() bool`

HasNetworkProviderInfo returns a boolean if a field has been set.


### GetEnabled

`func (o *CloudAgentDetail) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *CloudAgentDetail) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *CloudAgentDetail) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *CloudAgentDetail) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetVerifySslCertificates

`func (o *CloudAgentDetail) GetVerifySslCertificates() bool`

GetVerifySslCertificates returns the VerifySslCertificates field if non-nil, zero value otherwise.

### GetVerifySslCertificatesOk

`func (o *CloudAgentDetail) GetVerifySslCertificatesOk() (*bool, bool)`

GetVerifySslCertificatesOk returns a tuple with the VerifySslCertificates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifySslCertificates

`func (o *CloudAgentDetail) SetVerifySslCertificates(v bool)`

SetVerifySslCertificates sets VerifySslCertificates field to given value.

### HasVerifySslCertificates

`func (o *CloudAgentDetail) HasVerifySslCertificates() bool`

HasVerifySslCertificates returns a boolean if a field has been set.


### GetPrefix

`func (o *CloudAgentDetail) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *CloudAgentDetail) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *CloudAgentDetail) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *CloudAgentDetail) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetAgentType

`func (o *CloudAgentDetail) GetAgentType() string`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *CloudAgentDetail) GetAgentTypeOk() (*string, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *CloudAgentDetail) SetAgentType(v string)`

SetAgentType sets AgentType field to given value.


### GetTests

`func (o *CloudAgentDetail) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *CloudAgentDetail) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *CloudAgentDetail) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *CloudAgentDetail) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLabels

`func (o *CloudAgentDetail) GetLabels() []AgentLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *CloudAgentDetail) GetLabelsOk() ([]AgentLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *CloudAgentDetail) SetLabels(v []AgentLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *CloudAgentDetail) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *CloudAgentDetail) GetTags() []AgentTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *CloudAgentDetail) GetTagsOk() ([]AgentTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *CloudAgentDetail) SetTags(v []AgentTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *CloudAgentDetail) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetLinks

`func (o *CloudAgentDetail) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *CloudAgentDetail) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *CloudAgentDetail) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *CloudAgentDetail) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


