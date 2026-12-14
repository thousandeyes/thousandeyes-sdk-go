# LocalProblem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Agent** | [**LocalProblemAgent**](LocalProblemAgent.md) |  | 
**StartDate** | **time.Time** | Date and time when the local problem interval started, in UTC. | [readonly] 
**EndDate** | Pointer to **NullableTime** | Date and time when the local problem interval ended, in UTC. This value is &#x60;null&#x60; when the local problem is active. | [optional] [readonly] 
**Duration** | **int32** | Duration of the local problem interval in seconds. | [readonly] 
**Active** | **bool** | Indicates whether the local problem is active. | [readonly] 

## Methods

### NewLocalProblem

`func NewLocalProblem(agent LocalProblemAgent, startDate time.Time, duration int32, active bool) *LocalProblem`

NewLocalProblem instantiates a new LocalProblem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLocalProblemWithDefaults

`func NewLocalProblemWithDefaults() *LocalProblem`

NewLocalProblemWithDefaults instantiates a new LocalProblem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgent

`func (o *LocalProblem) GetAgent() LocalProblemAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *LocalProblem) GetAgentOk() (*LocalProblemAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *LocalProblem) SetAgent(v LocalProblemAgent)`

SetAgent sets Agent field to given value.


### GetStartDate

`func (o *LocalProblem) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *LocalProblem) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *LocalProblem) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.


### GetEndDate

`func (o *LocalProblem) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *LocalProblem) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *LocalProblem) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *LocalProblem) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.

### SetEndDateNil

`func (o *LocalProblem) SetEndDateNil()`

SetEndDateNil sets the value for EndDate to be an explicit nil

### UnsetEndDate

`func (o *LocalProblem) UnsetEndDate()`

UnsetEndDate ensures that no value is present for EndDate, not even an explicit nil

### GetDuration

`func (o *LocalProblem) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *LocalProblem) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *LocalProblem) SetDuration(v int32)`

SetDuration sets Duration field to given value.


### GetActive

`func (o *LocalProblem) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *LocalProblem) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *LocalProblem) SetActive(v bool)`

SetActive sets Active field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


