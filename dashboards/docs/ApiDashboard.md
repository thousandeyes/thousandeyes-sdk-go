# ApiDashboard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GlobalFilterId** | Pointer to **string** | Default global dashboard filter ID (obtained from &#x60;/dashboards/filters&#x60; endpoint). | [optional] 
**AccountId** | Pointer to **int64** | Identifier for the account group associated with a dashboard. | [optional] [readonly] 
**CreatedBy** | Pointer to **int64** | Identifier for the user that created a dashboard. | [optional] [readonly] 
**ModifiedBy** | Pointer to **int64** | Identifier for the user that last modified a dashboard. | [optional] [readonly] 
**ModifiedDate** | Pointer to **string** | UTC date/time when a dashboard was last modified. | [optional] [readonly] 
**GlobalOverride** | Pointer to **bool** | When set to &#x60;true&#x60;, the defaultTimespan is used and overrides the widget&#39;s timespan. If set to &#x60;false&#x60;, the the widget&#39;s timespan is used. | [optional] 
**MigratedReport** | Pointer to **bool** | True if this dashboard was previously a report. | [optional] [readonly] 
**ApiLink** | Pointer to **[]map[string]interface{}** | A links array containing the self and the snapshots links. | [optional] 
**DashboardId** | Pointer to **string** | Identifier of a dashboard. | [optional] [readonly] 
**Title** | Pointer to **string** | Title of a dashboard. | [optional] 
**IsBuiltIn** | Pointer to **bool** | Indicates if a dashboard is built-in. True for built-in dashboards, false for user-created dashboards. | [optional] [readonly] 
**Aid** | Pointer to **string** | Identifier for the account group associated with a dashboard. | [optional] [readonly] 
**DashboardCreatedBy** | Pointer to **string** | Identifier for the user that created a dashboard. | [optional] [readonly] 
**DashboardModifiedBy** | Pointer to **string** | Identifier for the user that last modified a dashboard. | [optional] [readonly] 
**DashboardModifiedDate** | Pointer to **time.Time** | UTC date/time when a dashboard was last modified (ISO date-time format). | [optional] [readonly] 
**IsPrivate** | Pointer to **bool** | A dashboard can be viewed by other users in the account. If true, only the creator of the dashboard may view it. If false, all users in the same account may view it. | [optional] 
**IsDefaultForUser** | Pointer to **bool** | Indicates whether this dashboard is the user&#39;s default. True for default, false if not. | [optional] [readonly] 
**IsDefaultForAccount** | Pointer to **bool** | Indicates whether this dashboard is the account group&#39;s default. True for default, false if not. | [optional] [readonly] 
**Widgets** | Pointer to [**[]ApiWidget**](ApiWidget.md) |  | [optional] 
**Description** | Pointer to **string** | A text description of the dashboard&#39;s purpose and functionality. This information assists users in understanding the dashboard but isn&#39;t displayed when viewing a dashboard. | [optional] 
**DefaultTimespan** | Pointer to [**DefaultTimespan**](DefaultTimespan.md) |  | [optional] 
**IsGlobalOverride** | Pointer to **bool** | When set to &#x60;true&#x60;, the defaultTimespan is used and overrides the widget&#39;s timespan. If set to &#x60;false&#x60;, the the widget&#39;s timespan is used. | [optional] 
**IsMigratedReport** | Pointer to **bool** | True if this dashboard was previously a report. | [optional] [readonly] 
**Layout** | Pointer to [**DashboardLayout**](DashboardLayout.md) |  | [optional] 
**Schedule** | Pointer to [**DashboardSchedule**](DashboardSchedule.md) |  | [optional] [readonly] 
**RefreshRate** | Pointer to [**RefreshRate**](RefreshRate.md) |  | [optional] [default to "off"]
**Links** | Pointer to [**DashboardLinks**](DashboardLinks.md) |  | [optional] 

## Methods

### NewApiDashboard

`func NewApiDashboard() *ApiDashboard`

NewApiDashboard instantiates a new ApiDashboard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiDashboardWithDefaults

`func NewApiDashboardWithDefaults() *ApiDashboard`

NewApiDashboardWithDefaults instantiates a new ApiDashboard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGlobalFilterId

`func (o *ApiDashboard) GetGlobalFilterId() string`

GetGlobalFilterId returns the GlobalFilterId field if non-nil, zero value otherwise.

### GetGlobalFilterIdOk

`func (o *ApiDashboard) GetGlobalFilterIdOk() (*string, bool)`

