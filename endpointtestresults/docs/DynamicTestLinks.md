# DynamicTestLinks

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Self** | Pointer to [**DynamicTestSelfLink**](DynamicTestSelfLink.md) |  | [optional] 
**TestResults** | Pointer to [**[]Link**](Link.md) | Reference to the test results. | [optional] 

## Methods

### NewDynamicTestLinks

`func NewDynamicTestLinks() *DynamicTestLinks`

NewDynamicTestLinks instantiates a new DynamicTestLinks object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDynamicTestLinksWithDefaults

`func NewDynamicTestLinksWithDefaults() *DynamicTestLinks`

NewDynamicTestLinksWithDefaults instantiates a new DynamicTestLinks object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelf

`func (o *DynamicTestLinks) GetSelf() DynamicTestSelfLink`

GetSelf returns the Self field if non-nil, zero value otherwise.

### GetSelfOk

`func (o *DynamicTestLinks) GetSelfOk() (*DynamicTestSelfLink, bool)`

GetSelfOk returns a tuple with the Self field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelf

`func (o *DynamicTestLinks) SetSelf(v DynamicTestSelfLink)`

SetSelf sets Self field to given value.

### HasSelf

`func (o *DynamicTestLinks) HasSelf() bool`

HasSelf returns a boolean if a field has been set.


### GetTestResults

`func (o *DynamicTestLinks) GetTestResults() []Link`

GetTestResults returns the TestResults field if non-nil, zero value otherwise.

### GetTestResultsOk

`func (o *DynamicTestLinks) GetTestResultsOk() ([]Link, bool)`

GetTestResultsOk returns a tuple with the TestResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestResults

`func (o *DynamicTestLinks) SetTestResults(v []Link)`

SetTestResults sets TestResults field to given value.

### HasTestResults

`func (o *DynamicTestLinks) HasTestResults() bool`

HasTestResults returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


