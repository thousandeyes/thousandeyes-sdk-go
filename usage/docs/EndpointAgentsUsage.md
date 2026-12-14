# EndpointAgentsUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | Unique identifier of the account group owning the endpoint agents. | [optional] 
**AccountGroupName** | Pointer to **string** | Name of the account group which owns the endpoint agents. | [optional] 
**EndpointAgentsUsed** | Pointer to **int64** | Number of endpoint agents owned by the specific account group in the usage period. | [optional] 

## Methods

### NewEndpointAgentsUsage

`func NewEndpointAgentsUsage() *EndpointAgentsUsage`

NewEndpointAgentsUsage instantiates a new EndpointAgentsUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentsUsageWithDefaults

`func NewEndpointAgentsUsageWithDefaults() *EndpointAgentsUsage`

NewEndpointAgentsUsageWithDefaults instantiates a new EndpointAgentsUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EndpointAgentsUsage) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointAgentsUsage) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointAgentsUsage) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointAgentsUsage) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetAccountGroupName

`func (o *EndpointAgentsUsage) GetAccountGroupName() string`

GetAccountGroupName returns the AccountGroupName field if non-nil, zero value otherwise.

### GetAccountGroupNameOk

`func (o *EndpointAgentsUsage) GetAccountGroupNameOk() (*string, bool)`

GetAccountGroupNameOk returns a tuple with the AccountGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroupName

`func (o *EndpointAgentsUsage) SetAccountGroupName(v string)`

SetAccountGroupName sets AccountGroupName field to given value.

### HasAccountGroupName

`func (o *EndpointAgentsUsage) HasAccountGroupName() bool`

HasAccountGroupName returns a boolean if a field has been set.


### GetEndpointAgentsUsed

`func (o *EndpointAgentsUsage) GetEndpointAgentsUsed() int64`

GetEndpointAgentsUsed returns the EndpointAgentsUsed field if non-nil, zero value otherwise.

### GetEndpointAgentsUsedOk

`func (o *EndpointAgentsUsage) GetEndpointAgentsUsedOk() (*int64, bool)`

GetEndpointAgentsUsedOk returns a tuple with the EndpointAgentsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsUsed

`func (o *EndpointAgentsUsage) SetEndpointAgentsUsed(v int64)`

SetEndpointAgentsUsed sets EndpointAgentsUsed field to given value.

### HasEndpointAgentsUsed

`func (o *EndpointAgentsUsage) HasEndpointAgentsUsed() bool`

HasEndpointAgentsUsed returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


