# DashboardSchedule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CronSpec** | [**DashboardScheduleCronSpec**](DashboardScheduleCronSpec.md) |  | 
**DataSource** | [**DashboardScheduleDataSource**](DashboardScheduleDataSource.md) |  | 
**DataTimespan** | [**DashboardScheduleTimespan**](DashboardScheduleTimespan.md) |  | 
**FlagEnabled** | **bool** | When &#x60;true&#x60;, the schedule is active and snapshots are generated according to &#x60;cronSpec&#x60;. | 
**FlagLocked** | Pointer to **bool** | When &#x60;true&#x60;, the schedule configuration is locked and cannot be edited through the web application. | [optional] 
**FlagAutoShare** | Pointer to **bool** | When &#x60;true&#x60;, generated snapshots are automatically shared with schedule recipients. | [optional] 
**FlagIsIncludePiiUserData** | Pointer to **bool** | When &#x60;true&#x60;, generated snapshots include personally identifiable user data when permitted by account policy. | [optional] 
**FlagAttachPdfToEmail** | Pointer to **bool** | When &#x60;true&#x60;, a PDF attachment is included in snapshot notification emails. | [optional] 
**Recipients** | Pointer to **[]string** | Email addresses of active dashboard account users who receive snapshot notifications. | [optional] 
**ExpiresAfter** | Pointer to **int64** | Snapshot retention period in seconds. Allowed range is 24 hours to 5 years. | [optional] 
**NextDate** | Pointer to **time.Time** | UTC date of the next scheduled snapshot run. Computed by the server. | [optional] [readonly] 

## Methods

### NewDashboardSchedule

`func NewDashboardSchedule(cronSpec DashboardScheduleCronSpec, dataSource DashboardScheduleDataSource, dataTimespan DashboardScheduleTimespan, flagEnabled bool) *DashboardSchedule`

NewDashboardSchedule instantiates a new DashboardSchedule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleWithDefaults

`func NewDashboardScheduleWithDefaults() *DashboardSchedule`

NewDashboardScheduleWithDefaults instantiates a new DashboardSchedule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCronSpec

`func (o *DashboardSchedule) GetCronSpec() DashboardScheduleCronSpec`

GetCronSpec returns the CronSpec field if non-nil, zero value otherwise.

### GetCronSpecOk

`func (o *DashboardSchedule) GetCronSpecOk() (*DashboardScheduleCronSpec, bool)`

GetCronSpecOk returns a tuple with the CronSpec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCronSpec

`func (o *DashboardSchedule) SetCronSpec(v DashboardScheduleCronSpec)`

SetCronSpec sets CronSpec field to given value.


### GetDataSource

`func (o *DashboardSchedule) GetDataSource() DashboardScheduleDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *DashboardSchedule) GetDataSourceOk() (*DashboardScheduleDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *DashboardSchedule) SetDataSource(v DashboardScheduleDataSource)`

SetDataSource sets DataSource field to given value.


### GetDataTimespan

`func (o *DashboardSchedule) GetDataTimespan() DashboardScheduleTimespan`

GetDataTimespan returns the DataTimespan field if non-nil, zero value otherwise.

### GetDataTimespanOk

`func (o *DashboardSchedule) GetDataTimespanOk() (*DashboardScheduleTimespan, bool)`

GetDataTimespanOk returns a tuple with the DataTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataTimespan

`func (o *DashboardSchedule) SetDataTimespan(v DashboardScheduleTimespan)`

SetDataTimespan sets DataTimespan field to given value.


### GetFlagEnabled

`func (o *DashboardSchedule) GetFlagEnabled() bool`

GetFlagEnabled returns the FlagEnabled field if non-nil, zero value otherwise.

### GetFlagEnabledOk

`func (o *DashboardSchedule) GetFlagEnabledOk() (*bool, bool)`

GetFlagEnabledOk returns a tuple with the FlagEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagEnabled

`func (o *DashboardSchedule) SetFlagEnabled(v bool)`

SetFlagEnabled sets FlagEnabled field to given value.


### GetFlagLocked

`func (o *DashboardSchedule) GetFlagLocked() bool`

GetFlagLocked returns the FlagLocked field if non-nil, zero value otherwise.

### GetFlagLockedOk

`func (o *DashboardSchedule) GetFlagLockedOk() (*bool, bool)`

GetFlagLockedOk returns a tuple with the FlagLocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagLocked

