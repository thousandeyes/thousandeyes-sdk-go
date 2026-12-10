# TracerouteHop

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hop** | Pointer to **int32** | The hop index. | [optional] [readonly] 
**IpAddress** | Pointer to **string** | IP address of the hop. | [optional] [readonly] 
**Prefix** | Pointer to **string** | Prefix of IP address shown in CIDR. | [optional] [readonly] 
**Asn** | Pointer to **int32** | Unique number assigned to an organization (also referred to as service provider). | [optional] [readonly] 
**Delay** | Pointer to **int32** | Hop delay | [optional] [readonly] 
**Mpls** | Pointer to **[]string** | Hop Multiprotocol Label Switching. | [optional] [readonly] 
**Name** | Pointer to **string** | The hop name. | [optional] [readonly] 

## Methods

### NewTracerouteHop

`func NewTracerouteHop() *TracerouteHop`

NewTracerouteHop instantiates a new TracerouteHop object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTracerouteHopWithDefaults

`func NewTracerouteHopWithDefaults() *TracerouteHop`

NewTracerouteHopWithDefaults instantiates a new TracerouteHop object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHop

`func (o *TracerouteHop) GetHop() int32`

GetHop returns the Hop field if non-nil, zero value otherwise.

### GetHopOk

`func (o *TracerouteHop) GetHopOk() (*int32, bool)`

GetHopOk returns a tuple with the Hop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHop

`func (o *TracerouteHop) SetHop(v int32)`

SetHop sets Hop field to given value.

### HasHop

`func (o *TracerouteHop) HasHop() bool`

HasHop returns a boolean if a field has been set.


### GetIpAddress

`func (o *TracerouteHop) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *TracerouteHop) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *TracerouteHop) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *TracerouteHop) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetPrefix

`func (o *TracerouteHop) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *TracerouteHop) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *TracerouteHop) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *TracerouteHop) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetAsn

`func (o *TracerouteHop) GetAsn() int32`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *TracerouteHop) GetAsnOk() (*int32, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *TracerouteHop) SetAsn(v int32)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *TracerouteHop) HasAsn() bool`

HasAsn returns a boolean if a field has been set.


### GetDelay

`func (o *TracerouteHop) GetDelay() int32`

GetDelay returns the Delay field if non-nil, zero value otherwise.

### GetDelayOk

`func (o *TracerouteHop) GetDelayOk() (*int32, bool)`

GetDelayOk returns a tuple with the Delay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDelay

`func (o *TracerouteHop) SetDelay(v int32)`

SetDelay sets Delay field to given value.

### HasDelay

`func (o *TracerouteHop) HasDelay() bool`

HasDelay returns a boolean if a field has been set.


### GetMpls

`func (o *TracerouteHop) GetMpls() []string`

GetMpls returns the Mpls field if non-nil, zero value otherwise.

### GetMplsOk

`func (o *TracerouteHop) GetMplsOk() ([]string, bool)`

GetMplsOk returns a tuple with the Mpls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMpls

`func (o *TracerouteHop) SetMpls(v []string)`

SetMpls sets Mpls field to given value.

### HasMpls

`func (o *TracerouteHop) HasMpls() bool`

HasMpls returns a boolean if a field has been set.


### GetName

`func (o *TracerouteHop) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *TracerouteHop) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *TracerouteHop) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *TracerouteHop) HasName() bool`

HasName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


