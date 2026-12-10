# PathVisHop

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hop** | Pointer to **int32** | Hop index | [optional] [readonly] 
**IpAddress** | Pointer to **string** | IP address of the hop | [optional] [readonly] 
**Prefix** | Pointer to **string** | Prefix of IP address shown in CIDR | [optional] [readonly] 
**Rdns** | Pointer to **string** | Reverse DNS entry of IP, if available | [optional] [readonly] 
**Network** | Pointer to **string** | Autonomous System originating the prefix | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | RTT to the hop’s IP in milliseconds | [optional] [readonly] 
**Location** | Pointer to **string** | Location information for the hop | [optional] [readonly] 
**Mpls** | Pointer to **string** | Multiprotocol Label Switching information, if available | [optional] [readonly] 

## Methods

### NewPathVisHop

`func NewPathVisHop() *PathVisHop`

NewPathVisHop instantiates a new PathVisHop object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisHopWithDefaults

`func NewPathVisHopWithDefaults() *PathVisHop`

NewPathVisHopWithDefaults instantiates a new PathVisHop object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHop

`func (o *PathVisHop) GetHop() int32`

GetHop returns the Hop field if non-nil, zero value otherwise.

### GetHopOk

`func (o *PathVisHop) GetHopOk() (*int32, bool)`

GetHopOk returns a tuple with the Hop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHop

`func (o *PathVisHop) SetHop(v int32)`

SetHop sets Hop field to given value.

### HasHop

`func (o *PathVisHop) HasHop() bool`

HasHop returns a boolean if a field has been set.


### GetIpAddress

`func (o *PathVisHop) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *PathVisHop) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *PathVisHop) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *PathVisHop) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetPrefix

`func (o *PathVisHop) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *PathVisHop) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *PathVisHop) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *PathVisHop) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetRdns

`func (o *PathVisHop) GetRdns() string`

GetRdns returns the Rdns field if non-nil, zero value otherwise.

### GetRdnsOk

`func (o *PathVisHop) GetRdnsOk() (*string, bool)`

GetRdnsOk returns a tuple with the Rdns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRdns

`func (o *PathVisHop) SetRdns(v string)`

SetRdns sets Rdns field to given value.

### HasRdns

`func (o *PathVisHop) HasRdns() bool`

HasRdns returns a boolean if a field has been set.


### GetNetwork

`func (o *PathVisHop) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *PathVisHop) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *PathVisHop) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *PathVisHop) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetResponseTime

`func (o *PathVisHop) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *PathVisHop) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *PathVisHop) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *PathVisHop) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetLocation

`func (o *PathVisHop) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *PathVisHop) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *PathVisHop) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *PathVisHop) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetMpls

`func (o *PathVisHop) GetMpls() string`

GetMpls returns the Mpls field if non-nil, zero value otherwise.

### GetMplsOk

`func (o *PathVisHop) GetMplsOk() (*string, bool)`

GetMplsOk returns a tuple with the Mpls field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMpls

`func (o *PathVisHop) SetMpls(v string)`

SetMpls sets Mpls field to given value.

### HasMpls

`func (o *PathVisHop) HasMpls() bool`

HasMpls returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


