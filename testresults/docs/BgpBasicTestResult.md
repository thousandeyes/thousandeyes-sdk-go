# BgpBasicTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**Monitor** | Pointer to [**TestResultMonitor**](TestResultMonitor.md) |  | [optional] 
**PrefixId** | Pointer to **string** | Internally tracked prefix ID. | [optional] 
**Prefix** | Pointer to **string** | Prefix being tracked. | [optional] 

## Methods

### NewBgpBasicTestResult

`func NewBgpBasicTestResult() *BgpBasicTestResult`

NewBgpBasicTestResult instantiates a new BgpBasicTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpBasicTestResultWithDefaults

`func NewBgpBasicTestResultWithDefaults() *BgpBasicTestResult`

NewBgpBasicTestResultWithDefaults instantiates a new BgpBasicTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *BgpBasicTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *BgpBasicTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *BgpBasicTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *BgpBasicTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *BgpBasicTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *BgpBasicTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *BgpBasicTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *BgpBasicTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *BgpBasicTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BgpBasicTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BgpBasicTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BgpBasicTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetMonitor

`func (o *BgpBasicTestResult) GetMonitor() TestResultMonitor`

GetMonitor returns the Monitor field if non-nil, zero value otherwise.

### GetMonitorOk

`func (o *BgpBasicTestResult) GetMonitorOk() (*TestResultMonitor, bool)`

GetMonitorOk returns a tuple with the Monitor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitor

`func (o *BgpBasicTestResult) SetMonitor(v TestResultMonitor)`

SetMonitor sets Monitor field to given value.

### HasMonitor

`func (o *BgpBasicTestResult) HasMonitor() bool`

HasMonitor returns a boolean if a field has been set.


### GetPrefixId

`func (o *BgpBasicTestResult) GetPrefixId() string`

GetPrefixId returns the PrefixId field if non-nil, zero value otherwise.

### GetPrefixIdOk

`func (o *BgpBasicTestResult) GetPrefixIdOk() (*string, bool)`

GetPrefixIdOk returns a tuple with the PrefixId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefixId

`func (o *BgpBasicTestResult) SetPrefixId(v string)`

SetPrefixId sets PrefixId field to given value.

### HasPrefixId

`func (o *BgpBasicTestResult) HasPrefixId() bool`

HasPrefixId returns a boolean if a field has been set.


### GetPrefix

`func (o *BgpBasicTestResult) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *BgpBasicTestResult) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *BgpBasicTestResult) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *BgpBasicTestResult) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


