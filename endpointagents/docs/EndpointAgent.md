# EndpointAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**Aid** | Pointer to **string** |  | [optional] 
**Name** | Pointer to **string** | The name of the agent. | [optional] 
**ComputerName** | Pointer to **string** |  | [optional] [readonly] 
**FreeDiskSpaceNormalized** | Pointer to **NullableFloat64** | Free storage space as a normalized percentage (0-1). | [optional] [readonly] 
**OsVersion** | Pointer to **string** |  | [optional] [readonly] 
**Platform** | Pointer to [**Platform**](Platform.md) |  | [optional] 
**KernelVersion** | Pointer to **string** |  | [optional] [readonly] 
**Manufacturer** | Pointer to **string** |  | [optional] [readonly] 
**Model** | Pointer to **string** |  | [optional] [readonly] 
**NicDriverVersion** | Pointer to **NullableString** | Network interface card driver version. | [optional] [readonly] 
**NicModel** | Pointer to **NullableString** | Network interface card model. | [optional] [readonly] 
**SerialNumber** | Pointer to **string** |  | [optional] [readonly] 
**LastSeen** | Pointer to **time.Time** | The last time the agent checked-in. | [optional] [readonly] 
**Status** | Pointer to [**Status**](Status.md) |  | [optional] 
**Deleted** | Pointer to **bool** |  | [optional] [readonly] 
**DeletedAt** | Pointer to **time.Time** | Date and time when the agent was deleted. Omitted for active agents or when the deletion timestamp is unavailable.  | [optional] [readonly] 
**Version** | Pointer to **string** | Version of the agent software running. | [optional] [readonly] 
**TargetVersion** | Pointer to **string** | The latest available version of the agent. This field is populated only if expand includes &#x60;targetVersion&#x60;. | [optional] [readonly] 
**CreatedAt** | Pointer to **time.Time** |  | [optional] [readonly] 
**NumberOfClients** | Pointer to **int64** |  | [optional] [readonly] 
**PublicIP** | Pointer to **string** |  | [optional] [readonly] 
**Location** | Pointer to [**EndpointAgentLocation**](EndpointAgentLocation.md) |  | [optional] 
**Clients** | Pointer to [**[]EndpointClient**](EndpointClient.md) | List of clients (user accounts) that the agent works with. Not populated by default.  | [optional] [readonly] 
**TotalMemory** | Pointer to **string** |  | [optional] [readonly] 
**AgentType** | Pointer to **string** |  | [optional] [readonly] 
**VpnProfiles** | Pointer to [**[]EndpointVpnProfile**](EndpointVpnProfile.md) | List of VPN connections on the agent. Not populated by default.  | [optional] [readonly] 
**ExternalMetadata** | Pointer to [**[]ExternalMetadataItem**](ExternalMetadataItem.md) | List of external metadata assigned to the endpoint agent.  Visible only if the &#x60;expandAgent&#x3D;externalMetadata&#x60; query parameter is included.  | [optional] 
**AgentExplainabilityFailures** | Pointer to [**[]AgentExplainabilityFailure**](AgentExplainabilityFailure.md) | Current failures reported by the agent. An empty list means no current failures. | [optional] [readonly] 
**DeploymentInfo** | Pointer to [**[]DeploymentInfoItem**](DeploymentInfoItem.md) | Included when the agent has reported deployment metadata. | [optional] [readonly] 
**NetworkInterfaceProfiles** | Pointer to [**[]InterfaceProfile**](InterfaceProfile.md) | List of network interfaces on the agent. Not populated by default.  | [optional] [readonly] 
**AsnDetails** | Pointer to [**EndpointAsnDetails**](EndpointAsnDetails.md) |  | [optional] 
**LicenseType** | Pointer to [**AgentLicenseType**](AgentLicenseType.md) |  | [optional] 
**TcpDriverAvailable** | Pointer to **bool** | Status of TCP test support on the agent. | [optional] [readonly] 
**NpcapVersion** | Pointer to **string** | For Windows agents, the version of the NPCAP driver that the agent has loaded. | [optional] [readonly] 
**BatteryMetrics** | Pointer to [**BatteryMetrics**](BatteryMetrics.md) |  | [optional] 
**CellularProfile** | Pointer to [**CellularProfile**](CellularProfile.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewEndpointAgent

`func NewEndpointAgent() *EndpointAgent`

NewEndpointAgent instantiates a new EndpointAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentWithDefaults

`func NewEndpointAgentWithDefaults() *EndpointAgent`

NewEndpointAgentWithDefaults instantiates a new EndpointAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *EndpointAgent) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EndpointAgent) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EndpointAgent) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EndpointAgent) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAid

