# EndpointNetworkTopologyThresholdFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Filters** | Pointer to [**[]LocalNetworksThresholdFilter**](LocalNetworksThresholdFilter.md) |  | [optional] 
**ConditionalOperator** | Pointer to [**ConditionalOperator**](ConditionalOperator.md) |  | [optional] 

## Methods

### NewEndpointNetworkTopologyThresholdFilter

`func NewEndpointNetworkTopologyThresholdFilter() *EndpointNetworkTopologyThresholdFilter`

NewEndpointNetworkTopologyThresholdFilter instantiates a new EndpointNetworkTopologyThresholdFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointNetworkTopologyThresholdFilterWithDefaults

`func NewEndpointNetworkTopologyThresholdFilterWithDefaults() *EndpointNetworkTopologyThresholdFilter`

NewEndpointNetworkTopologyThresholdFilterWithDefaults instantiates a new EndpointNetworkTopologyThresholdFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetFilters

`func (o *EndpointNetworkTopologyThresholdFilter) GetFilters() []LocalNetworksThresholdFilter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *EndpointNetworkTopologyThresholdFilter) GetFiltersOk() ([]LocalNetworksThresholdFilter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *EndpointNetworkTopologyThresholdFilter) SetFilters(v []LocalNetworksThresholdFilter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *EndpointNetworkTopologyThresholdFilter) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetConditionalOperator

`func (o *EndpointNetworkTopologyThresholdFilter) GetConditionalOperator() ConditionalOperator`

GetConditionalOperator returns the ConditionalOperator field if non-nil, zero value otherwise.

### GetConditionalOperatorOk

`func (o *EndpointNetworkTopologyThresholdFilter) GetConditionalOperatorOk() (*ConditionalOperator, bool)`

GetConditionalOperatorOk returns a tuple with the ConditionalOperator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConditionalOperator

`func (o *EndpointNetworkTopologyThresholdFilter) SetConditionalOperator(v ConditionalOperator)`

SetConditionalOperator sets ConditionalOperator field to given value.

### HasConditionalOperator

`func (o *EndpointNetworkTopologyThresholdFilter) HasConditionalOperator() bool`

HasConditionalOperator returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


