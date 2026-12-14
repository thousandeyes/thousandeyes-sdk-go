# TestAgentResponse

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
**SourceIpAddress** | Pointer to **string** | IP address of the agent interface used as the source for the test. Returned when a source interface is selected. | [optional] [readonly] 

## Methods

### NewTestAgentResponse

`func NewTestAgentResponse(agentType CloudEnterpriseAgentType) *TestAgentResponse`

NewTestAgentResponse instantiates a new TestAgentResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestAgentResponseWithDefaults

`func NewTestAgentResponseWithDefaults() *TestAgentResponse`

NewTestAgentResponseWithDefaults instantiates a new TestAgentResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentType

`func (o *TestAgentResponse) GetAgentType() CloudEnterpriseAgentType`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *TestAgentResponse) GetAgentTypeOk() (*CloudEnterpriseAgentType, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *TestAgentResponse) SetAgentType(v CloudEnterpriseAgentType)`

SetAgentType sets AgentType field to given value.


### GetIpAddresses

`func (o *TestAgentResponse) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *TestAgentResponse) GetIpAddressesOk() ([]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *TestAgentResponse) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *TestAgentResponse) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.


### GetPublicIpAddresses

`func (o *TestAgentResponse) GetPublicIpAddresses() []string`

GetPublicIpAddresses returns the PublicIpAddresses field if non-nil, zero value otherwise.

### GetPublicIpAddressesOk

`func (o *TestAgentResponse) GetPublicIpAddressesOk() ([]string, bool)`

GetPublicIpAddressesOk returns a tuple with the PublicIpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpAddresses

`func (o *TestAgentResponse) SetPublicIpAddresses(v []string)`

SetPublicIpAddresses sets PublicIpAddresses field to given value.

### HasPublicIpAddresses

`func (o *TestAgentResponse) HasPublicIpAddresses() bool`

HasPublicIpAddresses returns a boolean if a field has been set.


### GetNetwork

`func (o *TestAgentResponse) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *TestAgentResponse) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *TestAgentResponse) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *TestAgentResponse) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetAgentId

`func (o *TestAgentResponse) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *TestAgentResponse) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *TestAgentResponse) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *TestAgentResponse) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetAgentName

`func (o *TestAgentResponse) GetAgentName() string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *TestAgentResponse) GetAgentNameOk() (*string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *TestAgentResponse) SetAgentName(v string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *TestAgentResponse) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetLocation

`func (o *TestAgentResponse) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *TestAgentResponse) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *TestAgentResponse) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *TestAgentResponse) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetCountryId

`func (o *TestAgentResponse) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *TestAgentResponse) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *TestAgentResponse) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *TestAgentResponse) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetCoordinates

`func (o *TestAgentResponse) GetCoordinates() Coordinates`

GetCoordinates returns the Coordinates field if non-nil, zero value otherwise.

### GetCoordinatesOk

`func (o *TestAgentResponse) GetCoordinatesOk() (*Coordinates, bool)`

GetCoordinatesOk returns a tuple with the Coordinates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoordinates

`func (o *TestAgentResponse) SetCoordinates(v Coordinates)`

SetCoordinates sets Coordinates field to given value.

### HasCoordinates

`func (o *TestAgentResponse) HasCoordinates() bool`

HasCoordinates returns a boolean if a field has been set.


### GetNetworkProviderInfo

`func (o *TestAgentResponse) GetNetworkProviderInfo() SimpleAgentAllOfNetworkProviderInfo`

GetNetworkProviderInfo returns the NetworkProviderInfo field if non-nil, zero value otherwise.

### GetNetworkProviderInfoOk

`func (o *TestAgentResponse) GetNetworkProviderInfoOk() (*SimpleAgentAllOfNetworkProviderInfo, bool)`

GetNetworkProviderInfoOk returns a tuple with the NetworkProviderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProviderInfo

`func (o *TestAgentResponse) SetNetworkProviderInfo(v SimpleAgentAllOfNetworkProviderInfo)`

SetNetworkProviderInfo sets NetworkProviderInfo field to given value.

### HasNetworkProviderInfo

`func (o *TestAgentResponse) HasNetworkProviderInfo() bool`

HasNetworkProviderInfo returns a boolean if a field has been set.


### GetEnabled

`func (o *TestAgentResponse) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *TestAgentResponse) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *TestAgentResponse) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *TestAgentResponse) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetVerifySslCertificates

`func (o *TestAgentResponse) GetVerifySslCertificates() bool`

GetVerifySslCertificates returns the VerifySslCertificates field if non-nil, zero value otherwise.

### GetVerifySslCertificatesOk

`func (o *TestAgentResponse) GetVerifySslCertificatesOk() (*bool, bool)`

GetVerifySslCertificatesOk returns a tuple with the VerifySslCertificates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifySslCertificates

`func (o *TestAgentResponse) SetVerifySslCertificates(v bool)`

SetVerifySslCertificates sets VerifySslCertificates field to given value.

### HasVerifySslCertificates

`func (o *TestAgentResponse) HasVerifySslCertificates() bool`

HasVerifySslCertificates returns a boolean if a field has been set.


### GetPrefix

`func (o *TestAgentResponse) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *TestAgentResponse) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *TestAgentResponse) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *TestAgentResponse) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetSourceIpAddress

`func (o *TestAgentResponse) GetSourceIpAddress() string`

GetSourceIpAddress returns the SourceIpAddress field if non-nil, zero value otherwise.

### GetSourceIpAddressOk

`func (o *TestAgentResponse) GetSourceIpAddressOk() (*string, bool)`

GetSourceIpAddressOk returns a tuple with the SourceIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIpAddress

`func (o *TestAgentResponse) SetSourceIpAddress(v string)`

SetSourceIpAddress sets SourceIpAddress field to given value.

### HasSourceIpAddress

`func (o *TestAgentResponse) HasSourceIpAddress() bool`

HasSourceIpAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


