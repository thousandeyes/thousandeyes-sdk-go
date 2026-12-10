# LocalNetworkResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LocalNetworks** | Pointer to [**[]LocalNetworkResult**](LocalNetworkResult.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewLocalNetworkResults

`func NewLocalNetworkResults() *LocalNetworkResults`

NewLocalNetworkResults instantiates a new LocalNetworkResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalNetworkResultsWithDefaults

`func NewLocalNetworkResultsWithDefaults() *LocalNetworkResults`

NewLocalNetworkResultsWithDefaults instantiates a new LocalNetworkResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocalNetworks

`func (o *LocalNetworkResults) GetLocalNetworks() []LocalNetworkResult`

GetLocalNetworks returns the LocalNetworks field if non-nil, zero value otherwise.

### GetLocalNetworksOk

`func (o *LocalNetworkResults) GetLocalNetworksOk() ([]LocalNetworkResult, bool)`

GetLocalNetworksOk returns a tuple with the LocalNetworks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalNetworks

`func (o *LocalNetworkResults) SetLocalNetworks(v []LocalNetworkResult)`

SetLocalNetworks sets LocalNetworks field to given value.

### HasLocalNetworks

`func (o *LocalNetworkResults) HasLocalNetworks() bool`

HasLocalNetworks returns a boolean if a field has been set.


### GetLinks

`func (o *LocalNetworkResults) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *LocalNetworkResults) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *LocalNetworkResults) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *LocalNetworkResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


