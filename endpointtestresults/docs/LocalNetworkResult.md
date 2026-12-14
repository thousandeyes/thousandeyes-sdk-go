# LocalNetworkResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**NetworkId** | Pointer to **string** | The network ID. Each network occurrence has a unique ID. | [optional] [readonly] 
**NetworkName** | Pointer to **string** | The network name. | [optional] [readonly] 
**LocalPrefix** | Pointer to **string** | Network local private address. | [optional] [readonly] 
**PublicIpRange** | Pointer to **string** | Network public IP range. | [optional] [readonly] 

## Methods

### NewLocalNetworkResult

`func NewLocalNetworkResult() *LocalNetworkResult`

NewLocalNetworkResult instantiates a new LocalNetworkResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalNetworkResultWithDefaults

`func NewLocalNetworkResultWithDefaults() *LocalNetworkResult`

NewLocalNetworkResultWithDefaults instantiates a new LocalNetworkResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetNetworkId

`func (o *LocalNetworkResult) GetNetworkId() string`

GetNetworkId returns the NetworkId field if non-nil, zero value otherwise.

### GetNetworkIdOk

`func (o *LocalNetworkResult) GetNetworkIdOk() (*string, bool)`

GetNetworkIdOk returns a tuple with the NetworkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkId

`func (o *LocalNetworkResult) SetNetworkId(v string)`

SetNetworkId sets NetworkId field to given value.

### HasNetworkId

`func (o *LocalNetworkResult) HasNetworkId() bool`

HasNetworkId returns a boolean if a field has been set.


### GetNetworkName

`func (o *LocalNetworkResult) GetNetworkName() string`

GetNetworkName returns the NetworkName field if non-nil, zero value otherwise.

### GetNetworkNameOk

`func (o *LocalNetworkResult) GetNetworkNameOk() (*string, bool)`

GetNetworkNameOk returns a tuple with the NetworkName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetworkName

`func (o *LocalNetworkResult) SetNetworkName(v string)`

SetNetworkName sets NetworkName field to given value.

### HasNetworkName

`func (o *LocalNetworkResult) HasNetworkName() bool`

HasNetworkName returns a boolean if a field has been set.


### GetLocalPrefix

`func (o *LocalNetworkResult) GetLocalPrefix() string`

GetLocalPrefix returns the LocalPrefix field if non-nil, zero value otherwise.

### GetLocalPrefixOk

`func (o *LocalNetworkResult) GetLocalPrefixOk() (*string, bool)`

GetLocalPrefixOk returns a tuple with the LocalPrefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalPrefix

`func (o *LocalNetworkResult) SetLocalPrefix(v string)`

SetLocalPrefix sets LocalPrefix field to given value.

### HasLocalPrefix

`func (o *LocalNetworkResult) HasLocalPrefix() bool`

HasLocalPrefix returns a boolean if a field has been set.


### GetPublicIpRange

`func (o *LocalNetworkResult) GetPublicIpRange() string`

GetPublicIpRange returns the PublicIpRange field if non-nil, zero value otherwise.

### GetPublicIpRangeOk

`func (o *LocalNetworkResult) GetPublicIpRangeOk() (*string, bool)`

GetPublicIpRangeOk returns a tuple with the PublicIpRange field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPublicIpRange

`func (o *LocalNetworkResult) SetPublicIpRange(v string)`

SetPublicIpRange sets PublicIpRange field to given value.

### HasPublicIpRange

`func (o *LocalNetworkResult) HasPublicIpRange() bool`

HasPublicIpRange returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


