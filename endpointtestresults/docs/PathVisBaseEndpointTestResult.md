# PathVisBaseEndpointTestResult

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

## Methods

### NewPathVisBaseEndpointTestResult

`func NewPathVisBaseEndpointTestResult() *PathVisBaseEndpointTestResult`

NewPathVisBaseEndpointTestResult instantiates a new PathVisBaseEndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisBaseEndpointTestResultWithDefaults

`func NewPathVisBaseEndpointTestResultWithDefaults() *PathVisBaseEndpointTestResult`

NewPathVisBaseEndpointTestResultWithDefaults instantiates a new PathVisBaseEndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *PathVisBaseEndpointTestResult) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *PathVisBaseEndpointTestResult) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *PathVisBaseEndpointTestResult) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *PathVisBaseEndpointTestResult) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetTestId

`func (o *PathVisBaseEndpointTestResult) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *PathVisBaseEndpointTestResult) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *PathVisBaseEndpointTestResult) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *PathVisBaseEndpointTestResult) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *PathVisBaseEndpointTestResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *PathVisBaseEndpointTestResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *PathVisBaseEndpointTestResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *PathVisBaseEndpointTestResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetRoundId

`func (o *PathVisBaseEndpointTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *PathVisBaseEndpointTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *PathVisBaseEndpointTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *PathVisBaseEndpointTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetServerIp

`func (o *PathVisBaseEndpointTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *PathVisBaseEndpointTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *PathVisBaseEndpointTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *PathVisBaseEndpointTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *PathVisBaseEndpointTestResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *PathVisBaseEndpointTestResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *PathVisBaseEndpointTestResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *PathVisBaseEndpointTestResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *PathVisBaseEndpointTestResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *PathVisBaseEndpointTestResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *PathVisBaseEndpointTestResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *PathVisBaseEndpointTestResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetOriginalTargetProfile

`func (o *PathVisBaseEndpointTestResult) GetOriginalTargetProfile() TargetProfile`

GetOriginalTargetProfile returns the OriginalTargetProfile field if non-nil, zero value otherwise.

### GetOriginalTargetProfileOk

`func (o *PathVisBaseEndpointTestResult) GetOriginalTargetProfileOk() (*TargetProfile, bool)`

GetOriginalTargetProfileOk returns a tuple with the OriginalTargetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTargetProfile

`func (o *PathVisBaseEndpointTestResult) SetOriginalTargetProfile(v TargetProfile)`

SetOriginalTargetProfile sets OriginalTargetProfile field to given value.

### HasOriginalTargetProfile

`func (o *PathVisBaseEndpointTestResult) HasOriginalTargetProfile() bool`

HasOriginalTargetProfile returns a boolean if a field has been set.


### GetUserProfile

`func (o *PathVisBaseEndpointTestResult) GetUserProfile() UserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *PathVisBaseEndpointTestResult) GetUserProfileOk() (*UserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *PathVisBaseEndpointTestResult) SetUserProfile(v UserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *PathVisBaseEndpointTestResult) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetVpnProfile

`func (o *PathVisBaseEndpointTestResult) GetVpnProfile() VpnProfile`

GetVpnProfile returns the VpnProfile field if non-nil, zero value otherwise.

### GetVpnProfileOk

`func (o *PathVisBaseEndpointTestResult) GetVpnProfileOk() (*VpnProfile, bool)`

GetVpnProfileOk returns a tuple with the VpnProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfile

`func (o *PathVisBaseEndpointTestResult) SetVpnProfile(v VpnProfile)`

SetVpnProfile sets VpnProfile field to given value.

### HasVpnProfile

`func (o *PathVisBaseEndpointTestResult) HasVpnProfile() bool`

HasVpnProfile returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *PathVisBaseEndpointTestResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *PathVisBaseEndpointTestResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *PathVisBaseEndpointTestResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *PathVisBaseEndpointTestResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *PathVisBaseEndpointTestResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *PathVisBaseEndpointTestResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *PathVisBaseEndpointTestResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *PathVisBaseEndpointTestResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *PathVisBaseEndpointTestResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *PathVisBaseEndpointTestResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *PathVisBaseEndpointTestResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *PathVisBaseEndpointTestResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.


### GetAsnDetails

`func (o *PathVisBaseEndpointTestResult) GetAsnDetails() AsnDetails`

GetAsnDetails returns the AsnDetails field if non-nil, zero value otherwise.

### GetAsnDetailsOk

`func (o *PathVisBaseEndpointTestResult) GetAsnDetailsOk() (*AsnDetails, bool)`

GetAsnDetailsOk returns a tuple with the AsnDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsnDetails

`func (o *PathVisBaseEndpointTestResult) SetAsnDetails(v AsnDetails)`

SetAsnDetails sets AsnDetails field to given value.

### HasAsnDetails

`func (o *PathVisBaseEndpointTestResult) HasAsnDetails() bool`

HasAsnDetails returns a boolean if a field has been set.


### GetServer

`func (o *PathVisBaseEndpointTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *PathVisBaseEndpointTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *PathVisBaseEndpointTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *PathVisBaseEndpointTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetSourceIp

`func (o *PathVisBaseEndpointTestResult) GetSourceIp() string`

GetSourceIp returns the SourceIp field if non-nil, zero value otherwise.

### GetSourceIpOk

`func (o *PathVisBaseEndpointTestResult) GetSourceIpOk() (*string, bool)`

GetSourceIpOk returns a tuple with the SourceIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceIp

`func (o *PathVisBaseEndpointTestResult) SetSourceIp(v string)`

SetSourceIp sets SourceIp field to given value.

### HasSourceIp

`func (o *PathVisBaseEndpointTestResult) HasSourceIp() bool`

HasSourceIp returns a boolean if a field has been set.


### GetSourcePrefix

`func (o *PathVisBaseEndpointTestResult) GetSourcePrefix() string`

GetSourcePrefix returns the SourcePrefix field if non-nil, zero value otherwise.

### GetSourcePrefixOk

`func (o *PathVisBaseEndpointTestResult) GetSourcePrefixOk() (*string, bool)`

GetSourcePrefixOk returns a tuple with the SourcePrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourcePrefix

`func (o *PathVisBaseEndpointTestResult) SetSourcePrefix(v string)`

SetSourcePrefix sets SourcePrefix field to given value.

### HasSourcePrefix

`func (o *PathVisBaseEndpointTestResult) HasSourcePrefix() bool`

HasSourcePrefix returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


