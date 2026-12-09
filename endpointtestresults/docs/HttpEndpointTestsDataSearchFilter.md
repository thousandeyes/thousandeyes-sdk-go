# HttpEndpointTestsDataSearchFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestId** | Pointer to **[]string** | Filter by test | [optional] 
**AgentId** | Pointer to **[]string** | Filter using the &#x60;agent-id&#x60;. | [optional] 
**UserPrincipalName** | Pointer to **[]string** | Filters results based on an array of &#x60;userPrincipalName&#x60; values. | [optional] 
**NicModel** | Pointer to **[]string** | Filters results to NIC models that exactly match one of the provided values. Matching is case-sensitive. | [optional] 
**NicDriverVersion** | Pointer to **[]string** | Filters results to NIC driver versions that exactly match one of the provided values. Matching is case-sensitive. | [optional] 

## Methods

### NewHttpEndpointTestsDataSearchFilter

`func NewHttpEndpointTestsDataSearchFilter() *HttpEndpointTestsDataSearchFilter`

NewHttpEndpointTestsDataSearchFilter instantiates a new HttpEndpointTestsDataSearchFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpEndpointTestsDataSearchFilterWithDefaults

`func NewHttpEndpointTestsDataSearchFilterWithDefaults() *HttpEndpointTestsDataSearchFilter`

NewHttpEndpointTestsDataSearchFilterWithDefaults instantiates a new HttpEndpointTestsDataSearchFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestId

`func (o *HttpEndpointTestsDataSearchFilter) GetTestId() []string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *HttpEndpointTestsDataSearchFilter) GetTestIdOk() ([]string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *HttpEndpointTestsDataSearchFilter) SetTestId(v []string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *HttpEndpointTestsDataSearchFilter) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetAgentId

`func (o *HttpEndpointTestsDataSearchFilter) GetAgentId() []string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *HttpEndpointTestsDataSearchFilter) GetAgentIdOk() ([]string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *HttpEndpointTestsDataSearchFilter) SetAgentId(v []string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *HttpEndpointTestsDataSearchFilter) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetUserPrincipalName

`func (o *HttpEndpointTestsDataSearchFilter) GetUserPrincipalName() []string`

GetUserPrincipalName returns the UserPrincipalName field if non-nil, zero value otherwise.

### GetUserPrincipalNameOk

`func (o *HttpEndpointTestsDataSearchFilter) GetUserPrincipalNameOk() ([]string, bool)`

GetUserPrincipalNameOk returns a tuple with the UserPrincipalName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserPrincipalName

`func (o *HttpEndpointTestsDataSearchFilter) SetUserPrincipalName(v []string)`

SetUserPrincipalName sets UserPrincipalName field to given value.

### HasUserPrincipalName

`func (o *HttpEndpointTestsDataSearchFilter) HasUserPrincipalName() bool`

HasUserPrincipalName returns a boolean if a field has been set.


### GetNicModel

`func (o *HttpEndpointTestsDataSearchFilter) GetNicModel() []string`

GetNicModel returns the NicModel field if non-nil, zero value otherwise.

### GetNicModelOk

`func (o *HttpEndpointTestsDataSearchFilter) GetNicModelOk() ([]string, bool)`

GetNicModelOk returns a tuple with the NicModel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicModel

`func (o *HttpEndpointTestsDataSearchFilter) SetNicModel(v []string)`

SetNicModel sets NicModel field to given value.

### HasNicModel

`func (o *HttpEndpointTestsDataSearchFilter) HasNicModel() bool`

HasNicModel returns a boolean if a field has been set.


### GetNicDriverVersion

`func (o *HttpEndpointTestsDataSearchFilter) GetNicDriverVersion() []string`

GetNicDriverVersion returns the NicDriverVersion field if non-nil, zero value otherwise.

### GetNicDriverVersionOk

`func (o *HttpEndpointTestsDataSearchFilter) GetNicDriverVersionOk() ([]string, bool)`

GetNicDriverVersionOk returns a tuple with the NicDriverVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNicDriverVersion

`func (o *HttpEndpointTestsDataSearchFilter) SetNicDriverVersion(v []string)`

SetNicDriverVersion sets NicDriverVersion field to given value.

### HasNicDriverVersion

`func (o *HttpEndpointTestsDataSearchFilter) HasNicDriverVersion() bool`

HasNicDriverVersion returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


