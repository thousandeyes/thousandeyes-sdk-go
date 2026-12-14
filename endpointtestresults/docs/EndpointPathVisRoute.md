# EndpointPathVisRoute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PathId** | Pointer to **string** | Unique ID of path trace. | [optional] [readonly] 
**Protocol** | Pointer to [**EndpointTestResultProtocol**](EndpointTestResultProtocol.md) |  | [optional] [default to "unknown"]
**TcpPathTraceMode** | Pointer to [**TcpPathTraceModeResponse**](TcpPathTraceModeResponse.md) |  | [optional] [default to "auto"]
**UdpPathTraceMode** | Pointer to [**UdpPathTraceModeResponse**](UdpPathTraceModeResponse.md) |  | [optional] [default to "unknown"]
**Hops** | Pointer to [**[]EndpointPathVisHop**](EndpointPathVisHop.md) | Array of hop objects indicating each step in the traceroute. | [optional] 

## Methods

### NewEndpointPathVisRoute

`func NewEndpointPathVisRoute() *EndpointPathVisRoute`

NewEndpointPathVisRoute instantiates a new EndpointPathVisRoute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointPathVisRouteWithDefaults

`func NewEndpointPathVisRouteWithDefaults() *EndpointPathVisRoute`

NewEndpointPathVisRouteWithDefaults instantiates a new EndpointPathVisRoute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPathId

`func (o *EndpointPathVisRoute) GetPathId() string`

GetPathId returns the PathId field if non-nil, zero value otherwise.

### GetPathIdOk

`func (o *EndpointPathVisRoute) GetPathIdOk() (*string, bool)`

GetPathIdOk returns a tuple with the PathId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathId

`func (o *EndpointPathVisRoute) SetPathId(v string)`

SetPathId sets PathId field to given value.

### HasPathId

`func (o *EndpointPathVisRoute) HasPathId() bool`

HasPathId returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointPathVisRoute) GetProtocol() EndpointTestResultProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointPathVisRoute) GetProtocolOk() (*EndpointTestResultProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointPathVisRoute) SetProtocol(v EndpointTestResultProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointPathVisRoute) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetTcpPathTraceMode

`func (o *EndpointPathVisRoute) GetTcpPathTraceMode() TcpPathTraceModeResponse`

GetTcpPathTraceMode returns the TcpPathTraceMode field if non-nil, zero value otherwise.

### GetTcpPathTraceModeOk

`func (o *EndpointPathVisRoute) GetTcpPathTraceModeOk() (*TcpPathTraceModeResponse, bool)`

GetTcpPathTraceModeOk returns a tuple with the TcpPathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpPathTraceMode

`func (o *EndpointPathVisRoute) SetTcpPathTraceMode(v TcpPathTraceModeResponse)`

SetTcpPathTraceMode sets TcpPathTraceMode field to given value.

### HasTcpPathTraceMode

`func (o *EndpointPathVisRoute) HasTcpPathTraceMode() bool`

HasTcpPathTraceMode returns a boolean if a field has been set.


### GetUdpPathTraceMode

`func (o *EndpointPathVisRoute) GetUdpPathTraceMode() UdpPathTraceModeResponse`

GetUdpPathTraceMode returns the UdpPathTraceMode field if non-nil, zero value otherwise.

### GetUdpPathTraceModeOk

`func (o *EndpointPathVisRoute) GetUdpPathTraceModeOk() (*UdpPathTraceModeResponse, bool)`

GetUdpPathTraceModeOk returns a tuple with the UdpPathTraceMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUdpPathTraceMode

`func (o *EndpointPathVisRoute) SetUdpPathTraceMode(v UdpPathTraceModeResponse)`

SetUdpPathTraceMode sets UdpPathTraceMode field to given value.

### HasUdpPathTraceMode

`func (o *EndpointPathVisRoute) HasUdpPathTraceMode() bool`

HasUdpPathTraceMode returns a boolean if a field has been set.


### GetHops

`func (o *EndpointPathVisRoute) GetHops() []EndpointPathVisHop`

GetHops returns the Hops field if non-nil, zero value otherwise.

### GetHopsOk

`func (o *EndpointPathVisRoute) GetHopsOk() ([]EndpointPathVisHop, bool)`

GetHopsOk returns a tuple with the Hops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHops

`func (o *EndpointPathVisRoute) SetHops(v []EndpointPathVisHop)`

SetHops sets Hops field to given value.

### HasHops

`func (o *EndpointPathVisRoute) HasHops() bool`

HasHops returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


