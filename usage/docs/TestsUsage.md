# TestsUsage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Breakdowns** | Pointer to [**[]UnitsByTests**](UnitsByTests.md) |  | [optional] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewTestsUsage

`func NewTestsUsage() *TestsUsage`

NewTestsUsage instantiates a new TestsUsage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestsUsageWithDefaults

`func NewTestsUsageWithDefaults() *TestsUsage`

NewTestsUsageWithDefaults instantiates a new TestsUsage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBreakdowns

`func (o *TestsUsage) GetBreakdowns() []UnitsByTests`

GetBreakdowns returns the Breakdowns field if non-nil, zero value otherwise.

### GetBreakdownsOk

`func (o *TestsUsage) GetBreakdownsOk() ([]UnitsByTests, bool)`

GetBreakdownsOk returns a tuple with the Breakdowns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBreakdowns

`func (o *TestsUsage) SetBreakdowns(v []UnitsByTests)`

SetBreakdowns sets Breakdowns field to given value.

### HasBreakdowns

`func (o *TestsUsage) HasBreakdowns() bool`

HasBreakdowns returns a boolean if a field has been set.


### GetLinks

`func (o *TestsUsage) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *TestsUsage) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *TestsUsage) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *TestsUsage) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


