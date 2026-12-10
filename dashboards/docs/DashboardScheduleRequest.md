# DashboardScheduleRequest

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
**Recipients** | Pointer to **[]string** | Email addresses of active dashboard account users who receive snapshot notifications. Unknown or duplicate addresses are rejected. | [optional] 
**ExpiresAfter** | Pointer to **int64** | Snapshot retention period in seconds. Allowed range is 24 hours to 5 years. Defaults to 5 years when omitted. | [optional] [default to 157680000]

## Methods

### NewDashboardScheduleRequest

`func NewDashboardScheduleRequest(cronSpec DashboardScheduleCronSpec, dataSource DashboardScheduleDataSource, dataTimespan DashboardScheduleTimespan, flagEnabled bool) *DashboardScheduleRequest`

NewDashboardScheduleRequest instantiates a new DashboardScheduleRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleRequestWithDefaults

`func NewDashboardScheduleRequestWithDefaults() *DashboardScheduleRequest`

NewDashboardScheduleRequestWithDefaults instantiates a new DashboardScheduleRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCronSpec

`func (o *DashboardScheduleRequest) GetCronSpec() DashboardScheduleCronSpec`

GetCronSpec returns the CronSpec field if non-nil, zero value otherwise.

### GetCronSpecOk

`func (o *DashboardScheduleRequest) GetCronSpecOk() (*DashboardScheduleCronSpec, bool)`

GetCronSpecOk returns a tuple with the CronSpec field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCronSpec

`func (o *DashboardScheduleRequest) SetCronSpec(v DashboardScheduleCronSpec)`

SetCronSpec sets CronSpec field to given value.


### GetDataSource

`func (o *DashboardScheduleRequest) GetDataSource() DashboardScheduleDataSource`

GetDataSource returns the DataSource field if non-nil, zero value otherwise.

### GetDataSourceOk

`func (o *DashboardScheduleRequest) GetDataSourceOk() (*DashboardScheduleDataSource, bool)`

GetDataSourceOk returns a tuple with the DataSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataSource

`func (o *DashboardScheduleRequest) SetDataSource(v DashboardScheduleDataSource)`

SetDataSource sets DataSource field to given value.


### GetDataTimespan

`func (o *DashboardScheduleRequest) GetDataTimespan() DashboardScheduleTimespan`

GetDataTimespan returns the DataTimespan field if non-nil, zero value otherwise.

### GetDataTimespanOk

`func (o *DashboardScheduleRequest) GetDataTimespanOk() (*DashboardScheduleTimespan, bool)`

GetDataTimespanOk returns a tuple with the DataTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataTimespan

`func (o *DashboardScheduleRequest) SetDataTimespan(v DashboardScheduleTimespan)`

SetDataTimespan sets DataTimespan field to given value.


### GetFlagEnabled

`func (o *DashboardScheduleRequest) GetFlagEnabled() bool`

GetFlagEnabled returns the FlagEnabled field if non-nil, zero value otherwise.

### GetFlagEnabledOk

`func (o *DashboardScheduleRequest) GetFlagEnabledOk() (*bool, bool)`

GetFlagEnabledOk returns a tuple with the FlagEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagEnabled

`func (o *DashboardScheduleRequest) SetFlagEnabled(v bool)`

SetFlagEnabled sets FlagEnabled field to given value.


### GetFlagLocked

`func (o *DashboardScheduleRequest) GetFlagLocked() bool`

GetFlagLocked returns the FlagLocked field if non-nil, zero value otherwise.

### GetFlagLockedOk

`func (o *DashboardScheduleRequest) GetFlagLockedOk() (*bool, bool)`

GetFlagLockedOk returns a tuple with the FlagLocked field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagLocked

`func (o *DashboardScheduleRequest) SetFlagLocked(v bool)`

SetFlagLocked sets FlagLocked field to given value.

### HasFlagLocked

`func (o *DashboardScheduleRequest) HasFlagLocked() bool`

HasFlagLocked returns a boolean if a field has been set.


