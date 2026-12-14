# ApiDashboardSnapshot

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **int64** | Identifier of the account group that the snapshot belongs to. | [optional] 
**CreatedDate** | Pointer to **string** | UTC date when dashboard snapshot was created. | [optional] 
**ExpirationDate** | Pointer to **string** | Expiration date of the snapshot. If unspecified, the snapshot expires 1 year from its creation date. The expiration date must be set within 5 years from the current date. | [optional] 
**Permalink** | Pointer to **string** | Hyperlink to dashboard snapshot in ThousandEyes Application | [optional] 
**ApiLinks** | Pointer to **[]map[string]interface{}** | A links array containing the self link. | [optional] 
**SnapshotId** | Pointer to **string** | Identifier of the dashboard snapshot. | [optional] 
**SnapshotName** | Pointer to **string** | Name of the dashboard snapshot. | [optional] 
**Aid** | Pointer to **string** | Identifier of the account group that the snapshot belongs to. | [optional] 
**IsShared** | Pointer to **bool** | Set &#x60;true&#x60; if dashboard snapshot is shared, &#x60;false&#x60; otherwise. | [optional] 
**SnapshotCreatedDate** | Pointer to **time.Time** | UTC date when dashboard snapshot was created (ISO date-time format). | [optional] 
**Dashboard** | Pointer to [**ApiDashboard**](ApiDashboard.md) |  | [optional] 
**Widgets** | Pointer to [**[]ApiWidget**](ApiWidget.md) |  | [optional] 
**IsScheduled** | Pointer to **bool** | Set &#x60;true&#x60; if dashboard snapshot was generated from a schedule, &#x60;false&#x60; otherwise. | [optional] 
**TimeSpan** | Pointer to [**ApiReportSnapshotTimeSpan**](ApiReportSnapshotTimeSpan.md) |  | [optional] 
**SnapshotExpirationDate** | Pointer to **time.Time** | Expiration date of the snapshot. If unspecified, the snapshot expires 1 year from its creation date. The expiration date must be set within 5 years from the current date and adhere to the ISO date-time format. | [optional] 
**Links** | Pointer to [**AppAndSelfLinks**](AppAndSelfLinks.md) |  | [optional] 

## Methods

### NewApiDashboardSnapshot

`func NewApiDashboardSnapshot() *ApiDashboardSnapshot`

NewApiDashboardSnapshot instantiates a new ApiDashboardSnapshot object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDashboardSnapshotWithDefaults

`func NewApiDashboardSnapshotWithDefaults() *ApiDashboardSnapshot`

