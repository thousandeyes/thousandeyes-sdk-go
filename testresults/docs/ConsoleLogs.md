# ConsoleLogs

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Level** | Pointer to **string** | Severity level of the log, or UNKNOWN if the log is system-generated. | [optional] 
**Timestamp** | Pointer to **int64** | Unix epoch time, in milliseconds, when the log entry was captured. | [optional] 
**Value** | Pointer to **string** | Log message. | [optional] 

## Methods

### NewConsoleLogs

`func NewConsoleLogs() *ConsoleLogs`

NewConsoleLogs instantiates a new ConsoleLogs object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConsoleLogsWithDefaults

`func NewConsoleLogsWithDefaults() *ConsoleLogs`

NewConsoleLogsWithDefaults instantiates a new ConsoleLogs object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLevel

`func (o *ConsoleLogs) GetLevel() string`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *ConsoleLogs) GetLevelOk() (*string, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *ConsoleLogs) SetLevel(v string)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *ConsoleLogs) HasLevel() bool`

HasLevel returns a boolean if a field has been set.


### GetTimestamp

`func (o *ConsoleLogs) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ConsoleLogs) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ConsoleLogs) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *ConsoleLogs) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


### GetValue

`func (o *ConsoleLogs) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ConsoleLogs) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ConsoleLogs) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *ConsoleLogs) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