`func (o *EndpointAgent) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointAgent) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointAgent) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointAgent) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetName

`func (o *EndpointAgent) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EndpointAgent) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EndpointAgent) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EndpointAgent) HasName() bool`

HasName returns a boolean if a field has been set.


### GetComputerName

`func (o *EndpointAgent) GetComputerName() string`

GetComputerName returns the ComputerName field if non-nil, zero value otherwise.

### GetComputerNameOk

`func (o *EndpointAgent) GetComputerNameOk() (*string, bool)`

GetComputerNameOk returns a tuple with the ComputerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComputerName

`func (o *EndpointAgent) SetComputerName(v string)`

SetComputerName sets ComputerName field to given value.

### HasComputerName

`func (o *EndpointAgent) HasComputerName() bool`

HasComputerName returns a boolean if a field has been set.


### GetFreeDiskSpaceNormalized

`func (o *EndpointAgent) GetFreeDiskSpaceNormalized() float64`

GetFreeDiskSpaceNormalized returns the FreeDiskSpaceNormalized field if non-nil, zero value otherwise.

### GetFreeDiskSpaceNormalizedOk

`func (o *EndpointAgent) GetFreeDiskSpaceNormalizedOk() (*float64, bool)`

GetFreeDiskSpaceNormalizedOk returns a tuple with the FreeDiskSpaceNormalized field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFreeDiskSpaceNormalized

`func (o *EndpointAgent) SetFreeDiskSpaceNormalized(v float64)`

SetFreeDiskSpaceNormalized sets FreeDiskSpaceNormalized field to given value.

### HasFreeDiskSpaceNormalized

`func (o *EndpointAgent) HasFreeDiskSpaceNormalized() bool`

HasFreeDiskSpaceNormalized returns a boolean if a field has been set.

### SetFreeDiskSpaceNormalizedNil

`func (o *EndpointAgent) SetFreeDiskSpaceNormalizedNil()`

SetFreeDiskSpaceNormalizedNil sets the value for FreeDiskSpaceNormalized to be an explicit nil

### UnsetFreeDiskSpaceNormalized

`func (o *EndpointAgent) UnsetFreeDiskSpaceNormalized()`

UnsetFreeDiskSpaceNormalized ensures that no value is present for FreeDiskSpaceNormalized, not even an explicit nil

### GetOsVersion

`func (o *EndpointAgent) GetOsVersion() string`

GetOsVersion returns the OsVersion field if non-nil, zero value otherwise.

### GetOsVersionOk

`func (o *EndpointAgent) GetOsVersionOk() (*string, bool)`

GetOsVersionOk returns a tuple with the OsVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOsVersion

`func (o *EndpointAgent) SetOsVersion(v string)`

SetOsVersion sets OsVersion field to given value.

### HasOsVersion

`func (o *EndpointAgent) HasOsVersion() bool`

HasOsVersion returns a boolean if a field has been set.


### GetPlatform

`func (o *EndpointAgent) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *EndpointAgent) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *EndpointAgent) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *EndpointAgent) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetKernelVersion

`func (o *EndpointAgent) GetKernelVersion() string`

GetKernelVersion returns the KernelVersion field if non-nil, zero value otherwise.

### GetKernelVersionOk

`func (o *EndpointAgent) GetKernelVersionOk() (*string, bool)`

GetKernelVersionOk returns a tuple with the KernelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKernelVersion

`func (o *EndpointAgent) SetKernelVersion(v string)`

SetKernelVersion sets KernelVersion field to given value.

### HasKernelVersion

`func (o *EndpointAgent) HasKernelVersion() bool`

HasKernelVersion returns a boolean if a field has been set.


### GetManufacturer

`func (o *EndpointAgent) GetManufacturer() string`

GetManufacturer returns the Manufacturer field if non-nil, zero value otherwise.

### GetManufacturerOk

`func (o *EndpointAgent) GetManufacturerOk() (*string, bool)`

