# ApiTestTableGraphletsData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Metric** | Pointer to **string** | Name of the metric. | [optional] 
**TestId** | Pointer to **string** | Identifier of the test. | [optional] 
**Points** | Pointer to [**[]ApiGraphletPoint**](ApiGraphletPoint.md) |  | [optional] 

## Methods

### NewApiTestTableGraphletsData

`func NewApiTestTableGraphletsData() *ApiTestTableGraphletsData`

NewApiTestTableGraphletsData instantiates a new ApiTestTableGraphletsData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiTestTableGraphletsDataWithDefaults

`func NewApiTestTableGraphletsDataWithDefaults() *ApiTestTableGraphletsData`

NewApiTestTableGraphletsDataWithDefaults instantiates a new ApiTestTableGraphletsData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMetric

`func (o *ApiTestTableGraphletsData) GetMetric() string`

GetMetric returns the Metric field if non-nil, zero value otherwise.

### GetMetricOk

`func (o *ApiTestTableGraphletsData) GetMetricOk() (*string, bool)`

GetMetricOk returns a tuple with the Metric field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMetric

`func (o *ApiTestTableGraphletsData) SetMetric(v string)`

SetMetric sets Metric field to given value.

### HasMetric

`func (o *ApiTestTableGraphletsData) HasMetric() bool`

HasMetric returns a boolean if a field has been set.


### GetTestId

`func (o *ApiTestTableGraphletsData) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *ApiTestTableGraphletsData) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *ApiTestTableGraphletsData) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *ApiTestTableGraphletsData) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetPoints

`func (o *ApiTestTableGraphletsData) GetPoints() []ApiGraphletPoint`

GetPoints returns the Points field if non-nil, zero value otherwise.

### GetPointsOk

`func (o *ApiTestTableGraphletsData) GetPointsOk() ([]ApiGraphletPoint, bool)`

GetPointsOk returns a tuple with the Points field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPoints

`func (o *ApiTestTableGraphletsData) SetPoints(v []ApiGraphletPoint)`

SetPoints sets Points field to given value.

### HasPoints

`func (o *ApiTestTableGraphletsData) HasPoints() bool`

HasPoints returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


