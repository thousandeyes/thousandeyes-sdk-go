# GenerateDashboardSnapshotRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartDate** | Pointer to **time.Time** | Date and time to start aggregating data (ISO date-time format). | [optional] 
**EndDate** | Pointer to **time.Time** | Date and time to end aggregating data (ISO date-time format). | [optional] 
**DisplayName** | Pointer to **string** | The name of the snapshot, does not have to be unique. | [optional] 
**DashboardId** | Pointer to **string** | TheIdentifierof the dashboard to generate a snapshot from | [optional] 
**AnonymizeData** | Pointer to **bool** | Set to &#x60;true&#x60; to anonymize the data in the snapshot. | [optional] 
**Timezone** | Pointer to **string** | Specifies the timezone used for date and time fields. | [optional] 
**ExpirationDate** | Pointer to **time.Time** | Expiration date of the snapshot. If unspecified, the snapshot expires 1 year from its creation date. The expiration date must be set within 5 years from the current date and adhere to the ISO date-time format. | [optional] 

## Methods

### NewGenerateDashboardSnapshotRequest

`func NewGenerateDashboardSnapshotRequest() *GenerateDashboardSnapshotRequest`

NewGenerateDashboardSnapshotRequest instantiates a new GenerateDashboardSnapshotRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGenerateDashboardSnapshotRequestWithDefaults

`func NewGenerateDashboardSnapshotRequestWithDefaults() *GenerateDashboardSnapshotRequest`

NewGenerateDashboardSnapshotRequestWithDefaults instantiates a new GenerateDashboardSnapshotRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartDate

`func (o *GenerateDashboardSnapshotRequest) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *GenerateDashboardSnapshotRequest) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *GenerateDashboardSnapshotRequest) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *GenerateDashboardSnapshotRequest) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *GenerateDashboardSnapshotRequest) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *GenerateDashboardSnapshotRequest) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *GenerateDashboardSnapshotRequest) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *GenerateDashboardSnapshotRequest) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetDisplayName

`func (o *GenerateDashboardSnapshotRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *GenerateDashboardSnapshotRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *GenerateDashboardSnapshotRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *GenerateDashboardSnapshotRequest) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.


### GetDashboardId

`func (o *GenerateDashboardSnapshotRequest) GetDashboardId() string`

GetDashboardId returns the DashboardId field if non-nil, zero value otherwise.

### GetDashboardIdOk

`func (o *GenerateDashboardSnapshotRequest) GetDashboardIdOk() (*string, bool)`

GetDashboardIdOk returns a tuple with the DashboardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardId

`func (o *GenerateDashboardSnapshotRequest) SetDashboardId(v string)`

SetDashboardId sets DashboardId field to given value.

### HasDashboardId

`func (o *GenerateDashboardSnapshotRequest) HasDashboardId() bool`

HasDashboardId returns a boolean if a field has been set.


### GetAnonymizeData

`func (o *GenerateDashboardSnapshotRequest) GetAnonymizeData() bool`

GetAnonymizeData returns the AnonymizeData field if non-nil, zero value otherwise.

### GetAnonymizeDataOk

`func (o *GenerateDashboardSnapshotRequest) GetAnonymizeDataOk() (*bool, bool)`

GetAnonymizeDataOk returns a tuple with the AnonymizeData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnonymizeData

`func (o *GenerateDashboardSnapshotRequest) SetAnonymizeData(v bool)`

SetAnonymizeData sets AnonymizeData field to given value.

### HasAnonymizeData

`func (o *GenerateDashboardSnapshotRequest) HasAnonymizeData() bool`

HasAnonymizeData returns a boolean if a field has been set.


### GetTimezone

`func (o *GenerateDashboardSnapshotRequest) GetTimezone() string`

GetTimezone returns the Timezone field if non-nil, zero value otherwise.

### GetTimezoneOk

`func (o *GenerateDashboardSnapshotRequest) GetTimezoneOk() (*string, bool)`

GetTimezoneOk returns a tuple with the Timezone field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimezone

`func (o *GenerateDashboardSnapshotRequest) SetTimezone(v string)`

SetTimezone sets Timezone field to given value.

### HasTimezone

`func (o *GenerateDashboardSnapshotRequest) HasTimezone() bool`

HasTimezone returns a boolean if a field has been set.


### GetExpirationDate

`func (o *GenerateDashboardSnapshotRequest) GetExpirationDate() time.Time`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *GenerateDashboardSnapshotRequest) GetExpirationDateOk() (*time.Time, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *GenerateDashboardSnapshotRequest) SetExpirationDate(v time.Time)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *GenerateDashboardSnapshotRequest) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


