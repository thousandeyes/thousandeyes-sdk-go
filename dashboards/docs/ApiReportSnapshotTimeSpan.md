# ApiReportSnapshotTimeSpan

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartDate** | Pointer to **string** | UTC start date of dashboard snapshot. | [optional] 
**Start** | Pointer to **time.Time** | UTC start date of dashboard snapshot (ISO date-time format). | [optional] 
**Duration** | Pointer to **int64** | Duration of dashboard snapshot in seconds. | [optional] 

## Methods

### NewApiReportSnapshotTimeSpan

`func NewApiReportSnapshotTimeSpan() *ApiReportSnapshotTimeSpan`

NewApiReportSnapshotTimeSpan instantiates a new ApiReportSnapshotTimeSpan object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiReportSnapshotTimeSpanWithDefaults

`func NewApiReportSnapshotTimeSpanWithDefaults() *ApiReportSnapshotTimeSpan`

NewApiReportSnapshotTimeSpanWithDefaults instantiates a new ApiReportSnapshotTimeSpan object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartDate

`func (o *ApiReportSnapshotTimeSpan) GetStartDate() string`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *ApiReportSnapshotTimeSpan) GetStartDateOk() (*string, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *ApiReportSnapshotTimeSpan) SetStartDate(v string)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *ApiReportSnapshotTimeSpan) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetStart

`func (o *ApiReportSnapshotTimeSpan) GetStart() time.Time`

GetStart returns the Start field if non-nil, zero value otherwise.

### GetStartOk

`func (o *ApiReportSnapshotTimeSpan) GetStartOk() (*time.Time, bool)`

GetStartOk returns a tuple with the Start field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStart

`func (o *ApiReportSnapshotTimeSpan) SetStart(v time.Time)`

SetStart sets Start field to given value.

### HasStart

`func (o *ApiReportSnapshotTimeSpan) HasStart() bool`

HasStart returns a boolean if a field has been set.


### GetDuration

`func (o *ApiReportSnapshotTimeSpan) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *ApiReportSnapshotTimeSpan) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *ApiReportSnapshotTimeSpan) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *ApiReportSnapshotTimeSpan) HasDuration() bool`

HasDuration returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


