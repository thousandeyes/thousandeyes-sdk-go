# BatteryMetrics

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BatteryHealthNormalizedPercent** | Pointer to **float64** | Battery health as a normalized percentage (0-1). | [optional] 
**BatteryLevel** | [**BatteryLevel**](BatteryLevel.md) |  | 
**BatteryLevelNormalizedPercent** | **float64** | Battery level as a normalized percentage (0-1). | 

## Methods

### NewBatteryMetrics

`func NewBatteryMetrics(batteryLevel BatteryLevel, batteryLevelNormalizedPercent float64) *BatteryMetrics`

NewBatteryMetrics instantiates a new BatteryMetrics object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBatteryMetricsWithDefaults

`func NewBatteryMetricsWithDefaults() *BatteryMetrics`

NewBatteryMetricsWithDefaults instantiates a new BatteryMetrics object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBatteryHealthNormalizedPercent

`func (o *BatteryMetrics) GetBatteryHealthNormalizedPercent() float64`

GetBatteryHealthNormalizedPercent returns the BatteryHealthNormalizedPercent field if non-nil, zero value otherwise.

### GetBatteryHealthNormalizedPercentOk

`func (o *BatteryMetrics) GetBatteryHealthNormalizedPercentOk() (*float64, bool)`

GetBatteryHealthNormalizedPercentOk returns a tuple with the BatteryHealthNormalizedPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryHealthNormalizedPercent

`func (o *BatteryMetrics) SetBatteryHealthNormalizedPercent(v float64)`

SetBatteryHealthNormalizedPercent sets BatteryHealthNormalizedPercent field to given value.

### HasBatteryHealthNormalizedPercent

`func (o *BatteryMetrics) HasBatteryHealthNormalizedPercent() bool`

HasBatteryHealthNormalizedPercent returns a boolean if a field has been set.


### GetBatteryLevel

`func (o *BatteryMetrics) GetBatteryLevel() BatteryLevel`

GetBatteryLevel returns the BatteryLevel field if non-nil, zero value otherwise.

### GetBatteryLevelOk

`func (o *BatteryMetrics) GetBatteryLevelOk() (*BatteryLevel, bool)`

GetBatteryLevelOk returns a tuple with the BatteryLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryLevel

`func (o *BatteryMetrics) SetBatteryLevel(v BatteryLevel)`

SetBatteryLevel sets BatteryLevel field to given value.


### GetBatteryLevelNormalizedPercent

`func (o *BatteryMetrics) GetBatteryLevelNormalizedPercent() float64`

GetBatteryLevelNormalizedPercent returns the BatteryLevelNormalizedPercent field if non-nil, zero value otherwise.

### GetBatteryLevelNormalizedPercentOk

`func (o *BatteryMetrics) GetBatteryLevelNormalizedPercentOk() (*float64, bool)`

GetBatteryLevelNormalizedPercentOk returns a tuple with the BatteryLevelNormalizedPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatteryLevelNormalizedPercent

`func (o *BatteryMetrics) SetBatteryLevelNormalizedPercent(v float64)`

SetBatteryLevelNormalizedPercent sets BatteryLevelNormalizedPercent field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


