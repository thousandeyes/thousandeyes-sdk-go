# PathVisDynamicEndpointTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**TestId** | Pointer to **string** | Unique ID of endpoint test. | [optional] [readonly] 
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**ServerIp** | Pointer to **string** | IP address of target server. | [optional] [readonly] 
**NetworkProfile** | Pointer to [**NetworkProfile**](NetworkProfile.md) |  | [optional] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 
**OriginalTargetProfile** | Pointer to [**TargetProfile**](TargetProfile.md) |  | [optional] 
**UserProfile** | Pointer to [**UserProfile**](UserProfile.md) |  | [optional] 
**VpnProfile** | Pointer to [**VpnProfile**](VpnProfile.md) |  | [optional] 
**BatteryMetrics** | Pointer to [**BatteryMetrics**](BatteryMetrics.md) |  | [optional] 
**CellularProfile** | Pointer to [**CellularProfile**](CellularProfile.md) |  | [optional] 
**Platform** | Pointer to [**Platform**](Platform.md) |  | [optional] 
**AsnDetails** | Pointer to [**AsnDetails**](AsnDetails.md) |  | [optional] 
**Server** | Pointer to **string** | Target server, including port. | [optional] [readonly] 
**SourceIp** | Pointer to **string** | IP address of source endpoint agent. | [optional] [readonly] 
**SourcePrefix** | Pointer to **string** | IP prefix of source endpoint agent. | [optional] [readonly] 
**Application** | Pointer to **string** | Which supported application to monitor, can be one of &#x60;webex&#x60;, &#x60;zoom&#x60;, &#x60;microsoft-teams&#x60;. | [optional] 
**Protocol** | Pointer to [**EndpointTestResultProtocol**](EndpointTestResultProtocol.md) |  | [optional] [default to "unknown"]
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**UdpProbeMode** | Pointer to [**UdpProbeModeResponse**](UdpProbeModeResponse.md) |  | [optional] [default to "unknown"]
**Webex** | Pointer to [**DynamicEndpointTestWebex**](DynamicEndpointTestWebex.md) |  | [optional] 
**Location** | Pointer to **string** | Geographic location of the path visualization. | [optional] [readonly] 
**PathTraces** | Pointer to [**[]EndpointPathTrace**](EndpointPathTrace.md) | Shows an iteration of path trace, with each iteration specified by a pathId. | [optional] 

## Methods

### NewPathVisDynamicEndpointTestResult

`func NewPathVisDynamicEndpointTestResult() *PathVisDynamicEndpointTestResult`

NewPathVisDynamicEndpointTestResult instantiates a new PathVisDynamicEndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisDynamicEndpointTestResultWithDefaults

`func NewPathVisDynamicEndpointTestResultWithDefaults() *PathVisDynamicEndpointTestResult`

NewPathVisDynamicEndpointTestResultWithDefaults instantiates a new PathVisDynamicEndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *PathVisDynamicEndpointTestResult) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *PathVisDynamicEndpointTestResult) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *PathVisDynamicEndpointTestResult) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *PathVisDynamicEndpointTestResult) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetTestId

