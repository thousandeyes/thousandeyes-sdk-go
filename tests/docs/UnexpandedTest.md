# UnexpandedTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**AlertsEnabled** | Pointer to **bool** | Indicates if alerts are enabled. | [optional] 
**Enabled** | Pointer to **bool** | Test is enabled. | [optional] [default to true]

## Methods

### NewUnexpandedTest

`func NewUnexpandedTest() *UnexpandedTest`

NewUnexpandedTest instantiates a new UnexpandedTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUnexpandedTestWithDefaults

`func NewUnexpandedTestWithDefaults() *UnexpandedTest`

NewUnexpandedTestWithDefaults instantiates a new UnexpandedTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *UnexpandedTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *UnexpandedTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *UnexpandedTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *UnexpandedTest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetAlertsEnabled

`func (o *UnexpandedTest) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *UnexpandedTest) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *UnexpandedTest) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *UnexpandedTest) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetEnabled

`func (o *UnexpandedTest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *UnexpandedTest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *UnexpandedTest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *UnexpandedTest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


