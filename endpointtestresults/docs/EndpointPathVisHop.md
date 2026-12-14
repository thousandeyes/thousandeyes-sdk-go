# EndpointPathVisHop

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Hop** | Pointer to **int32** | The hop index. | [optional] [readonly] 
**IpAddress** | Pointer to **string** | IP address of the hop. | [optional] [readonly] 
**Prefix** | Pointer to **string** | Prefix of IP address shown in CIDR. | [optional] [readonly] 
**Rdns** | Pointer to **string** | Reverse DNS entry of IP, if available. | [optional] [readonly] 
**Network** | Pointer to **string** | Autonomous System originating the prefix. | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | RTT to the hop’s IP in milliseconds. | [optional] [readonly] 
**Location** | Pointer to **string** | Location information for the hop. | [optional] [readonly] 

## Methods

### NewEndpointPathVisHop

`func NewEndpointPathVisHop() *EndpointPathVisHop`

NewEndpointPathVisHop instantiates a new EndpointPathVisHop object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointPathVisHopWithDefaults

`func NewEndpointPathVisHopWithDefaults() *EndpointPathVisHop`

NewEndpointPathVisHopWithDefaults instantiates a new EndpointPathVisHop object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHop

`func (o *EndpointPathVisHop) GetHop() int32`

GetHop returns the Hop field if non-nil, zero value otherwise.

### GetHopOk

`func (o *EndpointPathVisHop) GetHopOk() (*int32, bool)`

GetHopOk returns a tuple with the Hop field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHop

`func (o *EndpointPathVisHop) SetHop(v int32)`

SetHop sets Hop field to given value.

### HasHop

`func (o *EndpointPathVisHop) HasHop() bool`

HasHop returns a boolean if a field has been set.


### GetIpAddress

`func (o *EndpointPathVisHop) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *EndpointPathVisHop) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *EndpointPathVisHop) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *EndpointPathVisHop) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetPrefix

`func (o *EndpointPathVisHop) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *EndpointPathVisHop) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *EndpointPathVisHop) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *EndpointPathVisHop) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetRdns

`func (o *EndpointPathVisHop) GetRdns() string`

GetRdns returns the Rdns field if non-nil, zero value otherwise.

### GetRdnsOk

`func (o *EndpointPathVisHop) GetRdnsOk() (*string, bool)`

GetRdnsOk returns a tuple with the Rdns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRdns

`func (o *EndpointPathVisHop) SetRdns(v string)`

SetRdns sets Rdns field to given value.

### HasRdns

`func (o *EndpointPathVisHop) HasRdns() bool`

HasRdns returns a boolean if a field has been set.


### GetNetwork

`func (o *EndpointPathVisHop) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *EndpointPathVisHop) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *EndpointPathVisHop) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *EndpointPathVisHop) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetResponseTime

`func (o *EndpointPathVisHop) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *EndpointPathVisHop) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *EndpointPathVisHop) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *EndpointPathVisHop) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetLocation

`func (o *EndpointPathVisHop) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *EndpointPathVisHop) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *EndpointPathVisHop) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *EndpointPathVisHop) HasLocation() bool`

HasLocation returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


