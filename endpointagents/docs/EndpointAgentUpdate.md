# EndpointAgentUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | New agent name. | [optional] 
**LicenseType** | Pointer to [**AgentLicenseType**](AgentLicenseType.md) |  | [optional] 

## Methods

### NewEndpointAgentUpdate

`func NewEndpointAgentUpdate() *EndpointAgentUpdate`

NewEndpointAgentUpdate instantiates a new EndpointAgentUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentUpdateWithDefaults

`func NewEndpointAgentUpdateWithDefaults() *EndpointAgentUpdate`

NewEndpointAgentUpdateWithDefaults instantiates a new EndpointAgentUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *EndpointAgentUpdate) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EndpointAgentUpdate) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EndpointAgentUpdate) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EndpointAgentUpdate) HasName() bool`

HasName returns a boolean if a field has been set.


### GetLicenseType

`func (o *EndpointAgentUpdate) GetLicenseType() AgentLicenseType`

GetLicenseType returns the LicenseType field if non-nil, zero value otherwise.

### GetLicenseTypeOk

`func (o *EndpointAgentUpdate) GetLicenseTypeOk() (*AgentLicenseType, bool)`

GetLicenseTypeOk returns a tuple with the LicenseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLicenseType

`func (o *EndpointAgentUpdate) SetLicenseType(v AgentLicenseType)`

SetLicenseType sets LicenseType field to given value.

### HasLicenseType

`func (o *EndpointAgentUpdate) HasLicenseType() bool`

HasLicenseType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


