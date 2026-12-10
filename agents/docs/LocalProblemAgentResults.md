# LocalProblemAgentResults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**LocalProblems** | Pointer to [**[]LocalProblem**](LocalProblem.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewLocalProblemAgentResults

`func NewLocalProblemAgentResults() *LocalProblemAgentResults`

NewLocalProblemAgentResults instantiates a new LocalProblemAgentResults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalProblemAgentResultsWithDefaults

`func NewLocalProblemAgentResultsWithDefaults() *LocalProblemAgentResults`

NewLocalProblemAgentResultsWithDefaults instantiates a new LocalProblemAgentResults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocalProblems

`func (o *LocalProblemAgentResults) GetLocalProblems() []LocalProblem`

GetLocalProblems returns the LocalProblems field if non-nil, zero value otherwise.

### GetLocalProblemsOk

`func (o *LocalProblemAgentResults) GetLocalProblemsOk() ([]LocalProblem, bool)`

GetLocalProblemsOk returns a tuple with the LocalProblems field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocalProblems

`func (o *LocalProblemAgentResults) SetLocalProblems(v []LocalProblem)`

SetLocalProblems sets LocalProblems field to given value.

### HasLocalProblems

`func (o *LocalProblemAgentResults) HasLocalProblems() bool`

HasLocalProblems returns a boolean if a field has been set.


### GetStartDate

`func (o *LocalProblemAgentResults) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *LocalProblemAgentResults) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *LocalProblemAgentResults) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *LocalProblemAgentResults) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *LocalProblemAgentResults) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *LocalProblemAgentResults) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *LocalProblemAgentResults) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *LocalProblemAgentResults) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetLinks

`func (o *LocalProblemAgentResults) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *LocalProblemAgentResults) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *LocalProblemAgentResults) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *LocalProblemAgentResults) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


