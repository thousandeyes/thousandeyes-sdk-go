# SnapshotRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**DisplayName** | **string** | Snapshot title. | 
**StartDate** | **time.Time** | The start date for the snapshot in UTC time, formatted in ISO date-time. | 
**EndDate** | **time.Time** | The end date for the snapshot in UTC time, formatted in ISO date-time. | 
**IsPublic** | Pointer to **bool** | Set to &#x60;true&#x60; for saved events and &#x60;false&#x60; for share links. Its default value is &#x60;false&#x60;. **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API. | [optional] 

## Methods

### NewSnapshotRequest

`func NewSnapshotRequest(displayName string, startDate time.Time, endDate time.Time) *SnapshotRequest`

NewSnapshotRequest instantiates a new SnapshotRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnapshotRequestWithDefaults

`func NewSnapshotRequestWithDefaults() *SnapshotRequest`

NewSnapshotRequestWithDefaults instantiates a new SnapshotRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDisplayName

`func (o *SnapshotRequest) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SnapshotRequest) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SnapshotRequest) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.


### GetStartDate

`func (o *SnapshotRequest) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *SnapshotRequest) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *SnapshotRequest) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.


### GetEndDate

`func (o *SnapshotRequest) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *SnapshotRequest) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *SnapshotRequest) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.


### GetIsPublic

`func (o *SnapshotRequest) GetIsPublic() bool`

GetIsPublic returns the IsPublic field if non-nil, zero value otherwise.

### GetIsPublicOk

`func (o *SnapshotRequest) GetIsPublicOk() (*bool, bool)`

GetIsPublicOk returns a tuple with the IsPublic field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPublic

`func (o *SnapshotRequest) SetIsPublic(v bool)`

SetIsPublic sets IsPublic field to given value.

### HasIsPublic

`func (o *SnapshotRequest) HasIsPublic() bool`

HasIsPublic returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