`func (o *DashboardSchedule) SetFlagLocked(v bool)`

SetFlagLocked sets FlagLocked field to given value.

### HasFlagLocked

`func (o *DashboardSchedule) HasFlagLocked() bool`

HasFlagLocked returns a boolean if a field has been set.


### GetFlagAutoShare

`func (o *DashboardSchedule) GetFlagAutoShare() bool`

GetFlagAutoShare returns the FlagAutoShare field if non-nil, zero value otherwise.

### GetFlagAutoShareOk

`func (o *DashboardSchedule) GetFlagAutoShareOk() (*bool, bool)`

GetFlagAutoShareOk returns a tuple with the FlagAutoShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagAutoShare

`func (o *DashboardSchedule) SetFlagAutoShare(v bool)`

SetFlagAutoShare sets FlagAutoShare field to given value.

### HasFlagAutoShare

`func (o *DashboardSchedule) HasFlagAutoShare() bool`

HasFlagAutoShare returns a boolean if a field has been set.


### GetFlagIsIncludePiiUserData

`func (o *DashboardSchedule) GetFlagIsIncludePiiUserData() bool`

GetFlagIsIncludePiiUserData returns the FlagIsIncludePiiUserData field if non-nil, zero value otherwise.

### GetFlagIsIncludePiiUserDataOk

`func (o *DashboardSchedule) GetFlagIsIncludePiiUserDataOk() (*bool, bool)`

GetFlagIsIncludePiiUserDataOk returns a tuple with the FlagIsIncludePiiUserData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagIsIncludePiiUserData

`func (o *DashboardSchedule) SetFlagIsIncludePiiUserData(v bool)`

SetFlagIsIncludePiiUserData sets FlagIsIncludePiiUserData field to given value.

### HasFlagIsIncludePiiUserData

`func (o *DashboardSchedule) HasFlagIsIncludePiiUserData() bool`

HasFlagIsIncludePiiUserData returns a boolean if a field has been set.


### GetFlagAttachPdfToEmail

`func (o *DashboardSchedule) GetFlagAttachPdfToEmail() bool`

GetFlagAttachPdfToEmail returns the FlagAttachPdfToEmail field if non-nil, zero value otherwise.

### GetFlagAttachPdfToEmailOk

`func (o *DashboardSchedule) GetFlagAttachPdfToEmailOk() (*bool, bool)`

GetFlagAttachPdfToEmailOk returns a tuple with the FlagAttachPdfToEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagAttachPdfToEmail

`func (o *DashboardSchedule) SetFlagAttachPdfToEmail(v bool)`

SetFlagAttachPdfToEmail sets FlagAttachPdfToEmail field to given value.

### HasFlagAttachPdfToEmail

`func (o *DashboardSchedule) HasFlagAttachPdfToEmail() bool`

HasFlagAttachPdfToEmail returns a boolean if a field has been set.


### GetRecipients

`func (o *DashboardSchedule) GetRecipients() []string`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *DashboardSchedule) GetRecipientsOk() ([]string, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *DashboardSchedule) SetRecipients(v []string)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *DashboardSchedule) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.


### GetExpiresAfter

`func (o *DashboardSchedule) GetExpiresAfter() int64`

GetExpiresAfter returns the ExpiresAfter field if non-nil, zero value otherwise.

### GetExpiresAfterOk

`func (o *DashboardSchedule) GetExpiresAfterOk() (*int64, bool)`

GetExpiresAfterOk returns a tuple with the ExpiresAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAfter

`func (o *DashboardSchedule) SetExpiresAfter(v int64)`

SetExpiresAfter sets ExpiresAfter field to given value.

### HasExpiresAfter

`func (o *DashboardSchedule) HasExpiresAfter() bool`

HasExpiresAfter returns a boolean if a field has been set.


### GetNextDate

`func (o *DashboardSchedule) GetNextDate() time.Time`

GetNextDate returns the NextDate field if non-nil, zero value otherwise.

### GetNextDateOk

`func (o *DashboardSchedule) GetNextDateOk() (*time.Time, bool)`

GetNextDateOk returns a tuple with the NextDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextDate

`func (o *DashboardSchedule) SetNextDate(v time.Time)`

SetNextDate sets NextDate field to given value.

### HasNextDate

`func (o *DashboardSchedule) HasNextDate() bool`

HasNextDate returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