GetGlobalFilterIdOk returns a tuple with the GlobalFilterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalFilterId

`func (o *ApiDashboard) SetGlobalFilterId(v string)`

SetGlobalFilterId sets GlobalFilterId field to given value.

### HasGlobalFilterId

`func (o *ApiDashboard) HasGlobalFilterId() bool`

HasGlobalFilterId returns a boolean if a field has been set.


### GetAccountId

`func (o *ApiDashboard) GetAccountId() int64`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *ApiDashboard) GetAccountIdOk() (*int64, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *ApiDashboard) SetAccountId(v int64)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *ApiDashboard) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.


### GetCreatedBy

`func (o *ApiDashboard) GetCreatedBy() int64`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *ApiDashboard) GetCreatedByOk() (*int64, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *ApiDashboard) SetCreatedBy(v int64)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *ApiDashboard) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetModifiedBy

`func (o *ApiDashboard) GetModifiedBy() int64`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *ApiDashboard) GetModifiedByOk() (*int64, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *ApiDashboard) SetModifiedBy(v int64)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *ApiDashboard) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *ApiDashboard) GetModifiedDate() string`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *ApiDashboard) GetModifiedDateOk() (*string, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *ApiDashboard) SetModifiedDate(v string)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *ApiDashboard) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetGlobalOverride

`func (o *ApiDashboard) GetGlobalOverride() bool`

GetGlobalOverride returns the GlobalOverride field if non-nil, zero value otherwise.

### GetGlobalOverrideOk

`func (o *ApiDashboard) GetGlobalOverrideOk() (*bool, bool)`

GetGlobalOverrideOk returns a tuple with the GlobalOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalOverride

`func (o *ApiDashboard) SetGlobalOverride(v bool)`

SetGlobalOverride sets GlobalOverride field to given value.

### HasGlobalOverride

`func (o *ApiDashboard) HasGlobalOverride() bool`

HasGlobalOverride returns a boolean if a field has been set.


### GetMigratedReport

`func (o *ApiDashboard) GetMigratedReport() bool`

GetMigratedReport returns the MigratedReport field if non-nil, zero value otherwise.

### GetMigratedReportOk

`func (o *ApiDashboard) GetMigratedReportOk() (*bool, bool)`

GetMigratedReportOk returns a tuple with the MigratedReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMigratedReport

`func (o *ApiDashboard) SetMigratedReport(v bool)`

SetMigratedReport sets MigratedReport field to given value.

### HasMigratedReport

`func (o *ApiDashboard) HasMigratedReport() bool`

HasMigratedReport returns a boolean if a field has been set.


### GetApiLink

`func (o *ApiDashboard) GetApiLink() []map[string]interface{}`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *ApiDashboard) GetApiLinkOk() ([]map[string]interface{}, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *ApiDashboard) SetApiLink(v []map[string]interface{})`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *ApiDashboard) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.


### GetDashboardId

`func (o *ApiDashboard) GetDashboardId() string`

GetDashboardId returns the DashboardId field if non-nil, zero value otherwise.

### GetDashboardIdOk

`func (o *ApiDashboard) GetDashboardIdOk() (*string, bool)`

GetDashboardIdOk returns a tuple with the DashboardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardId

`func (o *ApiDashboard) SetDashboardId(v string)`

SetDashboardId sets DashboardId field to given value.

### HasDashboardId

`func (o *ApiDashboard) HasDashboardId() bool`

HasDashboardId returns a boolean if a field has been set.


### GetTitle

`func (o *ApiDashboard) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *ApiDashboard) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *ApiDashboard) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *ApiDashboard) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetIsBuiltIn

`func (o *ApiDashboard) GetIsBuiltIn() bool`

GetIsBuiltIn returns the IsBuiltIn field if non-nil, zero value otherwise.

### GetIsBuiltInOk

`func (o *ApiDashboard) GetIsBuiltInOk() (*bool, bool)`

GetIsBuiltInOk returns a tuple with the IsBuiltIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBuiltIn

`func (o *ApiDashboard) SetIsBuiltIn(v bool)`

SetIsBuiltIn sets IsBuiltIn field to given value.

### HasIsBuiltIn

`func (o *ApiDashboard) HasIsBuiltIn() bool`

HasIsBuiltIn returns a boolean if a field has been set.


### GetAid

`func (o *ApiDashboard) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *ApiDashboard) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *ApiDashboard) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *ApiDashboard) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetDashboardCreatedBy

