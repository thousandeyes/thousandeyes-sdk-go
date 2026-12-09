# EnterpriseAgentsUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Breakdowns** | Pointer to [**[]EnterpriseAgentUnitsByTestOwnerAccountGroup**](EnterpriseAgentUnitsByTestOwnerAccountGroup.md) |  | [optional] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewEnterpriseAgentsUsage

`func NewEnterpriseAgentsUsage() *EnterpriseAgentsUsage`

NewEnterpriseAgentsUsage instantiates a new EnterpriseAgentsUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentsUsageWithDefaults

`func NewEnterpriseAgentsUsageWithDefaults() *EnterpriseAgentsUsage`

NewEnterpriseAgentsUsageWithDefaults instantiates a new EnterpriseAgentsUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBreakdowns

`func (o *EnterpriseAgentsUsage) GetBreakdowns() []EnterpriseAgentUnitsByTestOwnerAccountGroup`

GetBreakdowns returns the Breakdowns field if non-nil, zero value otherwise.

### GetBreakdownsOk

`func (o *EnterpriseAgentsUsage) GetBreakdownsOk() ([]EnterpriseAgentUnitsByTestOwnerAccountGroup, bool)`

GetBreakdownsOk returns a tuple with the Breakdowns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBreakdowns

`func (o *EnterpriseAgentsUsage) SetBreakdowns(v []EnterpriseAgentUnitsByTestOwnerAccountGroup)`

SetBreakdowns sets Breakdowns field to given value.

### HasBreakdowns

`func (o *EnterpriseAgentsUsage) HasBreakdowns() bool`

HasBreakdowns returns a boolean if a field has been set.


### GetLinks

`func (o *EnterpriseAgentsUsage) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EnterpriseAgentsUsage) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EnterpriseAgentsUsage) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EnterpriseAgentsUsage) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


