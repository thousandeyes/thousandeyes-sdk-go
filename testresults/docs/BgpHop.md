# BgpHop

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Asn** | Pointer to **int32** | ASN of transit autonomous system | [optional] [readonly] 
**AsName** | Pointer to **string** | Name of autonomous system. | [optional] [readonly] 

## Methods

### NewBgpHop

`func NewBgpHop() *BgpHop`

NewBgpHop instantiates a new BgpHop object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpHopWithDefaults

`func NewBgpHopWithDefaults() *BgpHop`

NewBgpHopWithDefaults instantiates a new BgpHop object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAsn

`func (o *BgpHop) GetAsn() int32`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *BgpHop) GetAsnOk() (*int32, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *BgpHop) SetAsn(v int32)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *BgpHop) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetAsName

`func (o *BgpHop) GetAsName() string`

GetAsName returns the AsName field if non-nil, zero value otherwise.

### GetAsNameOk

`func (o *BgpHop) GetAsNameOk() (*string, bool)`

GetAsNameOk returns a tuple with the AsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsName

`func (o *BgpHop) SetAsName(v string)`

SetAsName sets AsName field to given value.

### HasAsName

`func (o *BgpHop) HasAsName() bool`

HasAsName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


