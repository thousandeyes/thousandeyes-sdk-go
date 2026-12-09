# LocalNetworkTopologyResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Results** | Pointer to [**[]LocalNetworkTopologyResultBase**](LocalNetworkTopologyResultBase.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**PaginationNextLink**](PaginationNextLink.md) |  | [optional] 

## Methods

### NewLocalNetworkTopologyResults

`func NewLocalNetworkTopologyResults() *LocalNetworkTopologyResults`

NewLocalNetworkTopologyResults instantiates a new LocalNetworkTopologyResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalNetworkTopologyResultsWithDefaults

`func NewLocalNetworkTopologyResultsWithDefaults() *LocalNetworkTopologyResults`

NewLocalNetworkTopologyResultsWithDefaults instantiates a new LocalNetworkTopologyResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetResults

`func (o *LocalNetworkTopologyResults) GetResults() []LocalNetworkTopologyResultBase`

GetResults returns the Results field if non-nil, zero value otherwise.

### GetResultsOk

`func (o *LocalNetworkTopologyResults) GetResultsOk() ([]LocalNetworkTopologyResultBase, bool)`

GetResultsOk returns a tuple with the Results field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResults

`func (o *LocalNetworkTopologyResults) SetResults(v []LocalNetworkTopologyResultBase)`

SetResults sets Results field to given value.

### HasResults

`func (o *LocalNetworkTopologyResults) HasResults() bool`

HasResults returns a boolean if a field has been set.


### GetStartDate

`func (o *LocalNetworkTopologyResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *LocalNetworkTopologyResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *LocalNetworkTopologyResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *LocalNetworkTopologyResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *LocalNetworkTopologyResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *LocalNetworkTopologyResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *LocalNetworkTopologyResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *LocalNetworkTopologyResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *LocalNetworkTopologyResults) GetLinks() PaginationNextLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *LocalNetworkTopologyResults) GetLinksOk() (*PaginationNextLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *LocalNetworkTopologyResults) SetLinks(v PaginationNextLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *LocalNetworkTopologyResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