GetManufacturerOk returns a tuple with the Manufacturer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetManufacturer

`func (o *EndpointAgent) SetManufacturer(v string)`

SetManufacturer sets Manufacturer field to given value.

### HasManufacturer

`func (o *EndpointAgent) HasManufacturer() bool`

HasManufacturer returns a boolean if a field has been set.


### GetModel

`func (o *EndpointAgent) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *EndpointAgent) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *EndpointAgent) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *EndpointAgent) HasModel() bool`

HasModel returns a boolean if a field has been set.


### GetNicDriverVersion

`func (o *EndpointAgent) GetNicDriverVersion() string`

GetNicDriverVersion returns the NicDriverVersion field if non-nil, zero value otherwise.

### GetNicDriverVersionOk

`func (o *EndpointAgent) GetNicDriverVersionOk() (*string, bool)`

GetNicDriverVersionOk returns a tuple with the NicDriverVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicDriverVersion

`func (o *EndpointAgent) SetNicDriverVersion(v string)`

SetNicDriverVersion sets NicDriverVersion field to given value.

### HasNicDriverVersion

`func (o *EndpointAgent) HasNicDriverVersion() bool`

HasNicDriverVersion returns a boolean if a field has been set.

### SetNicDriverVersionNil

`func (o *EndpointAgent) SetNicDriverVersionNil()`

SetNicDriverVersionNil sets the value for NicDriverVersion to be an explicit nil

### UnsetNicDriverVersion

`func (o *EndpointAgent) UnsetNicDriverVersion()`

UnsetNicDriverVersion ensures that no value is present for NicDriverVersion, not even an explicit nil

### GetNicModel

`func (o *EndpointAgent) GetNicModel() string`

GetNicModel returns the NicModel field if non-nil, zero value otherwise.

### GetNicModelOk

`func (o *EndpointAgent) GetNicModelOk() (*string, bool)`

GetNicModelOk returns a tuple with the NicModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicModel

`func (o *EndpointAgent) SetNicModel(v string)`

SetNicModel sets NicModel field to given value.

### HasNicModel

`func (o *EndpointAgent) HasNicModel() bool`

HasNicModel returns a boolean if a field has been set.

### SetNicModelNil

`func (o *EndpointAgent) SetNicModelNil()`

SetNicModelNil sets the value for NicModel to be an explicit nil

### UnsetNicModel

`func (o *EndpointAgent) UnsetNicModel()`

UnsetNicModel ensures that no value is present for NicModel, not even an explicit nil

### GetSerialNumber

`func (o *EndpointAgent) GetSerialNumber() string`

GetSerialNumber returns the SerialNumber field if non-nil, zero value otherwise.

### GetSerialNumberOk

`func (o *EndpointAgent) GetSerialNumberOk() (*string, bool)`

GetSerialNumberOk returns a tuple with the SerialNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSerialNumber

`func (o *EndpointAgent) SetSerialNumber(v string)`

SetSerialNumber sets SerialNumber field to given value.

### HasSerialNumber

`func (o *EndpointAgent) HasSerialNumber() bool`

HasSerialNumber returns a boolean if a field has been set.


### GetLastSeen

`func (o *EndpointAgent) GetLastSeen() time.Time`

GetLastSeen returns the LastSeen field if non-nil, zero value otherwise.

### GetLastSeenOk

`func (o *EndpointAgent) GetLastSeenOk() (*time.Time, bool)`

GetLastSeenOk returns a tuple with the LastSeen field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastSeen

`func (o *EndpointAgent) SetLastSeen(v time.Time)`

SetLastSeen sets LastSeen field to given value.

### HasLastSeen

`func (o *EndpointAgent) HasLastSeen() bool`

HasLastSeen returns a boolean if a field has been set.


### GetStatus

`func (o *EndpointAgent) GetStatus() Status`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EndpointAgent) GetStatusOk() (*Status, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EndpointAgent) SetStatus(v Status)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *EndpointAgent) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetDeleted

`func (o *EndpointAgent) GetDeleted() bool`

GetDeleted returns the Deleted field if non-nil, zero value otherwise.

### GetDeletedOk

`func (o *EndpointAgent) GetDeletedOk() (*bool, bool)`

GetDeletedOk returns a tuple with the Deleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeleted

