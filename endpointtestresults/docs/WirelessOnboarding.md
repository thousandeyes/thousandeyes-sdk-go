# WirelessOnboarding

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Dot11AuthTimeMs** | Pointer to **int64** | Time spent in the initial 802.11 authentication phase, in milliseconds. | [optional] [readonly] 
**Dot11AssocTimeMs** | Pointer to **int64** | Time spent in the 802.11 association phase, in milliseconds. | [optional] [readonly] 
**Dot1xAuthTimeMs** | Pointer to **int64** | Time spent in the 802.1X authentication phase, in milliseconds. | [optional] [readonly] 
**EapolKeyTimeMs** | Pointer to **int64** | Time spent in the four-way EAPOL key handshake, in milliseconds. | [optional] [readonly] 

## Methods

### NewWirelessOnboarding

`func NewWirelessOnboarding() *WirelessOnboarding`

NewWirelessOnboarding instantiates a new WirelessOnboarding object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewWirelessOnboardingWithDefaults

`func NewWirelessOnboardingWithDefaults() *WirelessOnboarding`

NewWirelessOnboardingWithDefaults instantiates a new WirelessOnboarding object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDot11AuthTimeMs

`func (o *WirelessOnboarding) GetDot11AuthTimeMs() int64`

GetDot11AuthTimeMs returns the Dot11AuthTimeMs field if non-nil, zero value otherwise.

### GetDot11AuthTimeMsOk

`func (o *WirelessOnboarding) GetDot11AuthTimeMsOk() (*int64, bool)`

GetDot11AuthTimeMsOk returns a tuple with the Dot11AuthTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDot11AuthTimeMs

`func (o *WirelessOnboarding) SetDot11AuthTimeMs(v int64)`

SetDot11AuthTimeMs sets Dot11AuthTimeMs field to given value.

### HasDot11AuthTimeMs

`func (o *WirelessOnboarding) HasDot11AuthTimeMs() bool`

HasDot11AuthTimeMs returns a boolean if a field has been set.


### GetDot11AssocTimeMs

`func (o *WirelessOnboarding) GetDot11AssocTimeMs() int64`

GetDot11AssocTimeMs returns the Dot11AssocTimeMs field if non-nil, zero value otherwise.

### GetDot11AssocTimeMsOk

`func (o *WirelessOnboarding) GetDot11AssocTimeMsOk() (*int64, bool)`

GetDot11AssocTimeMsOk returns a tuple with the Dot11AssocTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDot11AssocTimeMs

`func (o *WirelessOnboarding) SetDot11AssocTimeMs(v int64)`

SetDot11AssocTimeMs sets Dot11AssocTimeMs field to given value.

### HasDot11AssocTimeMs

`func (o *WirelessOnboarding) HasDot11AssocTimeMs() bool`

HasDot11AssocTimeMs returns a boolean if a field has been set.


### GetDot1xAuthTimeMs

`func (o *WirelessOnboarding) GetDot1xAuthTimeMs() int64`

GetDot1xAuthTimeMs returns the Dot1xAuthTimeMs field if non-nil, zero value otherwise.

### GetDot1xAuthTimeMsOk

`func (o *WirelessOnboarding) GetDot1xAuthTimeMsOk() (*int64, bool)`

GetDot1xAuthTimeMsOk returns a tuple with the Dot1xAuthTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDot1xAuthTimeMs

`func (o *WirelessOnboarding) SetDot1xAuthTimeMs(v int64)`

SetDot1xAuthTimeMs sets Dot1xAuthTimeMs field to given value.

### HasDot1xAuthTimeMs

`func (o *WirelessOnboarding) HasDot1xAuthTimeMs() bool`

HasDot1xAuthTimeMs returns a boolean if a field has been set.


### GetEapolKeyTimeMs

`func (o *WirelessOnboarding) GetEapolKeyTimeMs() int64`

GetEapolKeyTimeMs returns the EapolKeyTimeMs field if non-nil, zero value otherwise.

### GetEapolKeyTimeMsOk

`func (o *WirelessOnboarding) GetEapolKeyTimeMsOk() (*int64, bool)`

GetEapolKeyTimeMsOk returns a tuple with the EapolKeyTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEapolKeyTimeMs

`func (o *WirelessOnboarding) SetEapolKeyTimeMs(v int64)`

SetEapolKeyTimeMs sets EapolKeyTimeMs field to given value.

### HasEapolKeyTimeMs

`func (o *WirelessOnboarding) HasEapolKeyTimeMs() bool`

HasEapolKeyTimeMs returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


