# EndpointAgentBulkRestoreResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Items** | [**[]EndpointAgentRestoreResult**](EndpointAgentRestoreResult.md) | One outcome per distinct requested agent, in request order. | [readonly] 
**Links** | [**SelfLinks**](SelfLinks.md) |  | 

## Methods

### NewEndpointAgentBulkRestoreResponse

`func NewEndpointAgentBulkRestoreResponse(items []EndpointAgentRestoreResult, links SelfLinks) *EndpointAgentBulkRestoreResponse`

NewEndpointAgentBulkRestoreResponse instantiates a new EndpointAgentBulkRestoreResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentBulkRestoreResponseWithDefaults

`func NewEndpointAgentBulkRestoreResponseWithDefaults() *EndpointAgentBulkRestoreResponse`

NewEndpointAgentBulkRestoreResponseWithDefaults instantiates a new EndpointAgentBulkRestoreResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetItems

`func (o *EndpointAgentBulkRestoreResponse) GetItems() []EndpointAgentRestoreResult`

GetItems returns the Items field if non-nil, zero value otherwise.

### GetItemsOk

`func (o *EndpointAgentBulkRestoreResponse) GetItemsOk() ([]EndpointAgentRestoreResult, bool)`

GetItemsOk returns a tuple with the Items field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItems

`func (o *EndpointAgentBulkRestoreResponse) SetItems(v []EndpointAgentRestoreResult)`

SetItems sets Items field to given value.


### GetLinks

`func (o *EndpointAgentBulkRestoreResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EndpointAgentBulkRestoreResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EndpointAgentBulkRestoreResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


