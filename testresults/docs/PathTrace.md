# PathTrace

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IpAddress** | Pointer to **string** | IP address of the hop | [optional] [readonly] 
**Mss** | Pointer to **int32** | Maximum segment size in bytes | [optional] [readonly] 
**NumberOfHops** | Pointer to **int32** | Number of hops for path trace to destination | [optional] [readonly] 
**PathId** | Pointer to **string** | Unique ID of path trace | [optional] [readonly] 
**PathMtu** | Pointer to **int32** | MTU sizes on network from agents to the target | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | RTT of the path trace to the destination in milliseconds | [optional] [readonly] 

## Methods

### NewPathTrace

`func NewPathTrace() *PathTrace`

NewPathTrace instantiates a new PathTrace object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathTraceWithDefaults

`func NewPathTraceWithDefaults() *PathTrace`

NewPathTraceWithDefaults instantiates a new PathTrace object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddress

`func (o *PathTrace) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *PathTrace) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *PathTrace) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *PathTrace) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetMss

`func (o *PathTrace) GetMss() int32`

GetMss returns the Mss field if non-nil, zero value otherwise.

### GetMssOk

`func (o *PathTrace) GetMssOk() (*int32, bool)`

GetMssOk returns a tuple with the Mss field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMss

`func (o *PathTrace) SetMss(v int32)`

SetMss sets Mss field to given value.

### HasMss

`func (o *PathTrace) HasMss() bool`

HasMss returns a boolean if a field has been set.


### GetNumberOfHops

`func (o *PathTrace) GetNumberOfHops() int32`

GetNumberOfHops returns the NumberOfHops field if non-nil, zero value otherwise.

### GetNumberOfHopsOk

`func (o *PathTrace) GetNumberOfHopsOk() (*int32, bool)`

GetNumberOfHopsOk returns a tuple with the NumberOfHops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfHops

`func (o *PathTrace) SetNumberOfHops(v int32)`

SetNumberOfHops sets NumberOfHops field to given value.

### HasNumberOfHops

`func (o *PathTrace) HasNumberOfHops() bool`

HasNumberOfHops returns a boolean if a field has been set.


### GetPathId

`func (o *PathTrace) GetPathId() string`

GetPathId returns the PathId field if non-nil, zero value otherwise.

### GetPathIdOk

`func (o *PathTrace) GetPathIdOk() (*string, bool)`

GetPathIdOk returns a tuple with the PathId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathId

`func (o *PathTrace) SetPathId(v string)`

SetPathId sets PathId field to given value.

### HasPathId

`func (o *PathTrace) HasPathId() bool`

HasPathId returns a boolean if a field has been set.


### GetPathMtu

`func (o *PathTrace) GetPathMtu() int32`

GetPathMtu returns the PathMtu field if non-nil, zero value otherwise.

### GetPathMtuOk

`func (o *PathTrace) GetPathMtuOk() (*int32, bool)`

GetPathMtuOk returns a tuple with the PathMtu field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathMtu

`func (o *PathTrace) SetPathMtu(v int32)`

SetPathMtu sets PathMtu field to given value.

### HasPathMtu

`func (o *PathTrace) HasPathMtu() bool`

HasPathMtu returns a boolean if a field has been set.


### GetResponseTime

`func (o *PathTrace) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *PathTrace) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *PathTrace) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *PathTrace) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