### GetFlagAutoShare

`func (o *DashboardScheduleRequest) GetFlagAutoShare() bool`

GetFlagAutoShare returns the FlagAutoShare field if non-nil, zero value otherwise.

### GetFlagAutoShareOk

`func (o *DashboardScheduleRequest) GetFlagAutoShareOk() (*bool, bool)`

GetFlagAutoShareOk returns a tuple with the FlagAutoShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagAutoShare

`func (o *DashboardScheduleRequest) SetFlagAutoShare(v bool)`

SetFlagAutoShare sets FlagAutoShare field to given value.

### HasFlagAutoShare

`func (o *DashboardScheduleRequest) HasFlagAutoShare() bool`

HasFlagAutoShare returns a boolean if a field has been set.


### GetFlagIsIncludePiiUserData

`func (o *DashboardScheduleRequest) GetFlagIsIncludePiiUserData() bool`

GetFlagIsIncludePiiUserData returns the FlagIsIncludePiiUserData field if non-nil, zero value otherwise.

### GetFlagIsIncludePiiUserDataOk

`func (o *DashboardScheduleRequest) GetFlagIsIncludePiiUserDataOk() (*bool, bool)`

GetFlagIsIncludePiiUserDataOk returns a tuple with the FlagIsIncludePiiUserData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagIsIncludePiiUserData

`func (o *DashboardScheduleRequest) SetFlagIsIncludePiiUserData(v bool)`

SetFlagIsIncludePiiUserData sets FlagIsIncludePiiUserData field to given value.

### HasFlagIsIncludePiiUserData

`func (o *DashboardScheduleRequest) HasFlagIsIncludePiiUserData() bool`

HasFlagIsIncludePiiUserData returns a boolean if a field has been set.


### GetFlagAttachPdfToEmail

`func (o *DashboardScheduleRequest) GetFlagAttachPdfToEmail() bool`

GetFlagAttachPdfToEmail returns the FlagAttachPdfToEmail field if non-nil, zero value otherwise.

### GetFlagAttachPdfToEmailOk

`func (o *DashboardScheduleRequest) GetFlagAttachPdfToEmailOk() (*bool, bool)`

GetFlagAttachPdfToEmailOk returns a tuple with the FlagAttachPdfToEmail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlagAttachPdfToEmail

`func (o *DashboardScheduleRequest) SetFlagAttachPdfToEmail(v bool)`

SetFlagAttachPdfToEmail sets FlagAttachPdfToEmail field to given value.

### HasFlagAttachPdfToEmail

`func (o *DashboardScheduleRequest) HasFlagAttachPdfToEmail() bool`

HasFlagAttachPdfToEmail returns a boolean if a field has been set.


### GetRecipients

`func (o *DashboardScheduleRequest) GetRecipients() []string`

GetRecipients returns the Recipients field if non-nil, zero value otherwise.

### GetRecipientsOk

`func (o *DashboardScheduleRequest) GetRecipientsOk() ([]string, bool)`

GetRecipientsOk returns a tuple with the Recipients field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecipients

`func (o *DashboardScheduleRequest) SetRecipients(v []string)`

SetRecipients sets Recipients field to given value.

### HasRecipients

`func (o *DashboardScheduleRequest) HasRecipients() bool`

HasRecipients returns a boolean if a field has been set.


### GetExpiresAfter

`func (o *DashboardScheduleRequest) GetExpiresAfter() int64`

GetExpiresAfter returns the ExpiresAfter field if non-nil, zero value otherwise.

### GetExpiresAfterOk

`func (o *DashboardScheduleRequest) GetExpiresAfterOk() (*int64, bool)`

GetExpiresAfterOk returns a tuple with the ExpiresAfter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpiresAfter

`func (o *DashboardScheduleRequest) SetExpiresAfter(v int64)`

SetExpiresAfter sets ExpiresAfter field to given value.

### HasExpiresAfter

`func (o *DashboardScheduleRequest) HasExpiresAfter() bool`

HasExpiresAfter returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


