# EndpointAgentBulkRestoreRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentIds** | **[]string** | Explicit agent IDs to restore, processed once per distinct ID. | 

## Methods

### NewEndpointAgentBulkRestoreRequest

`func NewEndpointAgentBulkRestoreRequest(agentIds []string) *EndpointAgentBulkRestoreRequest`

NewEndpointAgentBulkRestoreRequest instantiates a new EndpointAgentBulkRestoreRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentBulkRestoreRequestWithDefaults

`func NewEndpointAgentBulkRestoreRequestWithDefaults() *EndpointAgentBulkRestoreRequest`

NewEndpointAgentBulkRestoreRequestWithDefaults instantiates a new EndpointAgentBulkRestoreRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentIds

`func (o *EndpointAgentBulkRestoreRequest) GetAgentIds() []string`

GetAgentIds returns the AgentIds field if non-nil, zero value otherwise.

### GetAgentIdsOk

`func (o *EndpointAgentBulkRestoreRequest) GetAgentIdsOk() ([]string, bool)`

GetAgentIdsOk returns a tuple with the AgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentIds

`func (o *EndpointAgentBulkRestoreRequest) SetAgentIds(v []string)`

SetAgentIds sets AgentIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


