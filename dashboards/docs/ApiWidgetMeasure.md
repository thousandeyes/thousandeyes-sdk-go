# ApiWidgetMeasure

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | Pointer to [**WidgetMeasureType**](WidgetMeasureType.md) |  | [optional] 
**PercentileValue** | Pointer to **float32** | The percentile value to use when &#x60;type &#x3D;&#x3D; NTH_PERCENTILE&#x60;. | [optional] 

## Methods

### NewApiWidgetMeasure

`func NewApiWidgetMeasure() *ApiWidgetMeasure`

NewApiWidgetMeasure instantiates a new ApiWidgetMeasure object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiWidgetMeasureWithDefaults

`func NewApiWidgetMeasureWithDefaults() *ApiWidgetMeasure`

NewApiWidgetMeasureWithDefaults instantiates a new ApiWidgetMeasure object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *ApiWidgetMeasure) GetType() WidgetMeasureType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ApiWidgetMeasure) GetTypeOk() (*WidgetMeasureType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ApiWidgetMeasure) SetType(v WidgetMeasureType)`

SetType sets Type field to given value.

### HasType

`func (o *ApiWidgetMeasure) HasType() bool`

HasType returns a boolean if a field has been set.


### GetPercentileValue

`func (o *ApiWidgetMeasure) GetPercentileValue() float32`

GetPercentileValue returns the PercentileValue field if non-nil, zero value otherwise.

### GetPercentileValueOk

`func (o *ApiWidgetMeasure) GetPercentileValueOk() (*float32, bool)`

GetPercentileValueOk returns a tuple with the PercentileValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPercentileValue

`func (o *ApiWidgetMeasure) SetPercentileValue(v float32)`

SetPercentileValue sets PercentileValue field to given value.

### HasPercentileValue

`func (o *ApiWidgetMeasure) HasPercentileValue() bool`

HasPercentileValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


