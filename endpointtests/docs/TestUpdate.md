# TestUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**IsEnabled** | Pointer to **bool** | Indicates if test is enabled. | [optional] [default to true]
**TcpProbeMode** | Pointer to [**TestProbeMode**](TestProbeMode.md) |  | [optional] [default to "auto"]

## Methods

### NewTestUpdate

`func NewTestUpdate() *TestUpdate`

NewTestUpdate instantiates a new TestUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestUpdateWithDefaults

`func NewTestUpdateWithDefaults() *TestUpdate`

NewTestUpdateWithDefaults instantiates a new TestUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *TestUpdate) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *TestUpdate) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *TestUpdate) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *TestUpdate) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetTestName

`func (o *TestUpdate) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *TestUpdate) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *TestUpdate) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *TestUpdate) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetProtocol

`func (o *TestUpdate) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *TestUpdate) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *TestUpdate) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *TestUpdate) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetIsEnabled

`func (o *TestUpdate) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *TestUpdate) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *TestUpdate) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *TestUpdate) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *TestUpdate) GetTcpProbeMode() TestProbeMode`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *TestUpdate) GetTcpProbeModeOk() (*TestProbeMode, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *TestUpdate) SetTcpProbeMode(v TestProbeMode)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *TestUpdate) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


