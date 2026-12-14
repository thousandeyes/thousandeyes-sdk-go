# NetworkProviderInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Asn** | Pointer to **int64** | Autonomous System Number (ASN) announcing the agent&#39;s public IP prefix. | [optional] [readonly] 
**Name** | Pointer to **string** | Name of the network provider organization. | [optional] [readonly] 
**Type** | Pointer to [**NetworkProviderType**](NetworkProviderType.md) |  | [optional] 

## Methods

### NewNetworkProviderInfo

`func NewNetworkProviderInfo() *NetworkProviderInfo`

NewNetworkProviderInfo instantiates a new NetworkProviderInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNetworkProviderInfoWithDefaults

`func NewNetworkProviderInfoWithDefaults() *NetworkProviderInfo`

NewNetworkProviderInfoWithDefaults instantiates a new NetworkProviderInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAsn

`func (o *NetworkProviderInfo) GetAsn() int64`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *NetworkProviderInfo) GetAsnOk() (*int64, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *NetworkProviderInfo) SetAsn(v int64)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *NetworkProviderInfo) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetName

`func (o *NetworkProviderInfo) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *NetworkProviderInfo) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *NetworkProviderInfo) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *NetworkProviderInfo) HasName() bool`

HasName returns a boolean if a field has been set.


### GetType

`func (o *NetworkProviderInfo) GetType() NetworkProviderType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *NetworkProviderInfo) GetTypeOk() (*NetworkProviderType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *NetworkProviderInfo) SetType(v NetworkProviderType)`

SetType sets Type field to given value.

### HasType

`func (o *NetworkProviderInfo) HasType() bool`

HasType returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


