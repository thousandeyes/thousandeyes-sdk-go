# BgpTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**Monitor** | Pointer to [**TestResultMonitor**](TestResultMonitor.md) |  | [optional] 
**PrefixId** | Pointer to **string** | Internally tracked prefix ID. | [optional] 
**Prefix** | Pointer to **string** | Prefix being tracked. | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Updates** | Pointer to **float64** | Number of updates tracked against this prefix by this monitor. | [optional] 
**PathChanges** | Pointer to **float64** | Number of path changes tracked against this prefix by this monitor. | [optional] 
**Reachability** | Pointer to **float64** | Percentage reachability | [optional] 

## Methods

### NewBgpTestResult

`func NewBgpTestResult() *BgpTestResult`

NewBgpTestResult instantiates a new BgpTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpTestResultWithDefaults

`func NewBgpTestResultWithDefaults() *BgpTestResult`

NewBgpTestResultWithDefaults instantiates a new BgpTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *BgpTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *BgpTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *BgpTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *BgpTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *BgpTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *BgpTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *BgpTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *BgpTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *BgpTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BgpTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BgpTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BgpTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetMonitor

`func (o *BgpTestResult) GetMonitor() TestResultMonitor`

GetMonitor returns the Monitor field if non-nil, zero value otherwise.

### GetMonitorOk

`func (o *BgpTestResult) GetMonitorOk() (*TestResultMonitor, bool)`

GetMonitorOk returns a tuple with the Monitor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitor

`func (o *BgpTestResult) SetMonitor(v TestResultMonitor)`

SetMonitor sets Monitor field to given value.

### HasMonitor

`func (o *BgpTestResult) HasMonitor() bool`

HasMonitor returns a boolean if a field has been set.


### GetPrefixId

`func (o *BgpTestResult) GetPrefixId() string`

GetPrefixId returns the PrefixId field if non-nil, zero value otherwise.

### GetPrefixIdOk

`func (o *BgpTestResult) GetPrefixIdOk() (*string, bool)`

GetPrefixIdOk returns a tuple with the PrefixId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefixId

`func (o *BgpTestResult) SetPrefixId(v string)`

SetPrefixId sets PrefixId field to given value.

### HasPrefixId

`func (o *BgpTestResult) HasPrefixId() bool`

HasPrefixId returns a boolean if a field has been set.


### GetPrefix

`func (o *BgpTestResult) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *BgpTestResult) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *BgpTestResult) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *BgpTestResult) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetStartTime

`func (o *BgpTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *BgpTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *BgpTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *BgpTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *BgpTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *BgpTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *BgpTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *BgpTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetUpdates

`func (o *BgpTestResult) GetUpdates() float64`

GetUpdates returns the Updates field if non-nil, zero value otherwise.

### GetUpdatesOk

`func (o *BgpTestResult) GetUpdatesOk() (*float64, bool)`

GetUpdatesOk returns a tuple with the Updates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdates

`func (o *BgpTestResult) SetUpdates(v float64)`

SetUpdates sets Updates field to given value.

### HasUpdates

`func (o *BgpTestResult) HasUpdates() bool`

HasUpdates returns a boolean if a field has been set.


### GetPathChanges

`func (o *BgpTestResult) GetPathChanges() float64`

GetPathChanges returns the PathChanges field if non-nil, zero value otherwise.

### GetPathChangesOk

`func (o *BgpTestResult) GetPathChangesOk() (*float64, bool)`

GetPathChangesOk returns a tuple with the PathChanges field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathChanges

`func (o *BgpTestResult) SetPathChanges(v float64)`

SetPathChanges sets PathChanges field to given value.

### HasPathChanges

`func (o *BgpTestResult) HasPathChanges() bool`

HasPathChanges returns a boolean if a field has been set.


### GetReachability

`func (o *BgpTestResult) GetReachability() float64`

GetReachability returns the Reachability field if non-nil, zero value otherwise.

### GetReachabilityOk

`func (o *BgpTestResult) GetReachabilityOk() (*float64, bool)`

GetReachabilityOk returns a tuple with the Reachability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReachability

`func (o *BgpTestResult) SetReachability(v float64)`

SetReachability sets Reachability field to given value.

### HasReachability

`func (o *BgpTestResult) HasReachability() bool`

HasReachability returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


