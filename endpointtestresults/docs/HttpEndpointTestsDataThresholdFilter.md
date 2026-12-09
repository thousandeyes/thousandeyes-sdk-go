# HttpEndpointTestsDataThresholdFilter

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to [**HttpThresholdFilterName**](HttpThresholdFilterName.md) |  | [optional] 
**Value** | Pointer to **float64** | The threshold value. | [optional] 
**Operator** | Pointer to [**ThresholdFilterOperator**](ThresholdFilterOperator.md) |  | [optional] 

## Methods

### NewHttpEndpointTestsDataThresholdFilter

`func NewHttpEndpointTestsDataThresholdFilter() *HttpEndpointTestsDataThresholdFilter`

NewHttpEndpointTestsDataThresholdFilter instantiates a new HttpEndpointTestsDataThresholdFilter object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewHttpEndpointTestsDataThresholdFilterWithDefaults

`func NewHttpEndpointTestsDataThresholdFilterWithDefaults() *HttpEndpointTestsDataThresholdFilter`

NewHttpEndpointTestsDataThresholdFilterWithDefaults instantiates a new HttpEndpointTestsDataThresholdFilter object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *HttpEndpointTestsDataThresholdFilter) GetName() HttpThresholdFilterName`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *HttpEndpointTestsDataThresholdFilter) GetNameOk() (*HttpThresholdFilterName, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *HttpEndpointTestsDataThresholdFilter) SetName(v HttpThresholdFilterName)`

SetName sets Name field to given value.

### HasName

`func (o *HttpEndpointTestsDataThresholdFilter) HasName() bool`

HasName returns a boolean if a field has been set.


### GetValue

`func (o *HttpEndpointTestsDataThresholdFilter) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *HttpEndpointTestsDataThresholdFilter) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *HttpEndpointTestsDataThresholdFilter) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *HttpEndpointTestsDataThresholdFilter) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetOperator

`func (o *HttpEndpointTestsDataThresholdFilter) GetOperator() ThresholdFilterOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *HttpEndpointTestsDataThresholdFilter) GetOperatorOk() (*ThresholdFilterOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *HttpEndpointTestsDataThresholdFilter) SetOperator(v ThresholdFilterOperator)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *HttpEndpointTestsDataThresholdFilter) HasOperator() bool`

HasOperator returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


