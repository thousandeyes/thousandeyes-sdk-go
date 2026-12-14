# BgpTestRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CreatedBy** | Pointer to **string** | User that created the test. | [optional] [readonly] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**Description** | Pointer to **string** | A description of the test. | [optional] 
**LiveShare** | Pointer to **bool** | Indicates if the test is shared with the account group. | [optional] [readonly] 
**ModifiedBy** | Pointer to **string** | User that modified the test. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**SavedEvent** | Pointer to **bool** | Indicates if the test is a saved event.  **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.  | [optional] [readonly] 
**TestId** | Pointer to **string** | Each test is assigned an unique ID; this is used to access test information and results from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | The name of the test. Test name must be unique. | [optional] 
**Type** | Pointer to **string** |  | [optional] [readonly] 
**Links** | Pointer to [**TestLinks**](TestLinks.md) |  | [optional] 
**Enabled** | Pointer to **bool** | Test is enabled. | [optional] [default to true]
**IncludeCoveredPrefixes** | Pointer to **bool** | Indicate if queries for subprefixes detected under this prefix should included. | [optional] 
**UsePublicBgp** | Pointer to **bool** | Indicate if all available public BGP monitors should be used, when ommited defaults to &#x60;bgpMeasurements&#x60; value. | [optional] [default to true]
**AlertsEnabled** | Pointer to **bool** | Indicates if alerts are enabled. | [optional] 
**Prefix** | **string** | a.b.c.d is a network address, with the prefix length defined as e. Prefixes can be any length from 8 to 24. | 
**Labels** | Pointer to **[]string** | Contains list of test label IDs (get &#x60;labelId&#x60; from &#x60;/labels&#x60; endpoint) | [optional] 
**Tags** | Pointer to **[]string** | Contains list of test tag IDs (get &#x60;id&#x60; from &#x60;/tags&#x60; endpoint). | [optional] 
**SharedWithAccounts** | Pointer to **[]string** | Contains list of account group IDs. Test is shared with the listed account groups (get &#x60;aid&#x60; from &#x60;/account-groups&#x60; endpoint) | [optional] 
**AlertRules** | Pointer to **[]string** | List of alert rules IDs to apply to the test (get &#x60;ruleId&#x60; from &#x60;/alerts/rules&#x60; endpoint. If &#x60;alertsEnabled&#x60; is set to &#x60;true&#x60; and &#x60;alertRules&#x60; is not included on test creation or update, applicable user default alert rules will be used) | [optional] 
**Monitors** | Pointer to **[]string** | Contains list of BGP monitor IDs (get &#x60;monitorId&#x60; from &#x60;/monitors&#x60; endpoint) | [optional] 

## Methods

### NewBgpTestRequest

`func NewBgpTestRequest(prefix string) *BgpTestRequest`

NewBgpTestRequest instantiates a new BgpTestRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpTestRequestWithDefaults

`func NewBgpTestRequestWithDefaults() *BgpTestRequest`

NewBgpTestRequestWithDefaults instantiates a new BgpTestRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCreatedBy

`func (o *BgpTestRequest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *BgpTestRequest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *BgpTestRequest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *BgpTestRequest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *BgpTestRequest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *BgpTestRequest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *BgpTestRequest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *BgpTestRequest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *BgpTestRequest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *BgpTestRequest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *BgpTestRequest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *BgpTestRequest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *BgpTestRequest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *BgpTestRequest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *BgpTestRequest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *BgpTestRequest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *BgpTestRequest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *BgpTestRequest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *BgpTestRequest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *BgpTestRequest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *BgpTestRequest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *BgpTestRequest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *BgpTestRequest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *BgpTestRequest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *BgpTestRequest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *BgpTestRequest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *BgpTestRequest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *BgpTestRequest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *BgpTestRequest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *BgpTestRequest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *BgpTestRequest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *BgpTestRequest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *BgpTestRequest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *BgpTestRequest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *BgpTestRequest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *BgpTestRequest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *BgpTestRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BgpTestRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BgpTestRequest) SetType(v string)`

SetType sets Type field to given value.

### HasType

`func (o *BgpTestRequest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *BgpTestRequest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BgpTestRequest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BgpTestRequest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BgpTestRequest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetEnabled

`func (o *BgpTestRequest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *BgpTestRequest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *BgpTestRequest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *BgpTestRequest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetIncludeCoveredPrefixes

`func (o *BgpTestRequest) GetIncludeCoveredPrefixes() bool`

GetIncludeCoveredPrefixes returns the IncludeCoveredPrefixes field if non-nil, zero value otherwise.

### GetIncludeCoveredPrefixesOk

`func (o *BgpTestRequest) GetIncludeCoveredPrefixesOk() (*bool, bool)`

GetIncludeCoveredPrefixesOk returns a tuple with the IncludeCoveredPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeCoveredPrefixes

`func (o *BgpTestRequest) SetIncludeCoveredPrefixes(v bool)`

SetIncludeCoveredPrefixes sets IncludeCoveredPrefixes field to given value.

### HasIncludeCoveredPrefixes

`func (o *BgpTestRequest) HasIncludeCoveredPrefixes() bool`

HasIncludeCoveredPrefixes returns a boolean if a field has been set.


### GetUsePublicBgp

`func (o *BgpTestRequest) GetUsePublicBgp() bool`

GetUsePublicBgp returns the UsePublicBgp field if non-nil, zero value otherwise.

### GetUsePublicBgpOk

`func (o *BgpTestRequest) GetUsePublicBgpOk() (*bool, bool)`

GetUsePublicBgpOk returns a tuple with the UsePublicBgp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsePublicBgp

`func (o *BgpTestRequest) SetUsePublicBgp(v bool)`

SetUsePublicBgp sets UsePublicBgp field to given value.

### HasUsePublicBgp

`func (o *BgpTestRequest) HasUsePublicBgp() bool`

HasUsePublicBgp returns a boolean if a field has been set.


### GetAlertsEnabled

`func (o *BgpTestRequest) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *BgpTestRequest) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *BgpTestRequest) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *BgpTestRequest) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetPrefix

`func (o *BgpTestRequest) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *BgpTestRequest) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *BgpTestRequest) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.


### GetLabels

`func (o *BgpTestRequest) GetLabels() []string`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *BgpTestRequest) GetLabelsOk() ([]string, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *BgpTestRequest) SetLabels(v []string)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *BgpTestRequest) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *BgpTestRequest) GetTags() []string`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *BgpTestRequest) GetTagsOk() ([]string, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *BgpTestRequest) SetTags(v []string)`

SetTags sets Tags field to given value.

### HasTags

`func (o *BgpTestRequest) HasTags() bool`

HasTags returns a boolean if a field has been set.


### GetSharedWithAccounts

`func (o *BgpTestRequest) GetSharedWithAccounts() []string`

GetSharedWithAccounts returns the SharedWithAccounts field if non-nil, zero value otherwise.

### GetSharedWithAccountsOk

`func (o *BgpTestRequest) GetSharedWithAccountsOk() ([]string, bool)`

GetSharedWithAccountsOk returns a tuple with the SharedWithAccounts field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSharedWithAccounts

`func (o *BgpTestRequest) SetSharedWithAccounts(v []string)`

SetSharedWithAccounts sets SharedWithAccounts field to given value.

### HasSharedWithAccounts

`func (o *BgpTestRequest) HasSharedWithAccounts() bool`

HasSharedWithAccounts returns a boolean if a field has been set.


### GetAlertRules

`func (o *BgpTestRequest) GetAlertRules() []string`

GetAlertRules returns the AlertRules field if non-nil, zero value otherwise.

### GetAlertRulesOk

`func (o *BgpTestRequest) GetAlertRulesOk() ([]string, bool)`

GetAlertRulesOk returns a tuple with the AlertRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertRules

`func (o *BgpTestRequest) SetAlertRules(v []string)`

SetAlertRules sets AlertRules field to given value.

### HasAlertRules

`func (o *BgpTestRequest) HasAlertRules() bool`

HasAlertRules returns a boolean if a field has been set.


### GetMonitors

`func (o *BgpTestRequest) GetMonitors() []string`

GetMonitors returns the Monitors field if non-nil, zero value otherwise.

### GetMonitorsOk

`func (o *BgpTestRequest) GetMonitorsOk() ([]string, bool)`

GetMonitorsOk returns a tuple with the Monitors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitors

`func (o *BgpTestRequest) SetMonitors(v []string)`

SetMonitors sets Monitors field to given value.

### HasMonitors

`func (o *BgpTestRequest) HasMonitors() bool`

HasMonitors returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