`func (o *EndpointAgent) SetDeleted(v bool)`

SetDeleted sets Deleted field to given value.

### HasDeleted

`func (o *EndpointAgent) HasDeleted() bool`

HasDeleted returns a boolean if a field has been set.


### GetDeletedAt

`func (o *EndpointAgent) GetDeletedAt() time.Time`

GetDeletedAt returns the DeletedAt field if non-nil, zero value otherwise.

### GetDeletedAtOk

`func (o *EndpointAgent) GetDeletedAtOk() (*time.Time, bool)`

GetDeletedAtOk returns a tuple with the DeletedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletedAt

`func (o *EndpointAgent) SetDeletedAt(v time.Time)`

SetDeletedAt sets DeletedAt field to given value.

### HasDeletedAt

`func (o *EndpointAgent) HasDeletedAt() bool`

HasDeletedAt returns a boolean if a field has been set.


### GetVersion

`func (o *EndpointAgent) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *EndpointAgent) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *EndpointAgent) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *EndpointAgent) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


### GetTargetVersion

`func (o *EndpointAgent) GetTargetVersion() string`

GetTargetVersion returns the TargetVersion field if non-nil, zero value otherwise.

### GetTargetVersionOk

`func (o *EndpointAgent) GetTargetVersionOk() (*string, bool)`

GetTargetVersionOk returns a tuple with the TargetVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTargetVersion

`func (o *EndpointAgent) SetTargetVersion(v string)`

SetTargetVersion sets TargetVersion field to given value.

### HasTargetVersion

`func (o *EndpointAgent) HasTargetVersion() bool`

HasTargetVersion returns a boolean if a field has been set.


### GetCreatedAt

`func (o *EndpointAgent) GetCreatedAt() time.Time`

GetCreatedAt returns the CreatedAt field if non-nil, zero value otherwise.

### GetCreatedAtOk

`func (o *EndpointAgent) GetCreatedAtOk() (*time.Time, bool)`

GetCreatedAtOk returns a tuple with the CreatedAt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedAt

`func (o *EndpointAgent) SetCreatedAt(v time.Time)`

SetCreatedAt sets CreatedAt field to given value.

### HasCreatedAt

`func (o *EndpointAgent) HasCreatedAt() bool`

HasCreatedAt returns a boolean if a field has been set.


### GetNumberOfClients

`func (o *EndpointAgent) GetNumberOfClients() int64`

GetNumberOfClients returns the NumberOfClients field if non-nil, zero value otherwise.

### GetNumberOfClientsOk

`func (o *EndpointAgent) GetNumberOfClientsOk() (*int64, bool)`

GetNumberOfClientsOk returns a tuple with the NumberOfClients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfClients

`func (o *EndpointAgent) SetNumberOfClients(v int64)`

SetNumberOfClients sets NumberOfClients field to given value.

### HasNumberOfClients

`func (o *EndpointAgent) HasNumberOfClients() bool`

HasNumberOfClients returns a boolean if a field has been set.


### GetPublicIP

`func (o *EndpointAgent) GetPublicIP() string`

GetPublicIP returns the PublicIP field if non-nil, zero value otherwise.

### GetPublicIPOk

`func (o *EndpointAgent) GetPublicIPOk() (*string, bool)`

GetPublicIPOk returns a tuple with the PublicIP field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIP

`func (o *EndpointAgent) SetPublicIP(v string)`

SetPublicIP sets PublicIP field to given value.

### HasPublicIP

`func (o *EndpointAgent) HasPublicIP() bool`

HasPublicIP returns a boolean if a field has been set.


### GetLocation

`func (o *EndpointAgent) GetLocation() EndpointAgentLocation`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *EndpointAgent) GetLocationOk() (*EndpointAgentLocation, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *EndpointAgent) SetLocation(v EndpointAgentLocation)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *EndpointAgent) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetClients

`func (o *EndpointAgent) GetClients() []EndpointClient`

GetClients returns the Clients field if non-nil, zero value otherwise.

### GetClientsOk

`func (o *EndpointAgent) GetClientsOk() ([]EndpointClient, bool)`

GetClientsOk returns a tuple with the Clients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClients

`func (o *EndpointAgent) SetClients(v []EndpointClient)`

SetClients sets Clients field to given value.

### HasClients

`func (o *EndpointAgent) HasClients() bool`

HasClients returns a boolean if a field has been set.


### GetTotalMemory

`func (o *EndpointAgent) GetTotalMemory() string`

GetTotalMemory returns the TotalMemory field if non-nil, zero value otherwise.

### GetTotalMemoryOk

`func (o *EndpointAgent) GetTotalMemoryOk() (*string, bool)`

GetTotalMemoryOk returns a tuple with the TotalMemory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalMemory

`func (o *EndpointAgent) SetTotalMemory(v string)`

SetTotalMemory sets TotalMemory field to given value.

### HasTotalMemory

`func (o *EndpointAgent) HasTotalMemory() bool`

HasTotalMemory returns a boolean if a field has been set.


### GetAgentType

`func (o *EndpointAgent) GetAgentType() string`

GetAgentType returns the AgentType field if non-nil, zero value otherwise.

### GetAgentTypeOk

`func (o *EndpointAgent) GetAgentTypeOk() (*string, bool)`

GetAgentTypeOk returns a tuple with the AgentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentType

`func (o *EndpointAgent) SetAgentType(v string)`

SetAgentType sets AgentType field to given value.

### HasAgentType

`func (o *EndpointAgent) HasAgentType() bool`

HasAgentType returns a boolean if a field has been set.


### GetVpnProfiles

`func (o *EndpointAgent) GetVpnProfiles() []EndpointVpnProfile`

GetVpnProfiles returns the VpnProfiles field if non-nil, zero value otherwise.

### GetVpnProfilesOk

`func (o *EndpointAgent) GetVpnProfilesOk() ([]EndpointVpnProfile, bool)`

GetVpnProfilesOk returns a tuple with the VpnProfiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfiles

`func (o *EndpointAgent) SetVpnProfiles(v []EndpointVpnProfile)`

SetVpnProfiles sets VpnProfiles field to given value.

### HasVpnProfiles

`func (o *EndpointAgent) HasVpnProfiles() bool`

HasVpnProfiles returns a boolean if a field has been set.


### GetExternalMetadata

`func (o *EndpointAgent) GetExternalMetadata() []ExternalMetadataItem`

GetExternalMetadata returns the ExternalMetadata field if non-nil, zero value otherwise.

### GetExternalMetadataOk

`func (o *EndpointAgent) GetExternalMetadataOk() ([]ExternalMetadataItem, bool)`

GetExternalMetadataOk returns a tuple with the ExternalMetadata field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalMetadata

`func (o *EndpointAgent) SetExternalMetadata(v []ExternalMetadataItem)`

SetExternalMetadata sets ExternalMetadata field to given value.

### HasExternalMetadata

`func (o *EndpointAgent) HasExternalMetadata() bool`

HasExternalMetadata returns a boolean if a field has been set.


### GetAgentExplainabilityFailures

`func (o *EndpointAgent) GetAgentExplainabilityFailures() []AgentExplainabilityFailure`

GetAgentExplainabilityFailures returns the AgentExplainabilityFailures field if non-nil, zero value otherwise.

### GetAgentExplainabilityFailuresOk

`func (o *EndpointAgent) GetAgentExplainabilityFailuresOk() ([]AgentExplainabilityFailure, bool)`

GetAgentExplainabilityFailuresOk returns a tuple with the AgentExplainabilityFailures field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentExplainabilityFailures

`func (o *EndpointAgent) SetAgentExplainabilityFailures(v []AgentExplainabilityFailure)`

SetAgentExplainabilityFailures sets AgentExplainabilityFailures field to given value.

### HasAgentExplainabilityFailures

`func (o *EndpointAgent) HasAgentExplainabilityFailures() bool`

HasAgentExplainabilityFailures returns a boolean if a field has been set.


### GetDeploymentInfo

`func (o *EndpointAgent) GetDeploymentInfo() []DeploymentInfoItem`

GetDeploymentInfo returns the DeploymentInfo field if non-nil, zero value otherwise.

### GetDeploymentInfoOk

`func (o *EndpointAgent) GetDeploymentInfoOk() ([]DeploymentInfoItem, bool)`

GetDeploymentInfoOk returns a tuple with the DeploymentInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeploymentInfo

`func (o *EndpointAgent) SetDeploymentInfo(v []DeploymentInfoItem)`

SetDeploymentInfo sets DeploymentInfo field to given value.

### HasDeploymentInfo

`func (o *EndpointAgent) HasDeploymentInfo() bool`

HasDeploymentInfo returns a boolean if a field has been set.


### GetNetworkInterfaceProfiles

`func (o *EndpointAgent) GetNetworkInterfaceProfiles() []InterfaceProfile`

GetNetworkInterfaceProfiles returns the NetworkInterfaceProfiles field if non-nil, zero value otherwise.

### GetNetworkInterfaceProfilesOk

`func (o *EndpointAgent) GetNetworkInterfaceProfilesOk() ([]InterfaceProfile, bool)`

GetNetworkInterfaceProfilesOk returns a tuple with the NetworkInterfaceProfiles field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkInterfaceProfiles

`func (o *EndpointAgent) SetNetworkInterfaceProfiles(v []InterfaceProfile)`

SetNetworkInterfaceProfiles sets NetworkInterfaceProfiles field to given value.

### HasNetworkInterfaceProfiles

`func (o *EndpointAgent) HasNetworkInterfaceProfiles() bool`

HasNetworkInterfaceProfiles returns a boolean if a field has been set.


### GetAsnDetails

`func (o *EndpointAgent) GetAsnDetails() EndpointAsnDetails`

GetAsnDetails returns the AsnDetails field if non-nil, zero value otherwise.

### GetAsnDetailsOk

`func (o *EndpointAgent) GetAsnDetailsOk() (*EndpointAsnDetails, bool)`

GetAsnDetailsOk returns a tuple with the AsnDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsnDetails

`func (o *EndpointAgent) SetAsnDetails(v EndpointAsnDetails)`

SetAsnDetails sets AsnDetails field to given value.

### HasAsnDetails

`func (o *EndpointAgent) HasAsnDetails() bool`

HasAsnDetails returns a boolean if a field has been set.


### GetLicenseType

`func (o *EndpointAgent) GetLicenseType() AgentLicenseType`

GetLicenseType returns the LicenseType field if non-nil, zero value otherwise.

### GetLicenseTypeOk

`func (o *EndpointAgent) GetLicenseTypeOk() (*AgentLicenseType, bool)`

GetLicenseTypeOk returns a tuple with the LicenseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseType

`func (o *EndpointAgent) SetLicenseType(v AgentLicenseType)`

SetLicenseType sets LicenseType field to given value.

### HasLicenseType

`func (o *EndpointAgent) HasLicenseType() bool`

HasLicenseType returns a boolean if a field has been set.


### GetTcpDriverAvailable

`func (o *EndpointAgent) GetTcpDriverAvailable() bool`

GetTcpDriverAvailable returns the TcpDriverAvailable field if non-nil, zero value otherwise.

### GetTcpDriverAvailableOk

`func (o *EndpointAgent) GetTcpDriverAvailableOk() (*bool, bool)`

GetTcpDriverAvailableOk returns a tuple with the TcpDriverAvailable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpDriverAvailable

`func (o *EndpointAgent) SetTcpDriverAvailable(v bool)`

SetTcpDriverAvailable sets TcpDriverAvailable field to given value.

### HasTcpDriverAvailable

`func (o *EndpointAgent) HasTcpDriverAvailable() bool`

HasTcpDriverAvailable returns a boolean if a field has been set.


### GetNpcapVersion

`func (o *EndpointAgent) GetNpcapVersion() string`

GetNpcapVersion returns the NpcapVersion field if non-nil, zero value otherwise.

### GetNpcapVersionOk

`func (o *EndpointAgent) GetNpcapVersionOk() (*string, bool)`

GetNpcapVersionOk returns a tuple with the NpcapVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNpcapVersion

`func (o *EndpointAgent) SetNpcapVersion(v string)`

SetNpcapVersion sets NpcapVersion field to given value.

### HasNpcapVersion

`func (o *EndpointAgent) HasNpcapVersion() bool`

HasNpcapVersion returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *EndpointAgent) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *EndpointAgent) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *EndpointAgent) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *EndpointAgent) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *EndpointAgent) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *EndpointAgent) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *EndpointAgent) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *EndpointAgent) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetLinks

`func (o *EndpointAgent) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EndpointAgent) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EndpointAgent) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EndpointAgent) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


