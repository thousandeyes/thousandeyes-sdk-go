# AgentSearchFilters

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **[]string** | Returns only agents that are an exact match of the provided identifiers. | [optional] 
**AgentName** | Pointer to **[]string** | Returns only agents with the given name.  This is an exact match only.  | [optional] 
**ComputerName** | Pointer to **[]string** | Returns only agents with the given computer name. This is an exact match only.  | [optional] 
**Username** | Pointer to **[]string** | Returns only agents that have at least one user with a name. starting with the provided string. This is a case-insensitive prefix match.  | [optional] 
**UserPrincipalName** | Pointer to **[]string** | Returns only agents that have at least one user principal name, starting with one of the provided strings. This is a case-insensitive prefix match. User principle name is the user login name in an Internet-style format, typically used in Active Directory environments.  | [optional] 
**Platform** | Pointer to [**[]Platform**](Platform.md) | Filter on the platform on which the agent is running.  | [optional] 
**OsVersion** | Pointer to **[]string** | Case-insensitive prefix filter on the OS version. | [optional] 
**NicModel** | Pointer to **[]string** | Returns only agents whose NIC model is an exact, case-sensitive match for one of the provided values. | [optional] 
**NicDriverVersion** | Pointer to **[]string** | Returns only agents whose NIC driver version is an exact, case-sensitive match for one of the provided values. | [optional] 
**SerialNumber** | Pointer to **[]string** | Case-insensitive prefix filter on the serial number. | [optional] 
**LocationCountryISO** | Pointer to **[]string** | Filter using the ISO country code of the location.  | [optional] 
**LocationSubdivision1Code** | Pointer to **[]string** | Filter using the code for the first level administrative division within  the country. In US/Canada this is the State, in UK it&#39;s the country e.g. &#x60;ENG&#x60;  | [optional] 
**LocationCity** | Pointer to **[]string** | This is a prefix match on the city name field. The endpoint expects this to contain the  name of the city in English. e.g. &#39;Paris&#39; or &#39;&#39;  | [optional] 
**LicenseType** | Pointer to [**[]AgentLicenseType**](AgentLicenseType.md) | Filter on the agent&#39;s license type  | [optional] 
**AnyConnectDeviceId** | Pointer to **[]string** | IDs of devices that has the Cisco Secure Client deployed with the Internet Security module. Returns only agents that have at least one matching &#x60;anyConnectDeviceId&#x60;.  | [optional] 

## Methods

### NewAgentSearchFilters

`func NewAgentSearchFilters() *AgentSearchFilters`

NewAgentSearchFilters instantiates a new AgentSearchFilters object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentSearchFiltersWithDefaults

`func NewAgentSearchFiltersWithDefaults() *AgentSearchFilters`

NewAgentSearchFiltersWithDefaults instantiates a new AgentSearchFilters object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AgentSearchFilters) GetId() []string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AgentSearchFilters) GetIdOk() ([]string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AgentSearchFilters) SetId(v []string)`

SetId sets Id field to given value.

### HasId

`func (o *AgentSearchFilters) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAgentName

`func (o *AgentSearchFilters) GetAgentName() []string`

GetAgentName returns the AgentName field if non-nil, zero value otherwise.

### GetAgentNameOk

`func (o *AgentSearchFilters) GetAgentNameOk() ([]string, bool)`

GetAgentNameOk returns a tuple with the AgentName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentName

`func (o *AgentSearchFilters) SetAgentName(v []string)`

SetAgentName sets AgentName field to given value.

### HasAgentName

`func (o *AgentSearchFilters) HasAgentName() bool`

HasAgentName returns a boolean if a field has been set.


### GetComputerName

`func (o *AgentSearchFilters) GetComputerName() []string`

GetComputerName returns the ComputerName field if non-nil, zero value otherwise.

### GetComputerNameOk

`func (o *AgentSearchFilters) GetComputerNameOk() ([]string, bool)`

GetComputerNameOk returns a tuple with the ComputerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputerName

`func (o *AgentSearchFilters) SetComputerName(v []string)`

SetComputerName sets ComputerName field to given value.

### HasComputerName

`func (o *AgentSearchFilters) HasComputerName() bool`

HasComputerName returns a boolean if a field has been set.


### GetUsername

`func (o *AgentSearchFilters) GetUsername() []string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *AgentSearchFilters) GetUsernameOk() ([]string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *AgentSearchFilters) SetUsername(v []string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *AgentSearchFilters) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetUserPrincipalName

`func (o *AgentSearchFilters) GetUserPrincipalName() []string`

GetUserPrincipalName returns the UserPrincipalName field if non-nil, zero value otherwise.

### GetUserPrincipalNameOk

`func (o *AgentSearchFilters) GetUserPrincipalNameOk() ([]string, bool)`

GetUserPrincipalNameOk returns a tuple with the UserPrincipalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserPrincipalName

`func (o *AgentSearchFilters) SetUserPrincipalName(v []string)`

SetUserPrincipalName sets UserPrincipalName field to given value.

### HasUserPrincipalName

`func (o *AgentSearchFilters) HasUserPrincipalName() bool`

HasUserPrincipalName returns a boolean if a field has been set.


### GetPlatform

`func (o *AgentSearchFilters) GetPlatform() []Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *AgentSearchFilters) GetPlatformOk() ([]Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *AgentSearchFilters) SetPlatform(v []Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *AgentSearchFilters) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetOsVersion

`func (o *AgentSearchFilters) GetOsVersion() []string`

GetOsVersion returns the OsVersion field if non-nil, zero value otherwise.

### GetOsVersionOk

`func (o *AgentSearchFilters) GetOsVersionOk() ([]string, bool)`