NewApiDashboardSnapshotWithDefaults instantiates a new ApiDashboardSnapshot object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *ApiDashboardSnapshot) GetAccountId() int64`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *ApiDashboardSnapshot) GetAccountIdOk() (*int64, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *ApiDashboardSnapshot) SetAccountId(v int64)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *ApiDashboardSnapshot) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.


### GetCreatedDate

`func (o *ApiDashboardSnapshot) GetCreatedDate() string`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *ApiDashboardSnapshot) GetCreatedDateOk() (*string, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *ApiDashboardSnapshot) SetCreatedDate(v string)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *ApiDashboardSnapshot) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetExpirationDate

`func (o *ApiDashboardSnapshot) GetExpirationDate() string`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *ApiDashboardSnapshot) GetExpirationDateOk() (*string, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *ApiDashboardSnapshot) SetExpirationDate(v string)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *ApiDashboardSnapshot) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.


### GetPermalink

`func (o *ApiDashboardSnapshot) GetPermalink() string`

GetPermalink returns the Permalink field if non-nil, zero value otherwise.

### GetPermalinkOk

`func (o *ApiDashboardSnapshot) GetPermalinkOk() (*string, bool)`

GetPermalinkOk returns a tuple with the Permalink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermalink

`func (o *ApiDashboardSnapshot) SetPermalink(v string)`

SetPermalink sets Permalink field to given value.

### HasPermalink

`func (o *ApiDashboardSnapshot) HasPermalink() bool`

HasPermalink returns a boolean if a field has been set.


### GetApiLinks

`func (o *ApiDashboardSnapshot) GetApiLinks() []map[string]interface{}`

GetApiLinks returns the ApiLinks field if non-nil, zero value otherwise.

### GetApiLinksOk

`func (o *ApiDashboardSnapshot) GetApiLinksOk() ([]map[string]interface{}, bool)`

GetApiLinksOk returns a tuple with the ApiLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLinks

`func (o *ApiDashboardSnapshot) SetApiLinks(v []map[string]interface{})`

SetApiLinks sets ApiLinks field to given value.

### HasApiLinks

`func (o *ApiDashboardSnapshot) HasApiLinks() bool`

HasApiLinks returns a boolean if a field has been set.


### GetSnapshotId

`func (o *ApiDashboardSnapshot) GetSnapshotId() string`

GetSnapshotId returns the SnapshotId field if non-nil, zero value otherwise.

### GetSnapshotIdOk

`func (o *ApiDashboardSnapshot) GetSnapshotIdOk() (*string, bool)`

GetSnapshotIdOk returns a tuple with the SnapshotId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotId

`func (o *ApiDashboardSnapshot) SetSnapshotId(v string)`

SetSnapshotId sets SnapshotId field to given value.

### HasSnapshotId

`func (o *ApiDashboardSnapshot) HasSnapshotId() bool`

HasSnapshotId returns a boolean if a field has been set.


### GetSnapshotName

`func (o *ApiDashboardSnapshot) GetSnapshotName() string`

GetSnapshotName returns the SnapshotName field if non-nil, zero value otherwise.

### GetSnapshotNameOk

`func (o *ApiDashboardSnapshot) GetSnapshotNameOk() (*string, bool)`

GetSnapshotNameOk returns a tuple with the SnapshotName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotName

`func (o *ApiDashboardSnapshot) SetSnapshotName(v string)`

SetSnapshotName sets SnapshotName field to given value.

### HasSnapshotName

`func (o *ApiDashboardSnapshot) HasSnapshotName() bool`

HasSnapshotName returns a boolean if a field has been set.


### GetAid

`func (o *ApiDashboardSnapshot) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *ApiDashboardSnapshot) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *ApiDashboardSnapshot) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *ApiDashboardSnapshot) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetIsShared

`func (o *ApiDashboardSnapshot) GetIsShared() bool`

GetIsShared returns the IsShared field if non-nil, zero value otherwise.

### GetIsSharedOk

`func (o *ApiDashboardSnapshot) GetIsSharedOk() (*bool, bool)`

GetIsSharedOk returns a tuple with the IsShared field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsShared

`func (o *ApiDashboardSnapshot) SetIsShared(v bool)`

SetIsShared sets IsShared field to given value.

### HasIsShared

`func (o *ApiDashboardSnapshot) HasIsShared() bool`

HasIsShared returns a boolean if a field has been set.


### GetSnapshotCreatedDate

`func (o *ApiDashboardSnapshot) GetSnapshotCreatedDate() time.Time`

GetSnapshotCreatedDate returns the SnapshotCreatedDate field if non-nil, zero value otherwise.

### GetSnapshotCreatedDateOk

`func (o *ApiDashboardSnapshot) GetSnapshotCreatedDateOk() (*time.Time, bool)`

GetSnapshotCreatedDateOk returns a tuple with the SnapshotCreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotCreatedDate

`func (o *ApiDashboardSnapshot) SetSnapshotCreatedDate(v time.Time)`

SetSnapshotCreatedDate sets SnapshotCreatedDate field to given value.

### HasSnapshotCreatedDate

`func (o *ApiDashboardSnapshot) HasSnapshotCreatedDate() bool`

HasSnapshotCreatedDate returns a boolean if a field has been set.


### GetDashboard

