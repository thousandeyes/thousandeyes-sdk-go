# LocalNetworksThresholdFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to [**LocalNetworksThresholdFilterName**](LocalNetworksThresholdFilterName.md) |  | [optional] 
**Value** | Pointer to **float64** | The threshold value. | [optional] 
**Operator** | Pointer to [**ThresholdFilterOperator**](ThresholdFilterOperator.md) |  | [optional] 

## Methods

### NewLocalNetworksThresholdFilter

`func NewLocalNetworksThresholdFilter() *LocalNetworksThresholdFilter`

NewLocalNetworksThresholdFilter instantiates a new LocalNetworksThresholdFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalNetworksThresholdFilterWithDefaults

`func NewLocalNetworksThresholdFilterWithDefaults() *LocalNetworksThresholdFilter`

NewLocalNetworksThresholdFilterWithDefaults instantiates a new LocalNetworksThresholdFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *LocalNetworksThresholdFilter) GetName() LocalNetworksThresholdFilterName`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *LocalNetworksThresholdFilter) GetNameOk() (*LocalNetworksThresholdFilterName, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *LocalNetworksThresholdFilter) SetName(v LocalNetworksThresholdFilterName)`

SetName sets Name field to given value.

### HasName

`func (o *LocalNetworksThresholdFilter) HasName() bool`

HasName returns a boolean if a field has been set.


### GetValue

`func (o *LocalNetworksThresholdFilter) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *LocalNetworksThresholdFilter) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *LocalNetworksThresholdFilter) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *LocalNetworksThresholdFilter) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetOperator

`func (o *LocalNetworksThresholdFilter) GetOperator() ThresholdFilterOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *LocalNetworksThresholdFilter) GetOperatorOk() (*ThresholdFilterOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *LocalNetworksThresholdFilter) SetOperator(v ThresholdFilterOperator)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *LocalNetworksThresholdFilter) HasOperator() bool`

HasOperator returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


