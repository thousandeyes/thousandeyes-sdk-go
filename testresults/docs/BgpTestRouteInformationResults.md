# BgpTestRouteInformationResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]BgpTestRouteInformationResult**](BgpTestRouteInformationResult.md) |  | [optional] 
**Test** | Pointer to [**SimpleTest**](SimpleTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewBgpTestRouteInformationResults

`func NewBgpTestRouteInformationResults() *BgpTestRouteInformationResults`

NewBgpTestRouteInformationResults instantiates a new BgpTestRouteInformationResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpTestRouteInformationResultsWithDefaults

`func NewBgpTestRouteInformationResultsWithDefaults() *BgpTestRouteInformationResults`

NewBgpTestRouteInformationResultsWithDefaults instantiates a new BgpTestRouteInformationResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *BgpTestRouteInformationResults) GetResults() []BgpTestRouteInformationResult`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *BgpTestRouteInformationResults) GetResultsOk() ([]BgpTestRouteInformationResult, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *BgpTestRouteInformationResults) SetResults(v []BgpTestRouteInformationResult)`

SetResults sets Results field to given value.

### HasResults

`func (o *BgpTestRouteInformationResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetTest

`func (o *BgpTestRouteInformationResults) GetTest() SimpleTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *BgpTestRouteInformationResults) GetTestOk() (*SimpleTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *BgpTestRouteInformationResults) SetTest(v SimpleTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *BgpTestRouteInformationResults) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetLinks

`func (o *BgpTestRouteInformationResults) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BgpTestRouteInformationResults) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BgpTestRouteInformationResults) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BgpTestRouteInformationResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


