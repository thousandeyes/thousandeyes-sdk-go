# ScalableWidget

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MinScale** | Pointer to **float32** | Minimum scale configured in the widget. | [optional] 
**MaxScale** | Pointer to **float32** | Maximum scale configured in the widget. | [optional] 
**Unit** | Pointer to [**ApiWidgetFixedYScalePrefix**](ApiWidgetFixedYScalePrefix.md) |  | [optional] 

## Methods

### NewScalableWidget

`func NewScalableWidget() *ScalableWidget`

NewScalableWidget instantiates a new ScalableWidget object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewScalableWidgetWithDefaults

`func NewScalableWidgetWithDefaults() *ScalableWidget`

NewScalableWidgetWithDefaults instantiates a new ScalableWidget object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMinScale

`func (o *ScalableWidget) GetMinScale() float32`

GetMinScale returns the MinScale field if non-nil, zero value otherwise.

### GetMinScaleOk

`func (o *ScalableWidget) GetMinScaleOk() (*float32, bool)`

GetMinScaleOk returns a tuple with the MinScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinScale

`func (o *ScalableWidget) SetMinScale(v float32)`

SetMinScale sets MinScale field to given value.

### HasMinScale

`func (o *ScalableWidget) HasMinScale() bool`

HasMinScale returns a boolean if a field has been set.


### GetMaxScale

`func (o *ScalableWidget) GetMaxScale() float32`

GetMaxScale returns the MaxScale field if non-nil, zero value otherwise.

### GetMaxScaleOk

`func (o *ScalableWidget) GetMaxScaleOk() (*float32, bool)`

GetMaxScaleOk returns a tuple with the MaxScale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaxScale

`func (o *ScalableWidget) SetMaxScale(v float32)`

SetMaxScale sets MaxScale field to given value.

### HasMaxScale

`func (o *ScalableWidget) HasMaxScale() bool`

HasMaxScale returns a boolean if a field has been set.


### GetUnit

`func (o *ScalableWidget) GetUnit() ApiWidgetFixedYScalePrefix`

GetUnit returns the Unit field if non-nil, zero value otherwise.

### GetUnitOk

`func (o *ScalableWidget) GetUnitOk() (*ApiWidgetFixedYScalePrefix, bool)`

GetUnitOk returns a tuple with the Unit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnit

`func (o *ScalableWidget) SetUnit(v ApiWidgetFixedYScalePrefix)`

SetUnit sets Unit field to given value.

### HasUnit

`func (o *ScalableWidget) HasUnit() bool`

HasUnit returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


