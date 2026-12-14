# TcpConnect

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Rtt** | Pointer to **float64** | Represents the number of milliseconds required to establish TCP connectivity with the target | [optional] [readonly] 
**ErrorCode** | Pointer to **string** | Only present when there is an error | [optional] [readonly] 
**Error** | Pointer to **string** | Only present when there is an error | [optional] [readonly] 
**InfoFlags** | Pointer to **[]string** |  | [optional] [readonly] 

## Methods

### NewTcpConnect

`func NewTcpConnect() *TcpConnect`

NewTcpConnect instantiates a new TcpConnect object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTcpConnectWithDefaults

`func NewTcpConnectWithDefaults() *TcpConnect`

NewTcpConnectWithDefaults instantiates a new TcpConnect object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRtt

`func (o *TcpConnect) GetRtt() float64`

GetRtt returns the Rtt field if non-nil, zero value otherwise.

### GetRttOk

`func (o *TcpConnect) GetRttOk() (*float64, bool)`

GetRttOk returns a tuple with the Rtt field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRtt

`func (o *TcpConnect) SetRtt(v float64)`

SetRtt sets Rtt field to given value.

### HasRtt

`func (o *TcpConnect) HasRtt() bool`

HasRtt returns a boolean if a field has been set.


### GetErrorCode

`func (o *TcpConnect) GetErrorCode() string`

GetErrorCode returns the ErrorCode field if non-nil, zero value otherwise.

### GetErrorCodeOk

`func (o *TcpConnect) GetErrorCodeOk() (*string, bool)`

GetErrorCodeOk returns a tuple with the ErrorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCode

`func (o *TcpConnect) SetErrorCode(v string)`

SetErrorCode sets ErrorCode field to given value.

### HasErrorCode

`func (o *TcpConnect) HasErrorCode() bool`

HasErrorCode returns a boolean if a field has been set.


### GetError

`func (o *TcpConnect) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *TcpConnect) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *TcpConnect) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *TcpConnect) HasError() bool`

HasError returns a boolean if a field has been set.


### GetInfoFlags

`func (o *TcpConnect) GetInfoFlags() []string`

GetInfoFlags returns the InfoFlags field if non-nil, zero value otherwise.

### GetInfoFlagsOk

`func (o *TcpConnect) GetInfoFlagsOk() ([]string, bool)`

GetInfoFlagsOk returns a tuple with the InfoFlags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInfoFlags

`func (o *TcpConnect) SetInfoFlags(v []string)`

SetInfoFlags sets InfoFlags field to given value.

### HasInfoFlags

`func (o *TcpConnect) HasInfoFlags() bool`

HasInfoFlags returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


