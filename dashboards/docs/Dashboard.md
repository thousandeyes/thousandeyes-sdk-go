# Dashboard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**GlobalFilterId** | Pointer to **string** | Default global dashboard filter ID (obtained from &#x60;/dashboards/filters&#x60; endpoint). | [optional] 
**DashboardId** | Pointer to **string** | Identifier of a dashboard. | [optional] [readonly] 
**Title** | Pointer to **string** | Title of a dashboard. | [optional] 
**IsBuiltIn** | Pointer to **bool** | Indicates if a dashboard is built-in. True for built-in dashboards, false for user-created dashboards. | [optional] [readonly] 
**Aid** | Pointer to **string** | Identifier for the account group associated with a dashboard. | [optional] [readonly] 
**CreatedBy** | Pointer to **string** | Identifier for the user that created a dashboard. | [optional] [readonly] 
**ModifiedBy** | Pointer to **string** | Identifier for the user that last modified a dashboard. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC date/time when a dashboard was last modified (ISO date-time format). | [optional] [readonly] 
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

### NewDashboard

`func NewDashboard() *Dashboard`

NewDashboard instantiates a new Dashboard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardWithDefaults

`func NewDashboardWithDefaults() *Dashboard`

NewDashboardWithDefaults instantiates a new Dashboard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetGlobalFilterId

`func (o *Dashboard) GetGlobalFilterId() string`

GetGlobalFilterId returns the GlobalFilterId field if non-nil, zero value otherwise.

### GetGlobalFilterIdOk

`func (o *Dashboard) GetGlobalFilterIdOk() (*string, bool)`

GetGlobalFilterIdOk returns a tuple with the GlobalFilterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalFilterId

`func (o *Dashboard) SetGlobalFilterId(v string)`

SetGlobalFilterId sets GlobalFilterId field to given value.

### HasGlobalFilterId

`func (o *Dashboard) HasGlobalFilterId() bool`

HasGlobalFilterId returns a boolean if a field has been set.


### GetDashboardId

`func (o *Dashboard) GetDashboardId() string`

GetDashboardId returns the DashboardId field if non-nil, zero value otherwise.

### GetDashboardIdOk

`func (o *Dashboard) GetDashboardIdOk() (*string, bool)`

GetDashboardIdOk returns a tuple with the DashboardId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardId

`func (o *Dashboard) SetDashboardId(v string)`

SetDashboardId sets DashboardId field to given value.

### HasDashboardId

`func (o *Dashboard) HasDashboardId() bool`

HasDashboardId returns a boolean if a field has been set.


### GetTitle

`func (o *Dashboard) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *Dashboard) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *Dashboard) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *Dashboard) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetIsBuiltIn

`func (o *Dashboard) GetIsBuiltIn() bool`

GetIsBuiltIn returns the IsBuiltIn field if non-nil, zero value otherwise.

### GetIsBuiltInOk

`func (o *Dashboard) GetIsBuiltInOk() (*bool, bool)`

GetIsBuiltInOk returns a tuple with the IsBuiltIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsBuiltIn

`func (o *Dashboard) SetIsBuiltIn(v bool)`

SetIsBuiltIn sets IsBuiltIn field to given value.

### HasIsBuiltIn

`func (o *Dashboard) HasIsBuiltIn() bool`

HasIsBuiltIn returns a boolean if a field has been set.


### GetAid

`func (o *Dashboard) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *Dashboard) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *Dashboard) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *Dashboard) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetCreatedBy

`func (o *Dashboard) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *Dashboard) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *Dashboard) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *Dashboard) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetModifiedBy

`func (o *Dashboard) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *Dashboard) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *Dashboard) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *Dashboard) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *Dashboard) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *Dashboard) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *Dashboard) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *Dashboard) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetIsPrivate

`func (o *Dashboard) GetIsPrivate() bool`

GetIsPrivate returns the IsPrivate field if non-nil, zero value otherwise.

### GetIsPrivateOk

`func (o *Dashboard) GetIsPrivateOk() (*bool, bool)`

GetIsPrivateOk returns a tuple with the IsPrivate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrivate

`func (o *Dashboard) SetIsPrivate(v bool)`

SetIsPrivate sets IsPrivate field to given value.

### HasIsPrivate

`func (o *Dashboard) HasIsPrivate() bool`

HasIsPrivate returns a boolean if a field has been set.


### GetIsDefaultForUser

`func (o *Dashboard) GetIsDefaultForUser() bool`

GetIsDefaultForUser returns the IsDefaultForUser field if non-nil, zero value otherwise.

### GetIsDefaultForUserOk

`func (o *Dashboard) GetIsDefaultForUserOk() (*bool, bool)`

GetIsDefaultForUserOk returns a tuple with the IsDefaultForUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultForUser

`func (o *Dashboard) SetIsDefaultForUser(v bool)`

SetIsDefaultForUser sets IsDefaultForUser field to given value.

### HasIsDefaultForUser

`func (o *Dashboard) HasIsDefaultForUser() bool`

HasIsDefaultForUser returns a boolean if a field has been set.


### GetIsDefaultForAccount

`func (o *Dashboard) GetIsDefaultForAccount() bool`