`func (o *ApiDashboardSnapshot) GetDashboard() ApiDashboard`

GetDashboard returns the Dashboard field if non-nil, zero value otherwise.

### GetDashboardOk

`func (o *ApiDashboardSnapshot) GetDashboardOk() (*ApiDashboard, bool)`

GetDashboardOk returns a tuple with the Dashboard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboard

`func (o *ApiDashboardSnapshot) SetDashboard(v ApiDashboard)`

SetDashboard sets Dashboard field to given value.

### HasDashboard

`func (o *ApiDashboardSnapshot) HasDashboard() bool`

HasDashboard returns a boolean if a field has been set.


### GetWidgets

`func (o *ApiDashboardSnapshot) GetWidgets() []ApiWidget`

GetWidgets returns the Widgets field if non-nil, zero value otherwise.

### GetWidgetsOk

`func (o *ApiDashboardSnapshot) GetWidgetsOk() ([]ApiWidget, bool)`

GetWidgetsOk returns a tuple with the Widgets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidgets

`func (o *ApiDashboardSnapshot) SetWidgets(v []ApiWidget)`

SetWidgets sets Widgets field to given value.

### HasWidgets

`func (o *ApiDashboardSnapshot) HasWidgets() bool`

HasWidgets returns a boolean if a field has been set.


### GetIsScheduled

`func (o *ApiDashboardSnapshot) GetIsScheduled() bool`

GetIsScheduled returns the IsScheduled field if non-nil, zero value otherwise.

### GetIsScheduledOk

`func (o *ApiDashboardSnapshot) GetIsScheduledOk() (*bool, bool)`

GetIsScheduledOk returns a tuple with the IsScheduled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsScheduled

`func (o *ApiDashboardSnapshot) SetIsScheduled(v bool)`

SetIsScheduled sets IsScheduled field to given value.

### HasIsScheduled

`func (o *ApiDashboardSnapshot) HasIsScheduled() bool`

HasIsScheduled returns a boolean if a field has been set.


### GetTimeSpan

`func (o *ApiDashboardSnapshot) GetTimeSpan() ApiReportSnapshotTimeSpan`

GetTimeSpan returns the TimeSpan field if non-nil, zero value otherwise.

### GetTimeSpanOk

`func (o *ApiDashboardSnapshot) GetTimeSpanOk() (*ApiReportSnapshotTimeSpan, bool)`

GetTimeSpanOk returns a tuple with the TimeSpan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimeSpan

`func (o *ApiDashboardSnapshot) SetTimeSpan(v ApiReportSnapshotTimeSpan)`

SetTimeSpan sets TimeSpan field to given value.

### HasTimeSpan

`func (o *ApiDashboardSnapshot) HasTimeSpan() bool`

HasTimeSpan returns a boolean if a field has been set.


### GetSnapshotExpirationDate

`func (o *ApiDashboardSnapshot) GetSnapshotExpirationDate() time.Time`

GetSnapshotExpirationDate returns the SnapshotExpirationDate field if non-nil, zero value otherwise.

### GetSnapshotExpirationDateOk

`func (o *ApiDashboardSnapshot) GetSnapshotExpirationDateOk() (*time.Time, bool)`

GetSnapshotExpirationDateOk returns a tuple with the SnapshotExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnapshotExpirationDate

`func (o *ApiDashboardSnapshot) SetSnapshotExpirationDate(v time.Time)`

SetSnapshotExpirationDate sets SnapshotExpirationDate field to given value.

### HasSnapshotExpirationDate

`func (o *ApiDashboardSnapshot) HasSnapshotExpirationDate() bool`

HasSnapshotExpirationDate returns a boolean if a field has been set.


### GetLinks

`func (o *ApiDashboardSnapshot) GetLinks() AppAndSelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiDashboardSnapshot) GetLinksOk() (*AppAndSelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiDashboardSnapshot) SetLinks(v AppAndSelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiDashboardSnapshot) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


