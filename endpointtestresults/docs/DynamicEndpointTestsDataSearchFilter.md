# DynamicEndpointTestsDataSearchFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | Pointer to **[]string** | Filter using the &#x60;agent-id&#x60;. | [optional] 
**UserPrincipalName** | Pointer to **[]string** | Filters results based on an array of &#x60;userPrincipalName&#x60; values. | [optional] 
**NicModel** | Pointer to **[]string** | Filters results to NIC models that exactly match one of the provided values. Matching is case-sensitive. | [optional] 
**NicDriverVersion** | Pointer to **[]string** | Filters results to NIC driver versions that exactly match one of the provided values. Matching is case-sensitive. | [optional] 
**WebexConferenceId** | Pointer to **[]string** | Filter using the &#x60;conference-id&#x60; of the Webex call. | [optional] 
**WebexCorrelationId** | Pointer to **[]string** | Filter using the &#x60;correlation-id&#x60; of the Webex call. | [optional] 
**WebexLocalSipSessionId** | Pointer to **[]string** | Filter using the &#x60;local-sip-session-id&#x60; of the Webex call. | [optional] 

## Methods

### NewDynamicEndpointTestsDataSearchFilter

`func NewDynamicEndpointTestsDataSearchFilter() *DynamicEndpointTestsDataSearchFilter`

NewDynamicEndpointTestsDataSearchFilter instantiates a new DynamicEndpointTestsDataSearchFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDynamicEndpointTestsDataSearchFilterWithDefaults

`func NewDynamicEndpointTestsDataSearchFilterWithDefaults() *DynamicEndpointTestsDataSearchFilter`

NewDynamicEndpointTestsDataSearchFilterWithDefaults instantiates a new DynamicEndpointTestsDataSearchFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *DynamicEndpointTestsDataSearchFilter) GetAgentId() []string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetAgentIdOk() ([]string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *DynamicEndpointTestsDataSearchFilter) SetAgentId(v []string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *DynamicEndpointTestsDataSearchFilter) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetUserPrincipalName

`func (o *DynamicEndpointTestsDataSearchFilter) GetUserPrincipalName() []string`

GetUserPrincipalName returns the UserPrincipalName field if non-nil, zero value otherwise.

### GetUserPrincipalNameOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetUserPrincipalNameOk() ([]string, bool)`

GetUserPrincipalNameOk returns a tuple with the UserPrincipalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserPrincipalName

`func (o *DynamicEndpointTestsDataSearchFilter) SetUserPrincipalName(v []string)`

SetUserPrincipalName sets UserPrincipalName field to given value.

### HasUserPrincipalName

`func (o *DynamicEndpointTestsDataSearchFilter) HasUserPrincipalName() bool`

HasUserPrincipalName returns a boolean if a field has been set.


### GetNicModel

`func (o *DynamicEndpointTestsDataSearchFilter) GetNicModel() []string`

GetNicModel returns the NicModel field if non-nil, zero value otherwise.

### GetNicModelOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetNicModelOk() ([]string, bool)`

GetNicModelOk returns a tuple with the NicModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicModel

`func (o *DynamicEndpointTestsDataSearchFilter) SetNicModel(v []string)`

SetNicModel sets NicModel field to given value.

### HasNicModel

`func (o *DynamicEndpointTestsDataSearchFilter) HasNicModel() bool`

HasNicModel returns a boolean if a field has been set.


### GetNicDriverVersion

`func (o *DynamicEndpointTestsDataSearchFilter) GetNicDriverVersion() []string`

GetNicDriverVersion returns the NicDriverVersion field if non-nil, zero value otherwise.

### GetNicDriverVersionOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetNicDriverVersionOk() ([]string, bool)`

GetNicDriverVersionOk returns a tuple with the NicDriverVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicDriverVersion

`func (o *DynamicEndpointTestsDataSearchFilter) SetNicDriverVersion(v []string)`

SetNicDriverVersion sets NicDriverVersion field to given value.

### HasNicDriverVersion

`func (o *DynamicEndpointTestsDataSearchFilter) HasNicDriverVersion() bool`

HasNicDriverVersion returns a boolean if a field has been set.


### GetWebexConferenceId

`func (o *DynamicEndpointTestsDataSearchFilter) GetWebexConferenceId() []string`

GetWebexConferenceId returns the WebexConferenceId field if non-nil, zero value otherwise.

### GetWebexConferenceIdOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetWebexConferenceIdOk() ([]string, bool)`

GetWebexConferenceIdOk returns a tuple with the WebexConferenceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebexConferenceId

`func (o *DynamicEndpointTestsDataSearchFilter) SetWebexConferenceId(v []string)`

SetWebexConferenceId sets WebexConferenceId field to given value.

### HasWebexConferenceId

`func (o *DynamicEndpointTestsDataSearchFilter) HasWebexConferenceId() bool`

HasWebexConferenceId returns a boolean if a field has been set.


### GetWebexCorrelationId

`func (o *DynamicEndpointTestsDataSearchFilter) GetWebexCorrelationId() []string`

GetWebexCorrelationId returns the WebexCorrelationId field if non-nil, zero value otherwise.

### GetWebexCorrelationIdOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetWebexCorrelationIdOk() ([]string, bool)`

GetWebexCorrelationIdOk returns a tuple with the WebexCorrelationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebexCorrelationId

`func (o *DynamicEndpointTestsDataSearchFilter) SetWebexCorrelationId(v []string)`

SetWebexCorrelationId sets WebexCorrelationId field to given value.

### HasWebexCorrelationId

`func (o *DynamicEndpointTestsDataSearchFilter) HasWebexCorrelationId() bool`

HasWebexCorrelationId returns a boolean if a field has been set.


### GetWebexLocalSipSessionId

`func (o *DynamicEndpointTestsDataSearchFilter) GetWebexLocalSipSessionId() []string`

GetWebexLocalSipSessionId returns the WebexLocalSipSessionId field if non-nil, zero value otherwise.

### GetWebexLocalSipSessionIdOk

`func (o *DynamicEndpointTestsDataSearchFilter) GetWebexLocalSipSessionIdOk() ([]string, bool)`

GetWebexLocalSipSessionIdOk returns a tuple with the WebexLocalSipSessionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebexLocalSipSessionId

`func (o *DynamicEndpointTestsDataSearchFilter) SetWebexLocalSipSessionId(v []string)`

SetWebexLocalSipSessionId sets WebexLocalSipSessionId field to given value.

### HasWebexLocalSipSessionId

`func (o *DynamicEndpointTestsDataSearchFilter) HasWebexLocalSipSessionId() bool`

HasWebexLocalSipSessionId returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


