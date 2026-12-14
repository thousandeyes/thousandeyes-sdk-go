# AlertMeta

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Version** | Pointer to **int32** | Indicates the number of times this alert has re-entered the &#39;trigger&#39; state after being suppressed. It starts at 1 and increments whenever a real-time ASW ends and the alert conditions remain active. | [optional] 

## Methods

### NewAlertMeta

`func NewAlertMeta() *AlertMeta`

NewAlertMeta instantiates a new AlertMeta object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertMetaWithDefaults

`func NewAlertMetaWithDefaults() *AlertMeta`

NewAlertMetaWithDefaults instantiates a new AlertMeta object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVersion

`func (o *AlertMeta) GetVersion() int32`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *AlertMeta) GetVersionOk() (*int32, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *AlertMeta) SetVersion(v int32)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *AlertMeta) HasVersion() bool`

HasVersion returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


