# AgentSearchRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SearchFilters** | Pointer to [**AgentSearchFilters**](AgentSearchFilters.md) |  | [optional] 
**ThresholdFilter** | Pointer to [**AgentThresholdFilters**](AgentThresholdFilters.md) |  | [optional] 
**SearchSort** | Pointer to [**[]AgentSearchSort**](AgentSearchSort.md) |  | [optional] 

## Methods

### NewAgentSearchRequest

`func NewAgentSearchRequest() *AgentSearchRequest`

NewAgentSearchRequest instantiates a new AgentSearchRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentSearchRequestWithDefaults

`func NewAgentSearchRequestWithDefaults() *AgentSearchRequest`

NewAgentSearchRequestWithDefaults instantiates a new AgentSearchRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSearchFilters

`func (o *AgentSearchRequest) GetSearchFilters() AgentSearchFilters`

GetSearchFilters returns the SearchFilters field if non-nil, zero value otherwise.

### GetSearchFiltersOk

`func (o *AgentSearchRequest) GetSearchFiltersOk() (*AgentSearchFilters, bool)`

GetSearchFiltersOk returns a tuple with the SearchFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchFilters

`func (o *AgentSearchRequest) SetSearchFilters(v AgentSearchFilters)`

SetSearchFilters sets SearchFilters field to given value.

### HasSearchFilters

`func (o *AgentSearchRequest) HasSearchFilters() bool`

HasSearchFilters returns a boolean if a field has been set.


### GetThresholdFilter

`func (o *AgentSearchRequest) GetThresholdFilter() AgentThresholdFilters`

GetThresholdFilter returns the ThresholdFilter field if non-nil, zero value otherwise.

### GetThresholdFilterOk

`func (o *AgentSearchRequest) GetThresholdFilterOk() (*AgentThresholdFilters, bool)`

GetThresholdFilterOk returns a tuple with the ThresholdFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThresholdFilter

`func (o *AgentSearchRequest) SetThresholdFilter(v AgentThresholdFilters)`

SetThresholdFilter sets ThresholdFilter field to given value.

### HasThresholdFilter

`func (o *AgentSearchRequest) HasThresholdFilter() bool`

HasThresholdFilter returns a boolean if a field has been set.


### GetSearchSort

`func (o *AgentSearchRequest) GetSearchSort() []AgentSearchSort`

GetSearchSort returns the SearchSort field if non-nil, zero value otherwise.

### GetSearchSortOk

`func (o *AgentSearchRequest) GetSearchSortOk() ([]AgentSearchSort, bool)`

GetSearchSortOk returns a tuple with the SearchSort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchSort

`func (o *AgentSearchRequest) SetSearchSort(v []AgentSearchSort)`

SetSearchSort sets SearchSort field to given value.

### HasSearchSort

`func (o *AgentSearchRequest) HasSearchSort() bool`

HasSearchSort returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


