# VpnTraceroute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Destination** | Pointer to **string** | The target IP address. | [optional] [readonly] 
**Error** | Pointer to **string** | Only present when there is an error | [optional] [readonly] 
**InfoFlags** | Pointer to **[]string** |  | [optional] [readonly] 
**InternalErrors** | Pointer to **[]string** |  | [optional] [readonly] 
**Hops** | Pointer to [**[]TracerouteHop**](TracerouteHop.md) |  | [optional] 

## Methods

### NewVpnTraceroute

`func NewVpnTraceroute() *VpnTraceroute`

NewVpnTraceroute instantiates a new VpnTraceroute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVpnTracerouteWithDefaults

`func NewVpnTracerouteWithDefaults() *VpnTraceroute`

NewVpnTracerouteWithDefaults instantiates a new VpnTraceroute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestination

`func (o *VpnTraceroute) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *VpnTraceroute) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *VpnTraceroute) SetDestination(v string)`

SetDestination sets Destination field to given value.

### HasDestination

`func (o *VpnTraceroute) HasDestination() bool`

HasDestination returns a boolean if a field has been set.


### GetError

`func (o *VpnTraceroute) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *VpnTraceroute) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *VpnTraceroute) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *VpnTraceroute) HasError() bool`

HasError returns a boolean if a field has been set.


### GetInfoFlags

`func (o *VpnTraceroute) GetInfoFlags() []string`

GetInfoFlags returns the InfoFlags field if non-nil, zero value otherwise.

### GetInfoFlagsOk

`func (o *VpnTraceroute) GetInfoFlagsOk() ([]string, bool)`

GetInfoFlagsOk returns a tuple with the InfoFlags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfoFlags

`func (o *VpnTraceroute) SetInfoFlags(v []string)`

SetInfoFlags sets InfoFlags field to given value.

### HasInfoFlags

`func (o *VpnTraceroute) HasInfoFlags() bool`

HasInfoFlags returns a boolean if a field has been set.


### GetInternalErrors

`func (o *VpnTraceroute) GetInternalErrors() []string`

GetInternalErrors returns the InternalErrors field if non-nil, zero value otherwise.

### GetInternalErrorsOk

`func (o *VpnTraceroute) GetInternalErrorsOk() ([]string, bool)`

GetInternalErrorsOk returns a tuple with the InternalErrors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternalErrors

`func (o *VpnTraceroute) SetInternalErrors(v []string)`

SetInternalErrors sets InternalErrors field to given value.

### HasInternalErrors

`func (o *VpnTraceroute) HasInternalErrors() bool`

HasInternalErrors returns a boolean if a field has been set.


### GetHops

`func (o *VpnTraceroute) GetHops() []TracerouteHop`

GetHops returns the Hops field if non-nil, zero value otherwise.

### GetHopsOk

`func (o *VpnTraceroute) GetHopsOk() ([]TracerouteHop, bool)`

GetHopsOk returns a tuple with the Hops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHops

`func (o *VpnTraceroute) SetHops(v []TracerouteHop)`

SetHops sets Hops field to given value.

### HasHops

`func (o *VpnTraceroute) HasHops() bool`

HasHops returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


