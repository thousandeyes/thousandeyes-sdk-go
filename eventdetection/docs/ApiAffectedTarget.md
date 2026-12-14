# ApiAffectedTarget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServerId** | Pointer to **string** | The ID of the target server. | [optional] [readonly] 
**Name** | Pointer to **string** | The target name as configured in the test settings. | [optional] [readonly] 
**Ip** | Pointer to **string** | The target server IP resolved by the agent. Depending on the failure type, the IP may not be present. For example, if the agent failed to resolve it or if the requests were routed through the proxy. | [optional] [readonly] 
**AffectedTestIds** | Pointer to **[]string** | An array of unique test IDs that contributed data points which generated the signal for the event. | [optional] 
**AffectedAgentIds** | Pointer to **[]string** | An array of unique agent IDs that contributed data points which generated the signal for the event. | [optional] 

## Methods

### NewApiAffectedTarget

`func NewApiAffectedTarget() *ApiAffectedTarget`

NewApiAffectedTarget instantiates a new ApiAffectedTarget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiAffectedTargetWithDefaults

`func NewApiAffectedTargetWithDefaults() *ApiAffectedTarget`

NewApiAffectedTargetWithDefaults instantiates a new ApiAffectedTarget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServerId

`func (o *ApiAffectedTarget) GetServerId() string`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *ApiAffectedTarget) GetServerIdOk() (*string, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *ApiAffectedTarget) SetServerId(v string)`

SetServerId sets ServerId field to given value.

### HasServerId

`func (o *ApiAffectedTarget) HasServerId() bool`

HasServerId returns a boolean if a field has been set.


### GetName

`func (o *ApiAffectedTarget) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiAffectedTarget) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiAffectedTarget) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiAffectedTarget) HasName() bool`

HasName returns a boolean if a field has been set.


### GetIp

`func (o *ApiAffectedTarget) GetIp() string`

GetIp returns the Ip field if non-nil, zero value otherwise.

### GetIpOk

`func (o *ApiAffectedTarget) GetIpOk() (*string, bool)`

GetIpOk returns a tuple with the Ip field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIp

`func (o *ApiAffectedTarget) SetIp(v string)`

SetIp sets Ip field to given value.

### HasIp

`func (o *ApiAffectedTarget) HasIp() bool`

HasIp returns a boolean if a field has been set.


### GetAffectedTestIds

`func (o *ApiAffectedTarget) GetAffectedTestIds() []string`

GetAffectedTestIds returns the AffectedTestIds field if non-nil, zero value otherwise.

### GetAffectedTestIdsOk

`func (o *ApiAffectedTarget) GetAffectedTestIdsOk() ([]string, bool)`

GetAffectedTestIdsOk returns a tuple with the AffectedTestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTestIds

`func (o *ApiAffectedTarget) SetAffectedTestIds(v []string)`

SetAffectedTestIds sets AffectedTestIds field to given value.

### HasAffectedTestIds

`func (o *ApiAffectedTarget) HasAffectedTestIds() bool`

HasAffectedTestIds returns a boolean if a field has been set.


### GetAffectedAgentIds

`func (o *ApiAffectedTarget) GetAffectedAgentIds() []string`

GetAffectedAgentIds returns the AffectedAgentIds field if non-nil, zero value otherwise.

### GetAffectedAgentIdsOk

`func (o *ApiAffectedTarget) GetAffectedAgentIdsOk() ([]string, bool)`

GetAffectedAgentIdsOk returns a tuple with the AffectedAgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedAgentIds

`func (o *ApiAffectedTarget) SetAffectedAgentIds(v []string)`

SetAffectedAgentIds sets AffectedAgentIds field to given value.

### HasAffectedAgentIds

`func (o *ApiAffectedTarget) HasAffectedAgentIds() bool`

HasAffectedAgentIds returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


