# EndpointNetworkTopologyResultRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ThresholdFilter** | Pointer to [**EndpointNetworkTopologyThresholdFilter**](EndpointNetworkTopologyThresholdFilter.md) |  | [optional] 
**SearchFilters** | Pointer to [**EndpointNetworkTopologyResultRequestFilter**](EndpointNetworkTopologyResultRequestFilter.md) |  | [optional] 

## Methods

### NewEndpointNetworkTopologyResultRequest

`func NewEndpointNetworkTopologyResultRequest() *EndpointNetworkTopologyResultRequest`

NewEndpointNetworkTopologyResultRequest instantiates a new EndpointNetworkTopologyResultRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointNetworkTopologyResultRequestWithDefaults

`func NewEndpointNetworkTopologyResultRequestWithDefaults() *EndpointNetworkTopologyResultRequest`

NewEndpointNetworkTopologyResultRequestWithDefaults instantiates a new EndpointNetworkTopologyResultRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetThresholdFilter

`func (o *EndpointNetworkTopologyResultRequest) GetThresholdFilter() EndpointNetworkTopologyThresholdFilter`

GetThresholdFilter returns the ThresholdFilter field if non-nil, zero value otherwise.

### GetThresholdFilterOk

`func (o *EndpointNetworkTopologyResultRequest) GetThresholdFilterOk() (*EndpointNetworkTopologyThresholdFilter, bool)`

GetThresholdFilterOk returns a tuple with the ThresholdFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThresholdFilter

`func (o *EndpointNetworkTopologyResultRequest) SetThresholdFilter(v EndpointNetworkTopologyThresholdFilter)`

SetThresholdFilter sets ThresholdFilter field to given value.

### HasThresholdFilter

`func (o *EndpointNetworkTopologyResultRequest) HasThresholdFilter() bool`

HasThresholdFilter returns a boolean if a field has been set.


### GetSearchFilters

`func (o *EndpointNetworkTopologyResultRequest) GetSearchFilters() EndpointNetworkTopologyResultRequestFilter`

GetSearchFilters returns the SearchFilters field if non-nil, zero value otherwise.

### GetSearchFiltersOk

`func (o *EndpointNetworkTopologyResultRequest) GetSearchFiltersOk() (*EndpointNetworkTopologyResultRequestFilter, bool)`

GetSearchFiltersOk returns a tuple with the SearchFilters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSearchFilters

`func (o *EndpointNetworkTopologyResultRequest) SetSearchFilters(v EndpointNetworkTopologyResultRequestFilter)`

SetSearchFilters sets SearchFilters field to given value.

### HasSearchFilters

`func (o *EndpointNetworkTopologyResultRequest) HasSearchFilters() bool`

HasSearchFilters returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