`func (o *ApiDashboard) GetDashboardCreatedBy() string`

GetDashboardCreatedBy returns the DashboardCreatedBy field if non-nil, zero value otherwise.

### GetDashboardCreatedByOk

`func (o *ApiDashboard) GetDashboardCreatedByOk() (*string, bool)`

GetDashboardCreatedByOk returns a tuple with the DashboardCreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardCreatedBy

`func (o *ApiDashboard) SetDashboardCreatedBy(v string)`

SetDashboardCreatedBy sets DashboardCreatedBy field to given value.

### HasDashboardCreatedBy

`func (o *ApiDashboard) HasDashboardCreatedBy() bool`

HasDashboardCreatedBy returns a boolean if a field has been set.


### GetDashboardModifiedBy

`func (o *ApiDashboard) GetDashboardModifiedBy() string`

GetDashboardModifiedBy returns the DashboardModifiedBy field if non-nil, zero value otherwise.

### GetDashboardModifiedByOk

`func (o *ApiDashboard) GetDashboardModifiedByOk() (*string, bool)`

GetDashboardModifiedByOk returns a tuple with the DashboardModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardModifiedBy

`func (o *ApiDashboard) SetDashboardModifiedBy(v string)`

SetDashboardModifiedBy sets DashboardModifiedBy field to given value.

### HasDashboardModifiedBy

`func (o *ApiDashboard) HasDashboardModifiedBy() bool`

HasDashboardModifiedBy returns a boolean if a field has been set.


### GetDashboardModifiedDate

`func (o *ApiDashboard) GetDashboardModifiedDate() time.Time`

GetDashboardModifiedDate returns the DashboardModifiedDate field if non-nil, zero value otherwise.

### GetDashboardModifiedDateOk

`func (o *ApiDashboard) GetDashboardModifiedDateOk() (*time.Time, bool)`

GetDashboardModifiedDateOk returns a tuple with the DashboardModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardModifiedDate

`func (o *ApiDashboard) SetDashboardModifiedDate(v time.Time)`

SetDashboardModifiedDate sets DashboardModifiedDate field to given value.

### HasDashboardModifiedDate

`func (o *ApiDashboard) HasDashboardModifiedDate() bool`

HasDashboardModifiedDate returns a boolean if a field has been set.


### GetIsPrivate

`func (o *ApiDashboard) GetIsPrivate() bool`

GetIsPrivate returns the IsPrivate field if non-nil, zero value otherwise.

### GetIsPrivateOk

`func (o *ApiDashboard) GetIsPrivateOk() (*bool, bool)`

GetIsPrivateOk returns a tuple with the IsPrivate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrivate

`func (o *ApiDashboard) SetIsPrivate(v bool)`

SetIsPrivate sets IsPrivate field to given value.

### HasIsPrivate

`func (o *ApiDashboard) HasIsPrivate() bool`

HasIsPrivate returns a boolean if a field has been set.


### GetIsDefaultForUser

`func (o *ApiDashboard) GetIsDefaultForUser() bool`

GetIsDefaultForUser returns the IsDefaultForUser field if non-nil, zero value otherwise.

### GetIsDefaultForUserOk

`func (o *ApiDashboard) GetIsDefaultForUserOk() (*bool, bool)`

GetIsDefaultForUserOk returns a tuple with the IsDefaultForUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultForUser

`func (o *ApiDashboard) SetIsDefaultForUser(v bool)`

SetIsDefaultForUser sets IsDefaultForUser field to given value.

### HasIsDefaultForUser

`func (o *ApiDashboard) HasIsDefaultForUser() bool`

HasIsDefaultForUser returns a boolean if a field has been set.


### GetIsDefaultForAccount

`func (o *ApiDashboard) GetIsDefaultForAccount() bool`

GetIsDefaultForAccount returns the IsDefaultForAccount field if non-nil, zero value otherwise.

### GetIsDefaultForAccountOk

`func (o *ApiDashboard) GetIsDefaultForAccountOk() (*bool, bool)`

GetIsDefaultForAccountOk returns a tuple with the IsDefaultForAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultForAccount

`func (o *ApiDashboard) SetIsDefaultForAccount(v bool)`

SetIsDefaultForAccount sets IsDefaultForAccount field to given value.

### HasIsDefaultForAccount

`func (o *ApiDashboard) HasIsDefaultForAccount() bool`

HasIsDefaultForAccount returns a boolean if a field has been set.


### GetWidgets

