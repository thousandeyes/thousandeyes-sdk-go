# ApiGraphletPoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**X** | Pointer to **int64** | Timestamp of the data point. | [optional] 
**Y** | Pointer to **float64** | Value of the data point. | [optional] 

## Methods

### NewApiGraphletPoint

`func NewApiGraphletPoint() *ApiGraphletPoint`

NewApiGraphletPoint instantiates a new ApiGraphletPoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiGraphletPointWithDefaults

`func NewApiGraphletPointWithDefaults() *ApiGraphletPoint`

NewApiGraphletPointWithDefaults instantiates a new ApiGraphletPoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetX

`func (o *ApiGraphletPoint) GetX() int64`

GetX returns the X field if non-nil, zero value otherwise.

### GetXOk

`func (o *ApiGraphletPoint) GetXOk() (*int64, bool)`

GetXOk returns a tuple with the X field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetX

`func (o *ApiGraphletPoint) SetX(v int64)`

SetX sets X field to given value.

### HasX

`func (o *ApiGraphletPoint) HasX() bool`

HasX returns a boolean if a field has been set.


### GetY

`func (o *ApiGraphletPoint) GetY() float64`

GetY returns the Y field if non-nil, zero value otherwise.

### GetYOk

`func (o *ApiGraphletPoint) GetYOk() (*float64, bool)`

GetYOk returns a tuple with the Y field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetY

`func (o *ApiGraphletPoint) SetY(v float64)`

SetY sets Y field to given value.

### HasY

`func (o *ApiGraphletPoint) HasY() bool`

HasY returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


