# EndpointWirelessConnectionFailure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to [**EndpointWirelessConnectionFailureType**](EndpointWirelessConnectionFailureType.md) |  | [optional] 
**Context** | Pointer to **NullableString** | Additional context for the wireless connection failure. | [optional] [readonly] 
**Code** | Pointer to **NullableInt64** | Wireless connection failure code. | [optional] [readonly] 

## Methods

### NewEndpointWirelessConnectionFailure

`func NewEndpointWirelessConnectionFailure() *EndpointWirelessConnectionFailure`

NewEndpointWirelessConnectionFailure instantiates a new EndpointWirelessConnectionFailure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointWirelessConnectionFailureWithDefaults

`func NewEndpointWirelessConnectionFailureWithDefaults() *EndpointWirelessConnectionFailure`

NewEndpointWirelessConnectionFailureWithDefaults instantiates a new EndpointWirelessConnectionFailure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *EndpointWirelessConnectionFailure) GetType() EndpointWirelessConnectionFailureType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *EndpointWirelessConnectionFailure) GetTypeOk() (*EndpointWirelessConnectionFailureType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *EndpointWirelessConnectionFailure) SetType(v EndpointWirelessConnectionFailureType)`

SetType sets Type field to given value.

### HasType

`func (o *EndpointWirelessConnectionFailure) HasType() bool`

HasType returns a boolean if a field has been set.


### GetContext

`func (o *EndpointWirelessConnectionFailure) GetContext() string`

GetContext returns the Context field if non-nil, zero value otherwise.

### GetContextOk

`func (o *EndpointWirelessConnectionFailure) GetContextOk() (*string, bool)`

GetContextOk returns a tuple with the Context field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetContext

`func (o *EndpointWirelessConnectionFailure) SetContext(v string)`

SetContext sets Context field to given value.

### HasContext

`func (o *EndpointWirelessConnectionFailure) HasContext() bool`

HasContext returns a boolean if a field has been set.

### SetContextNil

`func (o *EndpointWirelessConnectionFailure) SetContextNil()`

SetContextNil sets the value for Context to be an explicit nil

### UnsetContext

`func (o *EndpointWirelessConnectionFailure) UnsetContext()`

UnsetContext ensures that no value is present for Context, not even an explicit nil

### GetCode

`func (o *EndpointWirelessConnectionFailure) GetCode() int64`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *EndpointWirelessConnectionFailure) GetCodeOk() (*int64, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *EndpointWirelessConnectionFailure) SetCode(v int64)`

SetCode sets Code field to given value.

### HasCode

`func (o *EndpointWirelessConnectionFailure) HasCode() bool`

HasCode returns a boolean if a field has been set.

### SetCodeNil

`func (o *EndpointWirelessConnectionFailure) SetCodeNil()`

SetCodeNil sets the value for Code to be an explicit nil

### UnsetCode

`func (o *EndpointWirelessConnectionFailure) UnsetCode()`

UnsetCode ensures that no value is present for Code, not even an explicit nil


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


