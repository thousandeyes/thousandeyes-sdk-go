# EndpointAgentsEmbedded

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | Unique identifier of the account group that owns the embedded endpoint agents. | [optional] 
**AccountGroupName** | Pointer to **string** | Name of the account group that owns the embedded endpoint agents. | [optional] 
**EndpointAgentsEmbeddedUsed** | Pointer to **int64** | Number of endpoint agents embedded owned by the specific account group in the usage period. | [optional] 

## Methods

### NewEndpointAgentsEmbedded

`func NewEndpointAgentsEmbedded() *EndpointAgentsEmbedded`

NewEndpointAgentsEmbedded instantiates a new EndpointAgentsEmbedded object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAgentsEmbeddedWithDefaults

`func NewEndpointAgentsEmbeddedWithDefaults() *EndpointAgentsEmbedded`

NewEndpointAgentsEmbeddedWithDefaults instantiates a new EndpointAgentsEmbedded object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *EndpointAgentsEmbedded) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointAgentsEmbedded) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointAgentsEmbedded) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *EndpointAgentsEmbedded) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetAccountGroupName

`func (o *EndpointAgentsEmbedded) GetAccountGroupName() string`

GetAccountGroupName returns the AccountGroupName field if non-nil, zero value otherwise.

### GetAccountGroupNameOk

`func (o *EndpointAgentsEmbedded) GetAccountGroupNameOk() (*string, bool)`

GetAccountGroupNameOk returns a tuple with the AccountGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroupName

`func (o *EndpointAgentsEmbedded) SetAccountGroupName(v string)`

SetAccountGroupName sets AccountGroupName field to given value.

### HasAccountGroupName

`func (o *EndpointAgentsEmbedded) HasAccountGroupName() bool`

HasAccountGroupName returns a boolean if a field has been set.


### GetEndpointAgentsEmbeddedUsed

`func (o *EndpointAgentsEmbedded) GetEndpointAgentsEmbeddedUsed() int64`

GetEndpointAgentsEmbeddedUsed returns the EndpointAgentsEmbeddedUsed field if non-nil, zero value otherwise.

### GetEndpointAgentsEmbeddedUsedOk

`func (o *EndpointAgentsEmbedded) GetEndpointAgentsEmbeddedUsedOk() (*int64, bool)`

GetEndpointAgentsEmbeddedUsedOk returns a tuple with the EndpointAgentsEmbeddedUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEmbeddedUsed

`func (o *EndpointAgentsEmbedded) SetEndpointAgentsEmbeddedUsed(v int64)`

SetEndpointAgentsEmbeddedUsed sets EndpointAgentsEmbeddedUsed field to given value.

### HasEndpointAgentsEmbeddedUsed

`func (o *EndpointAgentsEmbedded) HasEndpointAgentsEmbeddedUsed() bool`

HasEndpointAgentsEmbeddedUsed returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


