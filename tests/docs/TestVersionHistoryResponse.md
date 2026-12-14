# TestVersionHistoryResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 
**TestVersionHistory** | Pointer to [**[]TestVersionHistory**](TestVersionHistory.md) |  | [optional] 

## Methods

### NewTestVersionHistoryResponse

`func NewTestVersionHistoryResponse() *TestVersionHistoryResponse`

NewTestVersionHistoryResponse instantiates a new TestVersionHistoryResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestVersionHistoryResponseWithDefaults

`func NewTestVersionHistoryResponseWithDefaults() *TestVersionHistoryResponse`

NewTestVersionHistoryResponseWithDefaults instantiates a new TestVersionHistoryResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLinks

`func (o *TestVersionHistoryResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *TestVersionHistoryResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *TestVersionHistoryResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *TestVersionHistoryResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetTestVersionHistory

`func (o *TestVersionHistoryResponse) GetTestVersionHistory() []TestVersionHistory`

GetTestVersionHistory returns the TestVersionHistory field if non-nil, zero value otherwise.

### GetTestVersionHistoryOk

`func (o *TestVersionHistoryResponse) GetTestVersionHistoryOk() ([]TestVersionHistory, bool)`

GetTestVersionHistoryOk returns a tuple with the TestVersionHistory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestVersionHistory

`func (o *TestVersionHistoryResponse) SetTestVersionHistory(v []TestVersionHistory)`

SetTestVersionHistory sets TestVersionHistory field to given value.

### HasTestVersionHistory

`func (o *TestVersionHistoryResponse) HasTestVersionHistory() bool`

HasTestVersionHistory returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


