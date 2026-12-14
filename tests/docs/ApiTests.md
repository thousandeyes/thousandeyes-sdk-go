# ApiTests

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Tests** | Pointer to [**[]UnexpandedApiTest**](UnexpandedApiTest.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewApiTests

`func NewApiTests() *ApiTests`

NewApiTests instantiates a new ApiTests object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiTestsWithDefaults

`func NewApiTestsWithDefaults() *ApiTests`

NewApiTestsWithDefaults instantiates a new ApiTests object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTests

`func (o *ApiTests) GetTests() []UnexpandedApiTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *ApiTests) GetTestsOk() ([]UnexpandedApiTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *ApiTests) SetTests(v []UnexpandedApiTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *ApiTests) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetLinks

`func (o *ApiTests) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiTests) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiTests) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiTests) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


