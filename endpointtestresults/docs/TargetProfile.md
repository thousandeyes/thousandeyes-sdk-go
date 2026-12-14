# TargetProfile

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RemotePort** | Pointer to **int32** | The remote port of a network flow towards the target. | [optional] [readonly] 
**RemoteIpAddress** | Pointer to **string** | The remote IP address of a network flow towards the target. | [optional] [readonly] 
**Protocol** | Pointer to [**TestProtocol**](TestProtocol.md) |  | [optional] [default to "tcp"]

## Methods

### NewTargetProfile

`func NewTargetProfile() *TargetProfile`

NewTargetProfile instantiates a new TargetProfile object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTargetProfileWithDefaults

`func NewTargetProfileWithDefaults() *TargetProfile`

NewTargetProfileWithDefaults instantiates a new TargetProfile object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRemotePort

`func (o *TargetProfile) GetRemotePort() int32`

GetRemotePort returns the RemotePort field if non-nil, zero value otherwise.

### GetRemotePortOk

`func (o *TargetProfile) GetRemotePortOk() (*int32, bool)`

GetRemotePortOk returns a tuple with the RemotePort field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemotePort

`func (o *TargetProfile) SetRemotePort(v int32)`

SetRemotePort sets RemotePort field to given value.

### HasRemotePort

`func (o *TargetProfile) HasRemotePort() bool`

HasRemotePort returns a boolean if a field has been set.


### GetRemoteIpAddress

`func (o *TargetProfile) GetRemoteIpAddress() string`

GetRemoteIpAddress returns the RemoteIpAddress field if non-nil, zero value otherwise.

### GetRemoteIpAddressOk

`func (o *TargetProfile) GetRemoteIpAddressOk() (*string, bool)`

GetRemoteIpAddressOk returns a tuple with the RemoteIpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoteIpAddress

`func (o *TargetProfile) SetRemoteIpAddress(v string)`

SetRemoteIpAddress sets RemoteIpAddress field to given value.

### HasRemoteIpAddress

`func (o *TargetProfile) HasRemoteIpAddress() bool`

HasRemoteIpAddress returns a boolean if a field has been set.


### GetProtocol

`func (o *TargetProfile) GetProtocol() TestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *TargetProfile) GetProtocolOk() (*TestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *TargetProfile) SetProtocol(v TestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *TargetProfile) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


