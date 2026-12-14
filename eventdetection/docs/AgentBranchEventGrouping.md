# AgentBranchEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Asn** | Pointer to **int32** | AS number of the agent&#39;s network (for agent-branch events). | [optional] [readonly] 
**AsnCity** | Pointer to **string** | City associated with the agent&#39;s AS (for agent-branch events). | [optional] [readonly] 

## Methods

### NewAgentBranchEventGrouping

`func NewAgentBranchEventGrouping() *AgentBranchEventGrouping`

NewAgentBranchEventGrouping instantiates a new AgentBranchEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentBranchEventGroupingWithDefaults

`func NewAgentBranchEventGroupingWithDefaults() *AgentBranchEventGrouping`

NewAgentBranchEventGroupingWithDefaults instantiates a new AgentBranchEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAsn

`func (o *AgentBranchEventGrouping) GetAsn() int32`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *AgentBranchEventGrouping) GetAsnOk() (*int32, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *AgentBranchEventGrouping) SetAsn(v int32)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *AgentBranchEventGrouping) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetAsnCity

`func (o *AgentBranchEventGrouping) GetAsnCity() string`

GetAsnCity returns the AsnCity field if non-nil, zero value otherwise.

### GetAsnCityOk

`func (o *AgentBranchEventGrouping) GetAsnCityOk() (*string, bool)`

GetAsnCityOk returns a tuple with the AsnCity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsnCity

`func (o *AgentBranchEventGrouping) SetAsnCity(v string)`

SetAsnCity sets AsnCity field to given value.

### HasAsnCity

`func (o *AgentBranchEventGrouping) HasAsnCity() bool`

HasAsnCity returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