`func (o *ApiDashboard) GetWidgets() []ApiWidget`

GetWidgets returns the Widgets field if non-nil, zero value otherwise.

### GetWidgetsOk

`func (o *ApiDashboard) GetWidgetsOk() ([]ApiWidget, bool)`

GetWidgetsOk returns a tuple with the Widgets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidgets

`func (o *ApiDashboard) SetWidgets(v []ApiWidget)`

SetWidgets sets Widgets field to given value.

### HasWidgets

`func (o *ApiDashboard) HasWidgets() bool`

HasWidgets returns a boolean if a field has been set.


### GetDescription

`func (o *ApiDashboard) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *ApiDashboard) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *ApiDashboard) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *ApiDashboard) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetDefaultTimespan

`func (o *ApiDashboard) GetDefaultTimespan() DefaultTimespan`

GetDefaultTimespan returns the DefaultTimespan field if non-nil, zero value otherwise.

### GetDefaultTimespanOk

`func (o *ApiDashboard) GetDefaultTimespanOk() (*DefaultTimespan, bool)`

GetDefaultTimespanOk returns a tuple with the DefaultTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultTimespan

`func (o *ApiDashboard) SetDefaultTimespan(v DefaultTimespan)`

SetDefaultTimespan sets DefaultTimespan field to given value.

### HasDefaultTimespan

`func (o *ApiDashboard) HasDefaultTimespan() bool`

HasDefaultTimespan returns a boolean if a field has been set.


### GetIsGlobalOverride

`func (o *ApiDashboard) GetIsGlobalOverride() bool`

GetIsGlobalOverride returns the IsGlobalOverride field if non-nil, zero value otherwise.

### GetIsGlobalOverrideOk

`func (o *ApiDashboard) GetIsGlobalOverrideOk() (*bool, bool)`

GetIsGlobalOverrideOk returns a tuple with the IsGlobalOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobalOverride

`func (o *ApiDashboard) SetIsGlobalOverride(v bool)`

SetIsGlobalOverride sets IsGlobalOverride field to given value.

### HasIsGlobalOverride

`func (o *ApiDashboard) HasIsGlobalOverride() bool`

HasIsGlobalOverride returns a boolean if a field has been set.


### GetIsMigratedReport

`func (o *ApiDashboard) GetIsMigratedReport() bool`

GetIsMigratedReport returns the IsMigratedReport field if non-nil, zero value otherwise.

### GetIsMigratedReportOk

`func (o *ApiDashboard) GetIsMigratedReportOk() (*bool, bool)`

GetIsMigratedReportOk returns a tuple with the IsMigratedReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMigratedReport

`func (o *ApiDashboard) SetIsMigratedReport(v bool)`

SetIsMigratedReport sets IsMigratedReport field to given value.

### HasIsMigratedReport

`func (o *ApiDashboard) HasIsMigratedReport() bool`

HasIsMigratedReport returns a boolean if a field has been set.


### GetLayout

`func (o *ApiDashboard) GetLayout() DashboardLayout`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *ApiDashboard) GetLayoutOk() (*DashboardLayout, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *ApiDashboard) SetLayout(v DashboardLayout)`

SetLayout sets Layout field to given value.

### HasLayout

`func (o *ApiDashboard) HasLayout() bool`

HasLayout returns a boolean if a field has been set.


### GetSchedule

`func (o *ApiDashboard) GetSchedule() DashboardSchedule`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *ApiDashboard) GetScheduleOk() (*DashboardSchedule, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *ApiDashboard) SetSchedule(v DashboardSchedule)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *ApiDashboard) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.


### GetRefreshRate

`func (o *ApiDashboard) GetRefreshRate() RefreshRate`

GetRefreshRate returns the RefreshRate field if non-nil, zero value otherwise.

### GetRefreshRateOk

`func (o *ApiDashboard) GetRefreshRateOk() (*RefreshRate, bool)`

GetRefreshRateOk returns a tuple with the RefreshRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshRate

`func (o *ApiDashboard) SetRefreshRate(v RefreshRate)`

SetRefreshRate sets RefreshRate field to given value.

### HasRefreshRate

`func (o *ApiDashboard) HasRefreshRate() bool`

HasRefreshRate returns a boolean if a field has been set.


### GetLinks

`func (o *ApiDashboard) GetLinks() DashboardLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ApiDashboard) GetLinksOk() (*DashboardLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ApiDashboard) SetLinks(v DashboardLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ApiDashboard) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


