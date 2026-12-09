# CloneDashboardRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Title** | Pointer to **string** | Title of the cloned dashboard. If omitted, the API generates a unique title. | [optional] 
**TagIds** | Pointer to **[]string** | Dashboard tag identifiers. An empty array clears tags from the clone; omission preserves the source dashboard&#39;s tags. | [optional] 
**Description** | Pointer to **string** | Description for the cloned dashboard. | [optional] 
**Layout** | Pointer to [**DashboardLayout**](DashboardLayout.md) |  | [optional] 
**DefaultTimespan** | Pointer to [**DefaultTimespan**](DefaultTimespan.md) |  | [optional] 
**IsGlobalOverride** | Pointer to **bool** | If &#x60;true&#x60;, the dashboard time range overrides local widget time settings. | [optional] 
**RefreshRate** | Pointer to [**CloneDashboardRefreshRate**](CloneDashboardRefreshRate.md) |  | [optional] 
**GlobalFilterId** | Pointer to **string** | Global filter applied to the cloned dashboard. If omitted, the source dashboard&#39;s filter is preserved when cloning within the same account group. When cloning across account groups, the filter is cleared. | [optional] 
**SharedAccountIds** | Pointer to **[]string** | Account group IDs with which to share the cloned dashboard. An empty array limits sharing to current account group. Omission does not share with other account groups. The &#x60;isPrivate&#x60; setting controls visibility within the current account group. Cannot be used together with &#x60;isSharedWithAllAccountGroups&#x3D;true&#x60; | [optional] 
**IsSharedWithAllAccountGroups** | Pointer to **bool** | When &#x60;true&#x60;, shares the cloned dashboard with all account groups available to the user. Cannot be used together with &#x60;sharedAccountIds&#x60;. | [optional] 
**IsPrivate** | Pointer to **bool** | When &#x60;true&#x60;, only the creator can view the cloned dashboard. Combining this property with &#x60;sharedAccountIds&#x60; or &#x60;isSharedWithAllAccountGroups&#x3D;true&#x60; returns &#x60;400 Bad Request&#x60;. Defaults to &#x60;false&#x60;. | [optional] [default to false]
**IsDefaultForUser** | Pointer to **bool** | When &#x60;true&#x60;, sets the cloned dashboard as the current user&#39;s default dashboard. | [optional] 
**IsDefaultForAccount** | Pointer to **bool** | When &#x60;true&#x60;, sets the cloned dashboard as the current account group&#39;s default dashboard. | [optional] 

## Methods

### NewCloneDashboardRequest

`func NewCloneDashboardRequest() *CloneDashboardRequest`

NewCloneDashboardRequest instantiates a new CloneDashboardRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCloneDashboardRequestWithDefaults

`func NewCloneDashboardRequestWithDefaults() *CloneDashboardRequest`

NewCloneDashboardRequestWithDefaults instantiates a new CloneDashboardRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTitle

`func (o *CloneDashboardRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *CloneDashboardRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *CloneDashboardRequest) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *CloneDashboardRequest) HasTitle() bool`

HasTitle returns a boolean if a field has been set.


### GetTagIds

`func (o *CloneDashboardRequest) GetTagIds() []string`

GetTagIds returns the TagIds field if non-nil, zero value otherwise.

### GetTagIdsOk

`func (o *CloneDashboardRequest) GetTagIdsOk() ([]string, bool)`

GetTagIdsOk returns a tuple with the TagIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTagIds

`func (o *CloneDashboardRequest) SetTagIds(v []string)`

SetTagIds sets TagIds field to given value.

### HasTagIds

`func (o *CloneDashboardRequest) HasTagIds() bool`

HasTagIds returns a boolean if a field has been set.


### GetDescription