`func (o *PathVisDynamicEndpointTestResult) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *PathVisDynamicEndpointTestResult) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *PathVisDynamicEndpointTestResult) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *PathVisDynamicEndpointTestResult) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *PathVisDynamicEndpointTestResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *PathVisDynamicEndpointTestResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *PathVisDynamicEndpointTestResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *PathVisDynamicEndpointTestResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetRoundId

`func (o *PathVisDynamicEndpointTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *PathVisDynamicEndpointTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *PathVisDynamicEndpointTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *PathVisDynamicEndpointTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetServerIp

`func (o *PathVisDynamicEndpointTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *PathVisDynamicEndpointTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *PathVisDynamicEndpointTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *PathVisDynamicEndpointTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *PathVisDynamicEndpointTestResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *PathVisDynamicEndpointTestResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *PathVisDynamicEndpointTestResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *PathVisDynamicEndpointTestResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *PathVisDynamicEndpointTestResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *PathVisDynamicEndpointTestResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *PathVisDynamicEndpointTestResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *PathVisDynamicEndpointTestResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetOriginalTargetProfile

`func (o *PathVisDynamicEndpointTestResult) GetOriginalTargetProfile() TargetProfile`

GetOriginalTargetProfile returns the OriginalTargetProfile field if non-nil, zero value otherwise.

### GetOriginalTargetProfileOk

`func (o *PathVisDynamicEndpointTestResult) GetOriginalTargetProfileOk() (*TargetProfile, bool)`

GetOriginalTargetProfileOk returns a tuple with the OriginalTargetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTargetProfile

`func (o *PathVisDynamicEndpointTestResult) SetOriginalTargetProfile(v TargetProfile)`

SetOriginalTargetProfile sets OriginalTargetProfile field to given value.

### HasOriginalTargetProfile

`func (o *PathVisDynamicEndpointTestResult) HasOriginalTargetProfile() bool`

HasOriginalTargetProfile returns a boolean if a field has been set.


### GetUserProfile

`func (o *PathVisDynamicEndpointTestResult) GetUserProfile() UserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *PathVisDynamicEndpointTestResult) GetUserProfileOk() (*UserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *PathVisDynamicEndpointTestResult) SetUserProfile(v UserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *PathVisDynamicEndpointTestResult) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetVpnProfile

`func (o *PathVisDynamicEndpointTestResult) GetVpnProfile() VpnProfile`

GetVpnProfile returns the VpnProfile field if non-nil, zero value otherwise.

### GetVpnProfileOk

`func (o *PathVisDynamicEndpointTestResult) GetVpnProfileOk() (*VpnProfile, bool)`

GetVpnProfileOk returns a tuple with the VpnProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfile

`func (o *PathVisDynamicEndpointTestResult) SetVpnProfile(v VpnProfile)`

SetVpnProfile sets VpnProfile field to given value.

### HasVpnProfile

`func (o *PathVisDynamicEndpointTestResult) HasVpnProfile() bool`

HasVpnProfile returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *PathVisDynamicEndpointTestResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *PathVisDynamicEndpointTestResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *PathVisDynamicEndpointTestResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *PathVisDynamicEndpointTestResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *PathVisDynamicEndpointTestResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *PathVisDynamicEndpointTestResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *PathVisDynamicEndpointTestResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *PathVisDynamicEndpointTestResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *PathVisDynamicEndpointTestResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PathVisDynamicEndpointTestResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PathVisDynamicEndpointTestResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *PathVisDynamicEndpointTestResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetAsnDetails

`func (o *PathVisDynamicEndpointTestResult) GetAsnDetails() AsnDetails`

GetAsnDetails returns the AsnDetails field if non-nil, zero value otherwise.

### GetAsnDetailsOk

`func (o *PathVisDynamicEndpointTestResult) GetAsnDetailsOk() (*AsnDetails, bool)`

GetAsnDetailsOk returns a tuple with the AsnDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsnDetails

`func (o *PathVisDynamicEndpointTestResult) SetAsnDetails(v AsnDetails)`

SetAsnDetails sets AsnDetails field to given value.

### HasAsnDetails

`func (o *PathVisDynamicEndpointTestResult) HasAsnDetails() bool`

HasAsnDetails returns a boolean if a field has been set.


### GetServer

`func (o *PathVisDynamicEndpointTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *PathVisDynamicEndpointTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *PathVisDynamicEndpointTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *PathVisDynamicEndpointTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetSourceIp

`func (o *PathVisDynamicEndpointTestResult) GetSourceIp() string`

GetSourceIp returns the SourceIp field if non-nil, zero value otherwise.

### GetSourceIpOk

`func (o *PathVisDynamicEndpointTestResult) GetSourceIpOk() (*string, bool)`

GetSourceIpOk returns a tuple with the SourceIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIp

`func (o *PathVisDynamicEndpointTestResult) SetSourceIp(v string)`

SetSourceIp sets SourceIp field to given value.

### HasSourceIp

`func (o *PathVisDynamicEndpointTestResult) HasSourceIp() bool`

HasSourceIp returns a boolean if a field has been set.


### GetSourcePrefix

`func (o *PathVisDynamicEndpointTestResult) GetSourcePrefix() string`

GetSourcePrefix returns the SourcePrefix field if non-nil, zero value otherwise.

### GetSourcePrefixOk

`func (o *PathVisDynamicEndpointTestResult) GetSourcePrefixOk() (*string, bool)`

GetSourcePrefixOk returns a tuple with the SourcePrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePrefix

`func (o *PathVisDynamicEndpointTestResult) SetSourcePrefix(v string)`

SetSourcePrefix sets SourcePrefix field to given value.

### HasSourcePrefix

`func (o *PathVisDynamicEndpointTestResult) HasSourcePrefix() bool`

HasSourcePrefix returns a boolean if a field has been set.


### GetApplication

`func (o *PathVisDynamicEndpointTestResult) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *PathVisDynamicEndpointTestResult) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *PathVisDynamicEndpointTestResult) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *PathVisDynamicEndpointTestResult) HasApplication() bool`

HasApplication returns a boolean if a field has been set.


### GetProtocol

`func (o *PathVisDynamicEndpointTestResult) GetProtocol() EndpointTestResultProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *PathVisDynamicEndpointTestResult) GetProtocolOk() (*EndpointTestResultProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *PathVisDynamicEndpointTestResult) SetProtocol(v EndpointTestResultProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *PathVisDynamicEndpointTestResult) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *PathVisDynamicEndpointTestResult) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *PathVisDynamicEndpointTestResult) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *PathVisDynamicEndpointTestResult) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *PathVisDynamicEndpointTestResult) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetUdpProbeMode

`func (o *PathVisDynamicEndpointTestResult) GetUdpProbeMode() UdpProbeModeResponse`

GetUdpProbeMode returns the UdpProbeMode field if non-nil, zero value otherwise.

### GetUdpProbeModeOk

`func (o *PathVisDynamicEndpointTestResult) GetUdpProbeModeOk() (*UdpProbeModeResponse, bool)`

GetUdpProbeModeOk returns a tuple with the UdpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUdpProbeMode

`func (o *PathVisDynamicEndpointTestResult) SetUdpProbeMode(v UdpProbeModeResponse)`

SetUdpProbeMode sets UdpProbeMode field to given value.

### HasUdpProbeMode

`func (o *PathVisDynamicEndpointTestResult) HasUdpProbeMode() bool`

HasUdpProbeMode returns a boolean if a field has been set.


### GetWebex

`func (o *PathVisDynamicEndpointTestResult) GetWebex() DynamicEndpointTestWebex`

GetWebex returns the Webex field if non-nil, zero value otherwise.

### GetWebexOk

`func (o *PathVisDynamicEndpointTestResult) GetWebexOk() (*DynamicEndpointTestWebex, bool)`

GetWebexOk returns a tuple with the Webex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebex

`func (o *PathVisDynamicEndpointTestResult) SetWebex(v DynamicEndpointTestWebex)`

SetWebex sets Webex field to given value.

### HasWebex

`func (o *PathVisDynamicEndpointTestResult) HasWebex() bool`

HasWebex returns a boolean if a field has been set.


### GetLocation

`func (o *PathVisDynamicEndpointTestResult) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *PathVisDynamicEndpointTestResult) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *PathVisDynamicEndpointTestResult) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *PathVisDynamicEndpointTestResult) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetPathTraces

`func (o *PathVisDynamicEndpointTestResult) GetPathTraces() []EndpointPathTrace`

GetPathTraces returns the PathTraces field if non-nil, zero value otherwise.

### GetPathTracesOk

`func (o *PathVisDynamicEndpointTestResult) GetPathTracesOk() ([]EndpointPathTrace, bool)`

GetPathTracesOk returns a tuple with the PathTraces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathTraces

`func (o *PathVisDynamicEndpointTestResult) SetPathTraces(v []EndpointPathTrace)`

SetPathTraces sets PathTraces field to given value.

### HasPathTraces

`func (o *PathVisDynamicEndpointTestResult) HasPathTraces() bool`

HasPathTraces returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


