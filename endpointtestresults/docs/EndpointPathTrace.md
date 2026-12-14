# EndpointPathTrace

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IpAddress** | Pointer to **string** | IP address of the hop destination. | [optional] [readonly] 
**NumberOfHops** | Pointer to **int32** | Number of hops for path trace to destination. | [optional] [readonly] 
**Protocol** | Pointer to [**EndpointTestResultProtocol**](EndpointTestResultProtocol.md) |  | [optional] [default to "unknown"]
**TcpPathTraceMode** | Pointer to [**TcpPathTraceModeResponse**](TcpPathTraceModeResponse.md) |  | [optional] [default to "auto"]
**UdpPathTraceMode** | Pointer to [**UdpPathTraceModeResponse**](UdpPathTraceModeResponse.md) |  | [optional] [default to "unknown"]
**PathId** | Pointer to **string** | Unique ID of path trace. | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | RTT of the path trace to the destination in milliseconds. | [optional] [readonly] 

## Methods

### NewEndpointPathTrace

`func NewEndpointPathTrace() *EndpointPathTrace`

NewEndpointPathTrace instantiates a new EndpointPathTrace object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointPathTraceWithDefaults

`func NewEndpointPathTraceWithDefaults() *EndpointPathTrace`

NewEndpointPathTraceWithDefaults instantiates a new EndpointPathTrace object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddress

`func (o *EndpointPathTrace) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *EndpointPathTrace) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *EndpointPathTrace) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *EndpointPathTrace) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetNumberOfHops

`func (o *EndpointPathTrace) GetNumberOfHops() int32`

GetNumberOfHops returns the NumberOfHops field if non-nil, zero value otherwise.

### GetNumberOfHopsOk

`func (o *EndpointPathTrace) GetNumberOfHopsOk() (*int32, bool)`

GetNumberOfHopsOk returns a tuple with the NumberOfHops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfHops

`func (o *EndpointPathTrace) SetNumberOfHops(v int32)`

SetNumberOfHops sets NumberOfHops field to given value.

### HasNumberOfHops

`func (o *EndpointPathTrace) HasNumberOfHops() bool`

HasNumberOfHops returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointPathTrace) GetProtocol() EndpointTestResultProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointPathTrace) GetProtocolOk() (*EndpointTestResultProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointPathTrace) SetProtocol(v EndpointTestResultProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointPathTrace) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetTcpPathTraceMode

`func (o *EndpointPathTrace) GetTcpPathTraceMode() TcpPathTraceModeResponse`

GetTcpPathTraceMode returns the TcpPathTraceMode field if non-nil, zero value otherwise.

### GetTcpPathTraceModeOk

`func (o *EndpointPathTrace) GetTcpPathTraceModeOk() (*TcpPathTraceModeResponse, bool)`

GetTcpPathTraceModeOk returns a tuple with the TcpPathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpPathTraceMode

`func (o *EndpointPathTrace) SetTcpPathTraceMode(v TcpPathTraceModeResponse)`

SetTcpPathTraceMode sets TcpPathTraceMode field to given value.

### HasTcpPathTraceMode

`func (o *EndpointPathTrace) HasTcpPathTraceMode() bool`

HasTcpPathTraceMode returns a boolean if a field has been set.


### GetUdpPathTraceMode

`func (o *EndpointPathTrace) GetUdpPathTraceMode() UdpPathTraceModeResponse`

GetUdpPathTraceMode returns the UdpPathTraceMode field if non-nil, zero value otherwise.

### GetUdpPathTraceModeOk

`func (o *EndpointPathTrace) GetUdpPathTraceModeOk() (*UdpPathTraceModeResponse, bool)`

GetUdpPathTraceModeOk returns a tuple with the UdpPathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUdpPathTraceMode

`func (o *EndpointPathTrace) SetUdpPathTraceMode(v UdpPathTraceModeResponse)`

SetUdpPathTraceMode sets UdpPathTraceMode field to given value.

### HasUdpPathTraceMode

`func (o *EndpointPathTrace) HasUdpPathTraceMode() bool`

HasUdpPathTraceMode returns a boolean if a field has been set.


### GetPathId

`func (o *EndpointPathTrace) GetPathId() string`

GetPathId returns the PathId field if non-nil, zero value otherwise.

### GetPathIdOk

`func (o *EndpointPathTrace) GetPathIdOk() (*string, bool)`

GetPathIdOk returns a tuple with the PathId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathId

`func (o *EndpointPathTrace) SetPathId(v string)`

SetPathId sets PathId field to given value.

### HasPathId

`func (o *EndpointPathTrace) HasPathId() bool`

HasPathId returns a boolean if a field has been set.


### GetResponseTime

`func (o *EndpointPathTrace) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *EndpointPathTrace) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *EndpointPathTrace) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *EndpointPathTrace) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


