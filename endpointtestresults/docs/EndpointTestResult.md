# EndpointTestResult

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

## Methods

### NewEndpointTestResult

`func NewEndpointTestResult() *EndpointTestResult`

NewEndpointTestResult instantiates a new EndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointTestResultWithDefaults

`func NewEndpointTestResultWithDefaults() *EndpointTestResult`

NewEndpointTestResultWithDefaults instantiates a new EndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EndpointTestResult) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointTestResult) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointTestResult) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointTestResult) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetTestId

`func (o *EndpointTestResult) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *EndpointTestResult) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *EndpointTestResult) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *EndpointTestResult) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *EndpointTestResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EndpointTestResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EndpointTestResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *EndpointTestResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetRoundId

`func (o *EndpointTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *EndpointTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *EndpointTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *EndpointTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetServerIp

`func (o *EndpointTestResult) GetServerIp() string`

GetServerIp returns the ServerIp field if non-nil, zero value otherwise.

### GetServerIpOk

`func (o *EndpointTestResult) GetServerIpOk() (*string, bool)`

GetServerIpOk returns a tuple with the ServerIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerIp

`func (o *EndpointTestResult) SetServerIp(v string)`

SetServerIp sets ServerIp field to given value.

### HasServerIp

`func (o *EndpointTestResult) HasServerIp() bool`

HasServerIp returns a boolean if a field has been set.


### GetNetworkProfile

`func (o *EndpointTestResult) GetNetworkProfile() NetworkProfile`

GetNetworkProfile returns the NetworkProfile field if non-nil, zero value otherwise.

### GetNetworkProfileOk

`func (o *EndpointTestResult) GetNetworkProfileOk() (*NetworkProfile, bool)`

GetNetworkProfileOk returns a tuple with the NetworkProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkProfile

`func (o *EndpointTestResult) SetNetworkProfile(v NetworkProfile)`

SetNetworkProfile sets NetworkProfile field to given value.

### HasNetworkProfile

`func (o *EndpointTestResult) HasNetworkProfile() bool`

HasNetworkProfile returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *EndpointTestResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *EndpointTestResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *EndpointTestResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *EndpointTestResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.


### GetOriginalTargetProfile

`func (o *EndpointTestResult) GetOriginalTargetProfile() TargetProfile`

GetOriginalTargetProfile returns the OriginalTargetProfile field if non-nil, zero value otherwise.

### GetOriginalTargetProfileOk

`func (o *EndpointTestResult) GetOriginalTargetProfileOk() (*TargetProfile, bool)`

GetOriginalTargetProfileOk returns a tuple with the OriginalTargetProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginalTargetProfile

`func (o *EndpointTestResult) SetOriginalTargetProfile(v TargetProfile)`

SetOriginalTargetProfile sets OriginalTargetProfile field to given value.

### HasOriginalTargetProfile

`func (o *EndpointTestResult) HasOriginalTargetProfile() bool`

HasOriginalTargetProfile returns a boolean if a field has been set.


### GetUserProfile

`func (o *EndpointTestResult) GetUserProfile() UserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *EndpointTestResult) GetUserProfileOk() (*UserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *EndpointTestResult) SetUserProfile(v UserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *EndpointTestResult) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetVpnProfile

`func (o *EndpointTestResult) GetVpnProfile() VpnProfile`

GetVpnProfile returns the VpnProfile field if non-nil, zero value otherwise.

### GetVpnProfileOk

`func (o *EndpointTestResult) GetVpnProfileOk() (*VpnProfile, bool)`

GetVpnProfileOk returns a tuple with the VpnProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVpnProfile

`func (o *EndpointTestResult) SetVpnProfile(v VpnProfile)`

SetVpnProfile sets VpnProfile field to given value.

### HasVpnProfile

`func (o *EndpointTestResult) HasVpnProfile() bool`

HasVpnProfile returns a boolean if a field has been set.


### GetBatteryMetrics

`func (o *EndpointTestResult) GetBatteryMetrics() BatteryMetrics`

GetBatteryMetrics returns the BatteryMetrics field if non-nil, zero value otherwise.

### GetBatteryMetricsOk

`func (o *EndpointTestResult) GetBatteryMetricsOk() (*BatteryMetrics, bool)`

GetBatteryMetricsOk returns a tuple with the BatteryMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryMetrics

`func (o *EndpointTestResult) SetBatteryMetrics(v BatteryMetrics)`

SetBatteryMetrics sets BatteryMetrics field to given value.

### HasBatteryMetrics

`func (o *EndpointTestResult) HasBatteryMetrics() bool`

HasBatteryMetrics returns a boolean if a field has been set.


### GetCellularProfile

`func (o *EndpointTestResult) GetCellularProfile() CellularProfile`

GetCellularProfile returns the CellularProfile field if non-nil, zero value otherwise.

### GetCellularProfileOk

`func (o *EndpointTestResult) GetCellularProfileOk() (*CellularProfile, bool)`

GetCellularProfileOk returns a tuple with the CellularProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCellularProfile

`func (o *EndpointTestResult) SetCellularProfile(v CellularProfile)`

SetCellularProfile sets CellularProfile field to given value.

### HasCellularProfile

`func (o *EndpointTestResult) HasCellularProfile() bool`

HasCellularProfile returns a boolean if a field has been set.


### GetPlatform

`func (o *EndpointTestResult) GetPlatform() Platform`

GetPlatform returns the Platform field if non-nil, zero value otherwise.

### GetPlatformOk

`func (o *EndpointTestResult) GetPlatformOk() (*Platform, bool)`

GetPlatformOk returns a tuple with the Platform field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatform

`func (o *EndpointTestResult) SetPlatform(v Platform)`

SetPlatform sets Platform field to given value.

### HasPlatform

`func (o *EndpointTestResult) HasPlatform() bool`

HasPlatform returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


