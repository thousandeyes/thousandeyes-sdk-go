# EndpointTestBulkDeleteResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DeletedTestIds** | **[]string** | IDs of tests deleted by this request. Empty when no tests were deleted. | 

## Methods

### NewEndpointTestBulkDeleteResult

`func NewEndpointTestBulkDeleteResult(deletedTestIds []string) *EndpointTestBulkDeleteResult`

NewEndpointTestBulkDeleteResult instantiates a new EndpointTestBulkDeleteResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointTestBulkDeleteResultWithDefaults

`func NewEndpointTestBulkDeleteResultWithDefaults() *EndpointTestBulkDeleteResult`

NewEndpointTestBulkDeleteResultWithDefaults instantiates a new EndpointTestBulkDeleteResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDeletedTestIds

`func (o *EndpointTestBulkDeleteResult) GetDeletedTestIds() []string`

GetDeletedTestIds returns the DeletedTestIds field if non-nil, zero value otherwise.

### GetDeletedTestIdsOk

`func (o *EndpointTestBulkDeleteResult) GetDeletedTestIdsOk() ([]string, bool)`

GetDeletedTestIdsOk returns a tuple with the DeletedTestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeletedTestIds

`func (o *EndpointTestBulkDeleteResult) SetDeletedTestIds(v []string)`

SetDeletedTestIds sets DeletedTestIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