`func (o *CloneDashboardRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *CloneDashboardRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *CloneDashboardRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *CloneDashboardRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLayout

`func (o *CloneDashboardRequest) GetLayout() DashboardLayout`

GetLayout returns the Layout field if non-nil, zero value otherwise.

### GetLayoutOk

`func (o *CloneDashboardRequest) GetLayoutOk() (*DashboardLayout, bool)`

GetLayoutOk returns a tuple with the Layout field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLayout

`func (o *CloneDashboardRequest) SetLayout(v DashboardLayout)`

SetLayout sets Layout field to given value.

### HasLayout

`func (o *CloneDashboardRequest) HasLayout() bool`

HasLayout returns a boolean if a field has been set.


### GetDefaultTimespan

`func (o *CloneDashboardRequest) GetDefaultTimespan() DefaultTimespan`

GetDefaultTimespan returns the DefaultTimespan field if non-nil, zero value otherwise.

### GetDefaultTimespanOk

`func (o *CloneDashboardRequest) GetDefaultTimespanOk() (*DefaultTimespan, bool)`

GetDefaultTimespanOk returns a tuple with the DefaultTimespan field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultTimespan

`func (o *CloneDashboardRequest) SetDefaultTimespan(v DefaultTimespan)`

SetDefaultTimespan sets DefaultTimespan field to given value.

### HasDefaultTimespan

`func (o *CloneDashboardRequest) HasDefaultTimespan() bool`

HasDefaultTimespan returns a boolean if a field has been set.


### GetIsGlobalOverride

`func (o *CloneDashboardRequest) GetIsGlobalOverride() bool`

GetIsGlobalOverride returns the IsGlobalOverride field if non-nil, zero value otherwise.

### GetIsGlobalOverrideOk

`func (o *CloneDashboardRequest) GetIsGlobalOverrideOk() (*bool, bool)`

GetIsGlobalOverrideOk returns a tuple with the IsGlobalOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsGlobalOverride

`func (o *CloneDashboardRequest) SetIsGlobalOverride(v bool)`

SetIsGlobalOverride sets IsGlobalOverride field to given value.

### HasIsGlobalOverride

`func (o *CloneDashboardRequest) HasIsGlobalOverride() bool`

HasIsGlobalOverride returns a boolean if a field has been set.


### GetRefreshRate

`func (o *CloneDashboardRequest) GetRefreshRate() CloneDashboardRefreshRate`

GetRefreshRate returns the RefreshRate field if non-nil, zero value otherwise.

### GetRefreshRateOk

`func (o *CloneDashboardRequest) GetRefreshRateOk() (*CloneDashboardRefreshRate, bool)`

GetRefreshRateOk returns a tuple with the RefreshRate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshRate

`func (o *CloneDashboardRequest) SetRefreshRate(v CloneDashboardRefreshRate)`

SetRefreshRate sets RefreshRate field to given value.

### HasRefreshRate

`func (o *CloneDashboardRequest) HasRefreshRate() bool`

HasRefreshRate returns a boolean if a field has been set.


### GetGlobalFilterId

`func (o *CloneDashboardRequest) GetGlobalFilterId() string`

GetGlobalFilterId returns the GlobalFilterId field if non-nil, zero value otherwise.

### GetGlobalFilterIdOk

`func (o *CloneDashboardRequest) GetGlobalFilterIdOk() (*string, bool)`

GetGlobalFilterIdOk returns a tuple with the GlobalFilterId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalFilterId

`func (o *CloneDashboardRequest) SetGlobalFilterId(v string)`

SetGlobalFilterId sets GlobalFilterId field to given value.

### HasGlobalFilterId

`func (o *CloneDashboardRequest) HasGlobalFilterId() bool`

HasGlobalFilterId returns a boolean if a field has been set.


### GetSharedAccountIds

`func (o *CloneDashboardRequest) GetSharedAccountIds() []string`

GetSharedAccountIds returns the SharedAccountIds field if non-nil, zero value otherwise.

### GetSharedAccountIdsOk

`func (o *CloneDashboardRequest) GetSharedAccountIdsOk() ([]string, bool)`

GetSharedAccountIdsOk returns a tuple with the SharedAccountIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedAccountIds

`func (o *CloneDashboardRequest) SetSharedAccountIds(v []string)`

SetSharedAccountIds sets SharedAccountIds field to given value.

### HasSharedAccountIds

`func (o *CloneDashboardRequest) HasSharedAccountIds() bool`

HasSharedAccountIds returns a boolean if a field has been set.


### GetIsSharedWithAllAccountGroups

`func (o *CloneDashboardRequest) GetIsSharedWithAllAccountGroups() bool`

GetIsSharedWithAllAccountGroups returns the IsSharedWithAllAccountGroups field if non-nil, zero value otherwise.

### GetIsSharedWithAllAccountGroupsOk

`func (o *CloneDashboardRequest) GetIsSharedWithAllAccountGroupsOk() (*bool, bool)`

GetIsSharedWithAllAccountGroupsOk returns a tuple with the IsSharedWithAllAccountGroups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSharedWithAllAccountGroups

`func (o *CloneDashboardRequest) SetIsSharedWithAllAccountGroups(v bool)`

SetIsSharedWithAllAccountGroups sets IsSharedWithAllAccountGroups field to given value.

### HasIsSharedWithAllAccountGroups

`func (o *CloneDashboardRequest) HasIsSharedWithAllAccountGroups() bool`

HasIsSharedWithAllAccountGroups returns a boolean if a field has been set.


### GetIsPrivate

`func (o *CloneDashboardRequest) GetIsPrivate() bool`

GetIsPrivate returns the IsPrivate field if non-nil, zero value otherwise.

### GetIsPrivateOk

`func (o *CloneDashboardRequest) GetIsPrivateOk() (*bool, bool)`

GetIsPrivateOk returns a tuple with the IsPrivate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPrivate

`func (o *CloneDashboardRequest) SetIsPrivate(v bool)`

SetIsPrivate sets IsPrivate field to given value.

### HasIsPrivate

`func (o *CloneDashboardRequest) HasIsPrivate() bool`

HasIsPrivate returns a boolean if a field has been set.


### GetIsDefaultForUser

`func (o *CloneDashboardRequest) GetIsDefaultForUser() bool`

GetIsDefaultForUser returns the IsDefaultForUser field if non-nil, zero value otherwise.

### GetIsDefaultForUserOk

`func (o *CloneDashboardRequest) GetIsDefaultForUserOk() (*bool, bool)`

GetIsDefaultForUserOk returns a tuple with the IsDefaultForUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultForUser

`func (o *CloneDashboardRequest) SetIsDefaultForUser(v bool)`

SetIsDefaultForUser sets IsDefaultForUser field to given value.

### HasIsDefaultForUser

`func (o *CloneDashboardRequest) HasIsDefaultForUser() bool`

HasIsDefaultForUser returns a boolean if a field has been set.


### GetIsDefaultForAccount

`func (o *CloneDashboardRequest) GetIsDefaultForAccount() bool`

GetIsDefaultForAccount returns the IsDefaultForAccount field if non-nil, zero value otherwise.

### GetIsDefaultForAccountOk

`func (o *CloneDashboardRequest) GetIsDefaultForAccountOk() (*bool, bool)`

GetIsDefaultForAccountOk returns a tuple with the IsDefaultForAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefaultForAccount

`func (o *CloneDashboardRequest) SetIsDefaultForAccount(v bool)`

SetIsDefaultForAccount sets IsDefaultForAccount field to given value.

### HasIsDefaultForAccount

`func (o *CloneDashboardRequest) HasIsDefaultForAccount() bool`

HasIsDefaultForAccount returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


