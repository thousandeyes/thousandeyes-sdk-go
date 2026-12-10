# EndpointAgentRestoreResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentId** | **string** | Agent ID echoed from the request, including IDs that do not identify an existing agent. | [readonly] 
**Status** | **int32** | Per-agent HTTP status: 202 accepted, 200 already active, 404 not found, 409 not recoverable, or 403 license or account capacity exhausted.  | [readonly] 
**Detail** | **string** | Human-readable explanation of the outcome. | [readonly] 
**Code** | Pointer to [**EndpointAgentRestoreErrorCode**](EndpointAgentRestoreErrorCode.md) |  | [optional] 
**Links** | Pointer to [**EndpointAgentRestoreLinks**](EndpointAgentRestoreLinks.md) |  | [optional] 

## Methods

### NewEndpointAgentRestoreResult

`func NewEndpointAgentRestoreResult(agentId string, status int32, detail string) *EndpointAgentRestoreResult`

NewEndpointAgentRestoreResult instantiates a new EndpointAgentRestoreResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentRestoreResultWithDefaults

`func NewEndpointAgentRestoreResultWithDefaults() *EndpointAgentRestoreResult`

NewEndpointAgentRestoreResultWithDefaults instantiates a new EndpointAgentRestoreResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentId

`func (o *EndpointAgentRestoreResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *EndpointAgentRestoreResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *EndpointAgentRestoreResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.


### GetStatus

`func (o *EndpointAgentRestoreResult) GetStatus() int32`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *EndpointAgentRestoreResult) GetStatusOk() (*int32, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *EndpointAgentRestoreResult) SetStatus(v int32)`

SetStatus sets Status field to given value.


### GetDetail

`func (o *EndpointAgentRestoreResult) GetDetail() string`

GetDetail returns the Detail field if non-nil, zero value otherwise.

### GetDetailOk

`func (o *EndpointAgentRestoreResult) GetDetailOk() (*string, bool)`

GetDetailOk returns a tuple with the Detail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetail

`func (o *EndpointAgentRestoreResult) SetDetail(v string)`

SetDetail sets Detail field to given value.


### GetCode

`func (o *EndpointAgentRestoreResult) GetCode() EndpointAgentRestoreErrorCode`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *EndpointAgentRestoreResult) GetCodeOk() (*EndpointAgentRestoreErrorCode, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *EndpointAgentRestoreResult) SetCode(v EndpointAgentRestoreErrorCode)`

SetCode sets Code field to given value.

### HasCode

`func (o *EndpointAgentRestoreResult) HasCode() bool`

HasCode returns a boolean if a field has been set.


### GetLinks

`func (o *EndpointAgentRestoreResult) GetLinks() EndpointAgentRestoreLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EndpointAgentRestoreResult) GetLinksOk() (*EndpointAgentRestoreLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EndpointAgentRestoreResult) SetLinks(v EndpointAgentRestoreLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EndpointAgentRestoreResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


