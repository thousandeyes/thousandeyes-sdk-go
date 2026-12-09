# EndpointAgents

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TotalAgents** | Pointer to **int32** | The total number of agents. | [optional] 
**Agents** | Pointer to [**[]EndpointAgent**](EndpointAgent.md) |  | [optional] 

## Methods

### NewEndpointAgents

`func NewEndpointAgents() *EndpointAgents`

NewEndpointAgents instantiates a new EndpointAgents object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentsWithDefaults

`func NewEndpointAgentsWithDefaults() *EndpointAgents`

NewEndpointAgentsWithDefaults instantiates a new EndpointAgents object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalAgents

`func (o *EndpointAgents) GetTotalAgents() int32`

GetTotalAgents returns the TotalAgents field if non-nil, zero value otherwise.

### GetTotalAgentsOk

`func (o *EndpointAgents) GetTotalAgentsOk() (*int32, bool)`

GetTotalAgentsOk returns a tuple with the TotalAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalAgents

`func (o *EndpointAgents) SetTotalAgents(v int32)`

SetTotalAgents sets TotalAgents field to given value.

### HasTotalAgents

`func (o *EndpointAgents) HasTotalAgents() bool`

HasTotalAgents returns a boolean if a field has been set.


### GetAgents

`func (o *EndpointAgents) GetAgents() []EndpointAgent`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *EndpointAgents) GetAgentsOk() ([]EndpointAgent, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *EndpointAgents) SetAgents(v []EndpointAgent)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *EndpointAgents) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


