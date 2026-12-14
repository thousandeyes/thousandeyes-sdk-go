# AffectedAgents

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Total** | Pointer to **int32** | The total number affected. | [optional] [readonly] 
**InAccountGroup** | Pointer to **int32** | Indicates if in the affected account group. | [optional] [readonly] 
**Agents** | Pointer to [**[]EventApiAffectedAgent**](EventApiAffectedAgent.md) | List of affected agents. | [optional] 

## Methods

### NewAffectedAgents

`func NewAffectedAgents() *AffectedAgents`

NewAffectedAgents instantiates a new AffectedAgents object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAffectedAgentsWithDefaults

`func NewAffectedAgentsWithDefaults() *AffectedAgents`

NewAffectedAgentsWithDefaults instantiates a new AffectedAgents object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotal

`func (o *AffectedAgents) GetTotal() int32`

GetTotal returns the Total field if non-nil, zero value otherwise.

### GetTotalOk

`func (o *AffectedAgents) GetTotalOk() (*int32, bool)`

GetTotalOk returns a tuple with the Total field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotal

`func (o *AffectedAgents) SetTotal(v int32)`

SetTotal sets Total field to given value.

### HasTotal

`func (o *AffectedAgents) HasTotal() bool`

HasTotal returns a boolean if a field has been set.


### GetInAccountGroup

`func (o *AffectedAgents) GetInAccountGroup() int32`

GetInAccountGroup returns the InAccountGroup field if non-nil, zero value otherwise.

### GetInAccountGroupOk

`func (o *AffectedAgents) GetInAccountGroupOk() (*int32, bool)`

GetInAccountGroupOk returns a tuple with the InAccountGroup field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInAccountGroup

`func (o *AffectedAgents) SetInAccountGroup(v int32)`

SetInAccountGroup sets InAccountGroup field to given value.

### HasInAccountGroup

`func (o *AffectedAgents) HasInAccountGroup() bool`

HasInAccountGroup returns a boolean if a field has been set.


### GetAgents

`func (o *AffectedAgents) GetAgents() []EventApiAffectedAgent`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *AffectedAgents) GetAgentsOk() ([]EventApiAffectedAgent, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *AffectedAgents) SetAgents(v []EventApiAffectedAgent)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *AffectedAgents) HasAgents() bool`

HasAgents returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


