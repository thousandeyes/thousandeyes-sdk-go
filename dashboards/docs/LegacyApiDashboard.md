# LegacyApiDashboard

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **int64** | Identifier for the account group associated with a dashboard. | [optional] [readonly] 
**CreatedBy** | Pointer to **int64** | Identifier for the user that created a dashboard. | [optional] [readonly] 
**ModifiedBy** | Pointer to **int64** | Identifier for the user that last modified a dashboard. | [optional] [readonly] 
**ModifiedDate** | Pointer to **string** | UTC date/time when a dashboard was last modified. | [optional] [readonly] 
**GlobalOverride** | Pointer to **bool** | When set to &#x60;true&#x60;, the defaultTimespan is used and overrides the widget&#39;s timespan. If set to &#x60;false&#x60;, the the widget&#39;s timespan is used. | [optional] 
**MigratedReport** | Pointer to **bool** | True if this dashboard was previously a report. | [optional] [readonly] 
**ApiLink** | Pointer to **[]map[string]interface{}** | A links array containing the self and the snapshots links. | [optional] 

## Methods

### NewLegacyApiDashboard

`func NewLegacyApiDashboard() *LegacyApiDashboard`

NewLegacyApiDashboard instantiates a new LegacyApiDashboard object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyApiDashboardWithDefaults

`func NewLegacyApiDashboardWithDefaults() *LegacyApiDashboard`

NewLegacyApiDashboardWithDefaults instantiates a new LegacyApiDashboard object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *LegacyApiDashboard) GetAccountId() int64`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *LegacyApiDashboard) GetAccountIdOk() (*int64, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *LegacyApiDashboard) SetAccountId(v int64)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *LegacyApiDashboard) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.


### GetCreatedBy

`func (o *LegacyApiDashboard) GetCreatedBy() int64`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *LegacyApiDashboard) GetCreatedByOk() (*int64, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *LegacyApiDashboard) SetCreatedBy(v int64)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *LegacyApiDashboard) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetModifiedBy

`func (o *LegacyApiDashboard) GetModifiedBy() int64`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *LegacyApiDashboard) GetModifiedByOk() (*int64, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *LegacyApiDashboard) SetModifiedBy(v int64)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *LegacyApiDashboard) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *LegacyApiDashboard) GetModifiedDate() string`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *LegacyApiDashboard) GetModifiedDateOk() (*string, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *LegacyApiDashboard) SetModifiedDate(v string)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *LegacyApiDashboard) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetGlobalOverride

`func (o *LegacyApiDashboard) GetGlobalOverride() bool`

GetGlobalOverride returns the GlobalOverride field if non-nil, zero value otherwise.

### GetGlobalOverrideOk

`func (o *LegacyApiDashboard) GetGlobalOverrideOk() (*bool, bool)`

GetGlobalOverrideOk returns a tuple with the GlobalOverride field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGlobalOverride

`func (o *LegacyApiDashboard) SetGlobalOverride(v bool)`

SetGlobalOverride sets GlobalOverride field to given value.

### HasGlobalOverride

`func (o *LegacyApiDashboard) HasGlobalOverride() bool`

HasGlobalOverride returns a boolean if a field has been set.


### GetMigratedReport

`func (o *LegacyApiDashboard) GetMigratedReport() bool`

GetMigratedReport returns the MigratedReport field if non-nil, zero value otherwise.

### GetMigratedReportOk

`func (o *LegacyApiDashboard) GetMigratedReportOk() (*bool, bool)`

GetMigratedReportOk returns a tuple with the MigratedReport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMigratedReport

`func (o *LegacyApiDashboard) SetMigratedReport(v bool)`

SetMigratedReport sets MigratedReport field to given value.

### HasMigratedReport

`func (o *LegacyApiDashboard) HasMigratedReport() bool`

HasMigratedReport returns a boolean if a field has been set.


### GetApiLink

`func (o *LegacyApiDashboard) GetApiLink() []map[string]interface{}`

GetApiLink returns the ApiLink field if non-nil, zero value otherwise.

### GetApiLinkOk

`func (o *LegacyApiDashboard) GetApiLinkOk() ([]map[string]interface{}, bool)`

GetApiLinkOk returns a tuple with the ApiLink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLink

`func (o *LegacyApiDashboard) SetApiLink(v []map[string]interface{})`

SetApiLink sets ApiLink field to given value.

### HasApiLink

`func (o *LegacyApiDashboard) HasApiLink() bool`

HasApiLink returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


