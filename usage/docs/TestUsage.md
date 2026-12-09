# TestUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | Unique identifier of the account group which owns the test. | [optional] 
**AccountGroupName** | Pointer to **string** | Name of the account group which owns the test. | [optional] 
**TestId** | Pointer to **string** | Unique identifier of the test generating usage. | [optional] 
**TestName** | Pointer to **string** | Name of the test generating usage. | [optional] 
**TestType** | Pointer to **string** | The type of test that generated the usage data. Note that this parameter provides a user-friendly description of the test type and should not be parsed to determine the endpoint for querying configuration details. | [optional] 
**CloudUnitsUsed** | Pointer to **int64** | Number of cloud units that the test has consumed in the usage period. | [optional] 
**CloudUnitsProjected** | Pointer to **int64** | The estimated number of cloud units that the test is expected to consume during the usage period. This estimate is determined by considering the units consumed up to the current time and the test&#39;s configuration. It&#39;s important to note that this value is updated every hour. For new tests, the &#x60;cloudUnitsProjected&#x60; parameter is absent until the projection is calculated. | [optional] 

## Methods

### NewTestUsage

`func NewTestUsage() *TestUsage`

NewTestUsage instantiates a new TestUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestUsageWithDefaults

`func NewTestUsageWithDefaults() *TestUsage`

NewTestUsageWithDefaults instantiates a new TestUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *TestUsage) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *TestUsage) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *TestUsage) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *TestUsage) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetAccountGroupName

`func (o *TestUsage) GetAccountGroupName() string`

GetAccountGroupName returns the AccountGroupName field if non-nil, zero value otherwise.

### GetAccountGroupNameOk

`func (o *TestUsage) GetAccountGroupNameOk() (*string, bool)`

GetAccountGroupNameOk returns a tuple with the AccountGroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountGroupName

`func (o *TestUsage) SetAccountGroupName(v string)`

SetAccountGroupName sets AccountGroupName field to given value.

### HasAccountGroupName

`func (o *TestUsage) HasAccountGroupName() bool`

HasAccountGroupName returns a boolean if a field has been set.


### GetTestId

`func (o *TestUsage) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *TestUsage) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *TestUsage) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *TestUsage) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *TestUsage) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *TestUsage) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *TestUsage) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *TestUsage) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetTestType

`func (o *TestUsage) GetTestType() string`

GetTestType returns the TestType field if non-nil, zero value otherwise.

### GetTestTypeOk

`func (o *TestUsage) GetTestTypeOk() (*string, bool)`

GetTestTypeOk returns a tuple with the TestType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestType

`func (o *TestUsage) SetTestType(v string)`

SetTestType sets TestType field to given value.

### HasTestType

`func (o *TestUsage) HasTestType() bool`

HasTestType returns a boolean if a field has been set.


### GetCloudUnitsUsed

`func (o *TestUsage) GetCloudUnitsUsed() int64`

GetCloudUnitsUsed returns the CloudUnitsUsed field if non-nil, zero value otherwise.

### GetCloudUnitsUsedOk

`func (o *TestUsage) GetCloudUnitsUsedOk() (*int64, bool)`

GetCloudUnitsUsedOk returns a tuple with the CloudUnitsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudUnitsUsed

`func (o *TestUsage) SetCloudUnitsUsed(v int64)`

SetCloudUnitsUsed sets CloudUnitsUsed field to given value.

### HasCloudUnitsUsed

`func (o *TestUsage) HasCloudUnitsUsed() bool`

HasCloudUnitsUsed returns a boolean if a field has been set.


### GetCloudUnitsProjected

`func (o *TestUsage) GetCloudUnitsProjected() int64`

GetCloudUnitsProjected returns the CloudUnitsProjected field if non-nil, zero value otherwise.

### GetCloudUnitsProjectedOk

`func (o *TestUsage) GetCloudUnitsProjectedOk() (*int64, bool)`

GetCloudUnitsProjectedOk returns a tuple with the CloudUnitsProjected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudUnitsProjected

`func (o *TestUsage) SetCloudUnitsProjected(v int64)`

SetCloudUnitsProjected sets CloudUnitsProjected field to given value.

### HasCloudUnitsProjected

`func (o *TestUsage) HasCloudUnitsProjected() bool`

HasCloudUnitsProjected returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


