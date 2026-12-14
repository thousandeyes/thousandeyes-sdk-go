# DynamicBaseEndpointTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Application** | Pointer to **string** | Which supported application to monitor, can be one of &#x60;webex&#x60;, &#x60;zoom&#x60;, &#x60;microsoft-teams&#x60;. | [optional] 
**Protocol** | Pointer to [**EndpointTestResultProtocol**](EndpointTestResultProtocol.md) |  | [optional] [default to "unknown"]
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**UdpProbeMode** | Pointer to [**UdpProbeModeResponse**](UdpProbeModeResponse.md) |  | [optional] [default to "unknown"]
**Webex** | Pointer to [**DynamicEndpointTestWebex**](DynamicEndpointTestWebex.md) |  | [optional] 

## Methods

### NewDynamicBaseEndpointTestResult

`func NewDynamicBaseEndpointTestResult() *DynamicBaseEndpointTestResult`

NewDynamicBaseEndpointTestResult instantiates a new DynamicBaseEndpointTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDynamicBaseEndpointTestResultWithDefaults

`func NewDynamicBaseEndpointTestResultWithDefaults() *DynamicBaseEndpointTestResult`

NewDynamicBaseEndpointTestResultWithDefaults instantiates a new DynamicBaseEndpointTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApplication

`func (o *DynamicBaseEndpointTestResult) GetApplication() string`

GetApplication returns the Application field if non-nil, zero value otherwise.

### GetApplicationOk

`func (o *DynamicBaseEndpointTestResult) GetApplicationOk() (*string, bool)`

GetApplicationOk returns a tuple with the Application field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApplication

`func (o *DynamicBaseEndpointTestResult) SetApplication(v string)`

SetApplication sets Application field to given value.

### HasApplication

`func (o *DynamicBaseEndpointTestResult) HasApplication() bool`

HasApplication returns a boolean if a field has been set.


### GetProtocol

`func (o *DynamicBaseEndpointTestResult) GetProtocol() EndpointTestResultProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *DynamicBaseEndpointTestResult) GetProtocolOk() (*EndpointTestResultProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *DynamicBaseEndpointTestResult) SetProtocol(v EndpointTestResultProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *DynamicBaseEndpointTestResult) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *DynamicBaseEndpointTestResult) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *DynamicBaseEndpointTestResult) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *DynamicBaseEndpointTestResult) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *DynamicBaseEndpointTestResult) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetUdpProbeMode

`func (o *DynamicBaseEndpointTestResult) GetUdpProbeMode() UdpProbeModeResponse`

GetUdpProbeMode returns the UdpProbeMode field if non-nil, zero value otherwise.

### GetUdpProbeModeOk

`func (o *DynamicBaseEndpointTestResult) GetUdpProbeModeOk() (*UdpProbeModeResponse, bool)`

GetUdpProbeModeOk returns a tuple with the UdpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUdpProbeMode

`func (o *DynamicBaseEndpointTestResult) SetUdpProbeMode(v UdpProbeModeResponse)`

SetUdpProbeMode sets UdpProbeMode field to given value.

### HasUdpProbeMode

`func (o *DynamicBaseEndpointTestResult) HasUdpProbeMode() bool`

HasUdpProbeMode returns a boolean if a field has been set.


### GetWebex

`func (o *DynamicBaseEndpointTestResult) GetWebex() DynamicEndpointTestWebex`

GetWebex returns the Webex field if non-nil, zero value otherwise.

### GetWebexOk

`func (o *DynamicBaseEndpointTestResult) GetWebexOk() (*DynamicEndpointTestWebex, bool)`

GetWebexOk returns a tuple with the Webex field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebex

`func (o *DynamicBaseEndpointTestResult) SetWebex(v DynamicEndpointTestWebex)`

SetWebex sets Webex field to given value.

### HasWebex

`func (o *DynamicBaseEndpointTestResult) HasWebex() bool`

HasWebex returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


