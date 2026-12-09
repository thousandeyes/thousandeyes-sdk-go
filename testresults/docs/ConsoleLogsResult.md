# ConsoleLogsResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ConsoleLogs** | Pointer to [**[]ConsoleLogs**](ConsoleLogs.md) |  | [optional] 

## Methods

### NewConsoleLogsResult

`func NewConsoleLogsResult() *ConsoleLogsResult`

NewConsoleLogsResult instantiates a new ConsoleLogsResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConsoleLogsResultWithDefaults

`func NewConsoleLogsResultWithDefaults() *ConsoleLogsResult`

NewConsoleLogsResultWithDefaults instantiates a new ConsoleLogsResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *ConsoleLogsResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *ConsoleLogsResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *ConsoleLogsResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *ConsoleLogsResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *ConsoleLogsResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *ConsoleLogsResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *ConsoleLogsResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *ConsoleLogsResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *ConsoleLogsResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ConsoleLogsResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ConsoleLogsResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ConsoleLogsResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetAgent

`func (o *ConsoleLogsResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *ConsoleLogsResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *ConsoleLogsResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *ConsoleLogsResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetConsoleLogs

`func (o *ConsoleLogsResult) GetConsoleLogs() []ConsoleLogs`

GetConsoleLogs returns the ConsoleLogs field if non-nil, zero value otherwise.

### GetConsoleLogsOk

`func (o *ConsoleLogsResult) GetConsoleLogsOk() ([]ConsoleLogs, bool)`

GetConsoleLogsOk returns a tuple with the ConsoleLogs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConsoleLogs

`func (o *ConsoleLogsResult) SetConsoleLogs(v []ConsoleLogs)`

SetConsoleLogs sets ConsoleLogs field to given value.

### HasConsoleLogs

`func (o *ConsoleLogsResult) HasConsoleLogs() bool`

HasConsoleLogs returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


