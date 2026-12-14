# ApiTestTableData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestId** | Pointer to **string** | Identifier of the test. | [optional] 
**TestName** | Pointer to **string** | Name of the test. | [optional] 
**Target** | Pointer to **string** | Configured target of the test. | [optional] 
**TestType** | Pointer to **string** | Type of the test. | [optional] 
**AlertCount** | Pointer to **int64** | Number of active alerts of the test. | [optional] 
**IsShared** | Pointer to **bool** | Set to &#x60;true&#x60; if test is shared, &#x60;false&#x60; otherwise. | [optional] 
**Graphlets** | Pointer to [**[]ApiTestTableGraphletsData**](ApiTestTableGraphletsData.md) | List of time series points for test metrics in the last 12 hours. | [optional] 

## Methods

### NewApiTestTableData

`func NewApiTestTableData() *ApiTestTableData`

NewApiTestTableData instantiates a new ApiTestTableData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiTestTableDataWithDefaults

`func NewApiTestTableDataWithDefaults() *ApiTestTableData`

NewApiTestTableDataWithDefaults instantiates a new ApiTestTableData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestId

`func (o *ApiTestTableData) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *ApiTestTableData) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *ApiTestTableData) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *ApiTestTableData) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *ApiTestTableData) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *ApiTestTableData) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *ApiTestTableData) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *ApiTestTableData) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetTarget

`func (o *ApiTestTableData) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *ApiTestTableData) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *ApiTestTableData) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *ApiTestTableData) HasTarget() bool`

HasTarget returns a boolean if a field has been set.


### GetTestType

`func (o *ApiTestTableData) GetTestType() string`

GetTestType returns the TestType field if non-nil, zero value otherwise.

### GetTestTypeOk

`func (o *ApiTestTableData) GetTestTypeOk() (*string, bool)`

GetTestTypeOk returns a tuple with the TestType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestType

`func (o *ApiTestTableData) SetTestType(v string)`

SetTestType sets TestType field to given value.

### HasTestType

`func (o *ApiTestTableData) HasTestType() bool`

HasTestType returns a boolean if a field has been set.


### GetAlertCount

`func (o *ApiTestTableData) GetAlertCount() int64`

GetAlertCount returns the AlertCount field if non-nil, zero value otherwise.

### GetAlertCountOk

`func (o *ApiTestTableData) GetAlertCountOk() (*int64, bool)`

GetAlertCountOk returns a tuple with the AlertCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertCount

`func (o *ApiTestTableData) SetAlertCount(v int64)`

SetAlertCount sets AlertCount field to given value.

### HasAlertCount

`func (o *ApiTestTableData) HasAlertCount() bool`

HasAlertCount returns a boolean if a field has been set.


### GetIsShared

`func (o *ApiTestTableData) GetIsShared() bool`

GetIsShared returns the IsShared field if non-nil, zero value otherwise.

### GetIsSharedOk

`func (o *ApiTestTableData) GetIsSharedOk() (*bool, bool)`

GetIsSharedOk returns a tuple with the IsShared field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsShared

`func (o *ApiTestTableData) SetIsShared(v bool)`

SetIsShared sets IsShared field to given value.

### HasIsShared

`func (o *ApiTestTableData) HasIsShared() bool`

HasIsShared returns a boolean if a field has been set.


### GetGraphlets

`func (o *ApiTestTableData) GetGraphlets() []ApiTestTableGraphletsData`

GetGraphlets returns the Graphlets field if non-nil, zero value otherwise.

### GetGraphletsOk

`func (o *ApiTestTableData) GetGraphletsOk() ([]ApiTestTableGraphletsData, bool)`

GetGraphletsOk returns a tuple with the Graphlets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGraphlets

`func (o *ApiTestTableData) SetGraphlets(v []ApiTestTableGraphletsData)`

SetGraphlets sets Graphlets field to given value.

### HasGraphlets

`func (o *ApiTestTableData) HasGraphlets() bool`

HasGraphlets returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