GetOsVersionOk returns a tuple with the OsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsVersion

`func (o *AgentSearchFilters) SetOsVersion(v []string)`

SetOsVersion sets OsVersion field to given value.

### HasOsVersion

`func (o *AgentSearchFilters) HasOsVersion() bool`

HasOsVersion returns a boolean if a field has been set.


### GetNicModel

`func (o *AgentSearchFilters) GetNicModel() []string`

GetNicModel returns the NicModel field if non-nil, zero value otherwise.

### GetNicModelOk

`func (o *AgentSearchFilters) GetNicModelOk() ([]string, bool)`

GetNicModelOk returns a tuple with the NicModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicModel

`func (o *AgentSearchFilters) SetNicModel(v []string)`

SetNicModel sets NicModel field to given value.

### HasNicModel

`func (o *AgentSearchFilters) HasNicModel() bool`

HasNicModel returns a boolean if a field has been set.


### GetNicDriverVersion

`func (o *AgentSearchFilters) GetNicDriverVersion() []string`

GetNicDriverVersion returns the NicDriverVersion field if non-nil, zero value otherwise.

### GetNicDriverVersionOk

`func (o *AgentSearchFilters) GetNicDriverVersionOk() ([]string, bool)`

GetNicDriverVersionOk returns a tuple with the NicDriverVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicDriverVersion

`func (o *AgentSearchFilters) SetNicDriverVersion(v []string)`

SetNicDriverVersion sets NicDriverVersion field to given value.

### HasNicDriverVersion

`func (o *AgentSearchFilters) HasNicDriverVersion() bool`

HasNicDriverVersion returns a boolean if a field has been set.


### GetSerialNumber

`func (o *AgentSearchFilters) GetSerialNumber() []string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *AgentSearchFilters) GetSerialNumberOk() ([]string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *AgentSearchFilters) SetSerialNumber(v []string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *AgentSearchFilters) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.


### GetLocationCountryISO

`func (o *AgentSearchFilters) GetLocationCountryISO() []string`

GetLocationCountryISO returns the LocationCountryISO field if non-nil, zero value otherwise.

### GetLocationCountryISOOk

`func (o *AgentSearchFilters) GetLocationCountryISOOk() ([]string, bool)`

GetLocationCountryISOOk returns a tuple with the LocationCountryISO field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationCountryISO

`func (o *AgentSearchFilters) SetLocationCountryISO(v []string)`

SetLocationCountryISO sets LocationCountryISO field to given value.

### HasLocationCountryISO

`func (o *AgentSearchFilters) HasLocationCountryISO() bool`

HasLocationCountryISO returns a boolean if a field has been set.


### GetLocationSubdivision1Code

`func (o *AgentSearchFilters) GetLocationSubdivision1Code() []string`

GetLocationSubdivision1Code returns the LocationSubdivision1Code field if non-nil, zero value otherwise.

### GetLocationSubdivision1CodeOk

`func (o *AgentSearchFilters) GetLocationSubdivision1CodeOk() ([]string, bool)`

GetLocationSubdivision1CodeOk returns a tuple with the LocationSubdivision1Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationSubdivision1Code

`func (o *AgentSearchFilters) SetLocationSubdivision1Code(v []string)`

SetLocationSubdivision1Code sets LocationSubdivision1Code field to given value.

### HasLocationSubdivision1Code

`func (o *AgentSearchFilters) HasLocationSubdivision1Code() bool`

HasLocationSubdivision1Code returns a boolean if a field has been set.


### GetLocationCity

`func (o *AgentSearchFilters) GetLocationCity() []string`

GetLocationCity returns the LocationCity field if non-nil, zero value otherwise.

### GetLocationCityOk

`func (o *AgentSearchFilters) GetLocationCityOk() ([]string, bool)`

GetLocationCityOk returns a tuple with the LocationCity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocationCity

`func (o *AgentSearchFilters) SetLocationCity(v []string)`

SetLocationCity sets LocationCity field to given value.

### HasLocationCity

`func (o *AgentSearchFilters) HasLocationCity() bool`

HasLocationCity returns a boolean if a field has been set.


### GetLicenseType

`func (o *AgentSearchFilters) GetLicenseType() []AgentLicenseType`

GetLicenseType returns the LicenseType field if non-nil, zero value otherwise.

### GetLicenseTypeOk

`func (o *AgentSearchFilters) GetLicenseTypeOk() ([]AgentLicenseType, bool)`

GetLicenseTypeOk returns a tuple with the LicenseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseType

`func (o *AgentSearchFilters) SetLicenseType(v []AgentLicenseType)`

SetLicenseType sets LicenseType field to given value.

### HasLicenseType

`func (o *AgentSearchFilters) HasLicenseType() bool`

HasLicenseType returns a boolean if a field has been set.


### GetAnyConnectDeviceId

`func (o *AgentSearchFilters) GetAnyConnectDeviceId() []string`

GetAnyConnectDeviceId returns the AnyConnectDeviceId field if non-nil, zero value otherwise.

### GetAnyConnectDeviceIdOk

`func (o *AgentSearchFilters) GetAnyConnectDeviceIdOk() ([]string, bool)`

GetAnyConnectDeviceIdOk returns a tuple with the AnyConnectDeviceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnyConnectDeviceId

`func (o *AgentSearchFilters) SetAnyConnectDeviceId(v []string)`

SetAnyConnectDeviceId sets AnyConnectDeviceId field to given value.

### HasAnyConnectDeviceId

`func (o *AgentSearchFilters) HasAnyConnectDeviceId() bool`

HasAnyConnectDeviceId returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