GetIsDefaultForAccount returns the IsDefaultForAccount field if non-nil, zero value otherwise.

### GetIsDefaultForAccountOk

`func (o *Dashboard) GetIsDefaultForAccountOk() (*bool, bool)`

GetIsDefaultForAccountOk returns a tuple with the IsDefaultForAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultForAccount

`func (o *Dashboard) SetIsDefaultForAccount(v bool)`

SetIsDefaultForAccount sets IsDefaultForAccount field to given value.

### HasIsDefaultForAccount

`func (o *Dashboard) HasIsDefaultForAccount() bool`

HasIsDefaultForAccount returns a boolean if a field has been set.


### GetWidgets

`func (o *Dashboard) GetWidgets() []ApiWidget`

GetWidgets returns the Widgets field if non-nil, zero value otherwise.

### GetWidgetsOk

`func (o *Dashboard) GetWidgetsOk() ([]ApiWidget, bool)`

GetWidgetsOk returns a tuple with the Widgets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidgets

`func (o *Dashboard) SetWidgets(v []ApiWidget)`

SetWidgets sets Widgets field to given value.

### HasWidgets

`func (o *Dashboard) HasWidgets() bool`

HasWidgets returns a boolean if a field has been set.


### GetDescription

`func (o *Dashboard) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Dashboard) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Dashboard) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Dashboard) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetDefaultTimespan

`func (o *Dashboard) GetDefaultTimespan() DefaultTimespan`

GetDefaultTimespan returns the DefaultTimespan field if non-nil, zero value otherwise.

### GetDefaultTimespanOk

`func (o *Dashboard) GetDefaultTimespanOk() (*DefaultTimespan, bool)`

GetDefaultTimespanOk returns a tuple with the DefaultTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultTimespan

`func (o *Dashboard) SetDefaultTimespan(v DefaultTimespan)`

SetDefaultTimespan sets DefaultTimespan field to given value.

### HasDefaultTimespan

`func (o *Dashboard) HasDefaultTimespan() bool`

HasDefaultTimespan returns a boolean if a field has been set.


### GetIsGlobalOverride

`func (o *Dashboard) GetIsGlobalOverride() bool`

GetIsGlobalOverride returns the IsGlobalOverride field if non-nil, zero value otherwise.

### GetIsGlobalOverrideOk

`func (o *Dashboard) GetIsGlobalOverrideOk() (*bool, bool)`

GetIsGlobalOverrideOk returns a tuple with the IsGlobalOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobalOverride

`func (o *Dashboard) SetIsGlobalOverride(v bool)`

SetIsGlobalOverride sets IsGlobalOverride field to given value.

### HasIsGlobalOverride

`func (o *Dashboard) HasIsGlobalOverride() bool`

HasIsGlobalOverride returns a boolean if a field has been set.


### GetIsMigratedReport

`func (o *Dashboard) GetIsMigratedReport() bool`

GetIsMigratedReport returns the IsMigratedReport field if non-nil, zero value otherwise.

### GetIsMigratedReportOk

`func (o *Dashboard) GetIsMigratedReportOk() (*bool, bool)`

GetIsMigratedReportOk returns a tuple with the IsMigratedReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMigratedReport

`func (o *Dashboard) SetIsMigratedReport(v bool)`

SetIsMigratedReport sets IsMigratedReport field to given value.

### HasIsMigratedReport

`func (o *Dashboard) HasIsMigratedReport() bool`

HasIsMigratedReport returns a boolean if a field has been set.


### GetLayout

`func (o *Dashboard) GetLayout() DashboardLayout`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *Dashboard) GetLayoutOk() (*DashboardLayout, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *Dashboard) SetLayout(v DashboardLayout)`

SetLayout sets Layout field to given value.

### HasLayout

`func (o *Dashboard) HasLayout() bool`

HasLayout returns a boolean if a field has been set.


### GetSchedule

`func (o *Dashboard) GetSchedule() DashboardSchedule`

GetSchedule returns the Schedule field if non-nil, zero value otherwise.

### GetScheduleOk

`func (o *Dashboard) GetScheduleOk() (*DashboardSchedule, bool)`

GetScheduleOk returns a tuple with the Schedule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSchedule

`func (o *Dashboard) SetSchedule(v DashboardSchedule)`

SetSchedule sets Schedule field to given value.

### HasSchedule

`func (o *Dashboard) HasSchedule() bool`

HasSchedule returns a boolean if a field has been set.


### GetRefreshRate

`func (o *Dashboard) GetRefreshRate() RefreshRate`

GetRefreshRate returns the RefreshRate field if non-nil, zero value otherwise.

### GetRefreshRateOk

`func (o *Dashboard) GetRefreshRateOk() (*RefreshRate, bool)`

GetRefreshRateOk returns a tuple with the RefreshRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshRate

`func (o *Dashboard) SetRefreshRate(v RefreshRate)`

SetRefreshRate sets RefreshRate field to given value.

### HasRefreshRate

`func (o *Dashboard) HasRefreshRate() bool`

HasRefreshRate returns a boolean if a field has been set.


### GetLinks

`func (o *Dashboard) GetLinks() DashboardLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Dashboard) GetLinksOk() (*DashboardLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Dashboard) SetLinks(v DashboardLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Dashboard) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


