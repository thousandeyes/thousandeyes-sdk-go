# ApiRequestAssertion

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to [**ApiRequestAssertionName**](ApiRequestAssertionName.md) |  | [optional] 
**Operator** | Pointer to [**ApiRequestAssertionOperator**](ApiRequestAssertionOperator.md) |  | [optional] 
**Value** | Pointer to **string** | The value of the assertion. If name &#x3D; &#x60;status-code&#x60;, the status code to assert. If name &#x3D; &#x60;response-body&#x60;, the lookup value to assert. | [optional] 

## Methods

### NewApiRequestAssertion

`func NewApiRequestAssertion() *ApiRequestAssertion`

NewApiRequestAssertion instantiates a new ApiRequestAssertion object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiRequestAssertionWithDefaults

`func NewApiRequestAssertionWithDefaults() *ApiRequestAssertion`

NewApiRequestAssertionWithDefaults instantiates a new ApiRequestAssertion object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *ApiRequestAssertion) GetName() ApiRequestAssertionName`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiRequestAssertion) GetNameOk() (*ApiRequestAssertionName, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiRequestAssertion) SetName(v ApiRequestAssertionName)`

SetName sets Name field to given value.

### HasName

`func (o *ApiRequestAssertion) HasName() bool`

HasName returns a boolean if a field has been set.


### GetOperator

`func (o *ApiRequestAssertion) GetOperator() ApiRequestAssertionOperator`

GetOperator returns the Operator field if non-nil, zero value otherwise.

### GetOperatorOk

`func (o *ApiRequestAssertion) GetOperatorOk() (*ApiRequestAssertionOperator, bool)`

GetOperatorOk returns a tuple with the Operator field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperator

`func (o *ApiRequestAssertion) SetOperator(v ApiRequestAssertionOperator)`

SetOperator sets Operator field to given value.

### HasOperator

`func (o *ApiRequestAssertion) HasOperator() bool`

HasOperator returns a boolean if a field has been set.


### GetValue

`func (o *ApiRequestAssertion) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApiRequestAssertion) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApiRequestAssertion) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApiRequestAssertion) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


