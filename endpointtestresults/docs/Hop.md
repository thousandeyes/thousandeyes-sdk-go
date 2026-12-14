# Hop

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hop** | Pointer to **int32** | The hop index. | [optional] [readonly] 
**IpAddress** | Pointer to **string** | IP address of the hop. | [optional] [readonly] 
**Prefix** | Pointer to **string** | Prefix of IP address shown in CIDR. | [optional] [readonly] 

## Methods

### NewHop

`func NewHop() *Hop`

NewHop instantiates a new Hop object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHopWithDefaults

`func NewHopWithDefaults() *Hop`

NewHopWithDefaults instantiates a new Hop object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHop

`func (o *Hop) GetHop() int32`

GetHop returns the Hop field if non-nil, zero value otherwise.

### GetHopOk

`func (o *Hop) GetHopOk() (*int32, bool)`

GetHopOk returns a tuple with the Hop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHop

`func (o *Hop) SetHop(v int32)`

SetHop sets Hop field to given value.

### HasHop

`func (o *Hop) HasHop() bool`

HasHop returns a boolean if a field has been set.


### GetIpAddress

`func (o *Hop) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *Hop) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *Hop) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *Hop) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetPrefix

`func (o *Hop) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *Hop) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *Hop) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *Hop) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


