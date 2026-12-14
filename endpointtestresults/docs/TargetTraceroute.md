# TargetTraceroute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Destination** | Pointer to **string** | The target IP address. | [optional] [readonly] 
**Error** | Pointer to **string** | Only present when there is an error | [optional] [readonly] 
**InfoFlags** | Pointer to **[]string** |  | [optional] [readonly] 
**InternalErrors** | Pointer to **[]string** |  | [optional] [readonly] 
**Hops** | Pointer to [**[]TracerouteHop**](TracerouteHop.md) |  | [optional] 

## Methods

### NewTargetTraceroute

`func NewTargetTraceroute() *TargetTraceroute`

NewTargetTraceroute instantiates a new TargetTraceroute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTargetTracerouteWithDefaults

`func NewTargetTracerouteWithDefaults() *TargetTraceroute`

NewTargetTracerouteWithDefaults instantiates a new TargetTraceroute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDestination

`func (o *TargetTraceroute) GetDestination() string`

GetDestination returns the Destination field if non-nil, zero value otherwise.

### GetDestinationOk

`func (o *TargetTraceroute) GetDestinationOk() (*string, bool)`

GetDestinationOk returns a tuple with the Destination field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDestination

`func (o *TargetTraceroute) SetDestination(v string)`

SetDestination sets Destination field to given value.

### HasDestination

`func (o *TargetTraceroute) HasDestination() bool`

HasDestination returns a boolean if a field has been set.


### GetError

`func (o *TargetTraceroute) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *TargetTraceroute) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *TargetTraceroute) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *TargetTraceroute) HasError() bool`

HasError returns a boolean if a field has been set.


### GetInfoFlags

`func (o *TargetTraceroute) GetInfoFlags() []string`

GetInfoFlags returns the InfoFlags field if non-nil, zero value otherwise.

### GetInfoFlagsOk

`func (o *TargetTraceroute) GetInfoFlagsOk() ([]string, bool)`

GetInfoFlagsOk returns a tuple with the InfoFlags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfoFlags

`func (o *TargetTraceroute) SetInfoFlags(v []string)`

SetInfoFlags sets InfoFlags field to given value.

### HasInfoFlags

`func (o *TargetTraceroute) HasInfoFlags() bool`

HasInfoFlags returns a boolean if a field has been set.


### GetInternalErrors

`func (o *TargetTraceroute) GetInternalErrors() []string`

GetInternalErrors returns the InternalErrors field if non-nil, zero value otherwise.

### GetInternalErrorsOk

`func (o *TargetTraceroute) GetInternalErrorsOk() ([]string, bool)`

GetInternalErrorsOk returns a tuple with the InternalErrors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInternalErrors

`func (o *TargetTraceroute) SetInternalErrors(v []string)`

SetInternalErrors sets InternalErrors field to given value.

### HasInternalErrors

`func (o *TargetTraceroute) HasInternalErrors() bool`

HasInternalErrors returns a boolean if a field has been set.


### GetHops

`func (o *TargetTraceroute) GetHops() []TracerouteHop`

GetHops returns the Hops field if non-nil, zero value otherwise.

### GetHopsOk

`func (o *TargetTraceroute) GetHopsOk() ([]TracerouteHop, bool)`

GetHopsOk returns a tuple with the Hops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHops

`func (o *TargetTraceroute) SetHops(v []TracerouteHop)`

SetHops sets Hops field to given value.

### HasHops

`func (o *TargetTraceroute) HasHops() bool`

HasHops returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


