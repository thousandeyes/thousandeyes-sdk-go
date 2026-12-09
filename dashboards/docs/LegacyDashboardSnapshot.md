# LegacyDashboardSnapshot

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountId** | Pointer to **int64** | Identifier of the account group that the snapshot belongs to. | [optional] 
**CreatedDate** | Pointer to **string** | UTC date when dashboard snapshot was created. | [optional] 
**ExpirationDate** | Pointer to **string** | Expiration date of the snapshot. If unspecified, the snapshot expires 1 year from its creation date. The expiration date must be set within 5 years from the current date. | [optional] 
**Permalink** | Pointer to **string** | Hyperlink to dashboard snapshot in ThousandEyes Application | [optional] 
**ApiLinks** | Pointer to **[]map[string]interface{}** | A links array containing the self link. | [optional] 

## Methods

### NewLegacyDashboardSnapshot

`func NewLegacyDashboardSnapshot() *LegacyDashboardSnapshot`

NewLegacyDashboardSnapshot instantiates a new LegacyDashboardSnapshot object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyDashboardSnapshotWithDefaults

`func NewLegacyDashboardSnapshotWithDefaults() *LegacyDashboardSnapshot`

NewLegacyDashboardSnapshotWithDefaults instantiates a new LegacyDashboardSnapshot object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountId

`func (o *LegacyDashboardSnapshot) GetAccountId() int64`

GetAccountId returns the AccountId field if non-nil, zero value otherwise.

### GetAccountIdOk

`func (o *LegacyDashboardSnapshot) GetAccountIdOk() (*int64, bool)`

GetAccountIdOk returns a tuple with the AccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountId

`func (o *LegacyDashboardSnapshot) SetAccountId(v int64)`

SetAccountId sets AccountId field to given value.

### HasAccountId

`func (o *LegacyDashboardSnapshot) HasAccountId() bool`

HasAccountId returns a boolean if a field has been set.


### GetCreatedDate

`func (o *LegacyDashboardSnapshot) GetCreatedDate() string`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *LegacyDashboardSnapshot) GetCreatedDateOk() (*string, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *LegacyDashboardSnapshot) SetCreatedDate(v string)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *LegacyDashboardSnapshot) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetExpirationDate

`func (o *LegacyDashboardSnapshot) GetExpirationDate() string`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *LegacyDashboardSnapshot) GetExpirationDateOk() (*string, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *LegacyDashboardSnapshot) SetExpirationDate(v string)`

SetExpirationDate sets ExpirationDate field to given value.

### HasExpirationDate

`func (o *LegacyDashboardSnapshot) HasExpirationDate() bool`

HasExpirationDate returns a boolean if a field has been set.


### GetPermalink

`func (o *LegacyDashboardSnapshot) GetPermalink() string`

GetPermalink returns the Permalink field if non-nil, zero value otherwise.

### GetPermalinkOk

`func (o *LegacyDashboardSnapshot) GetPermalinkOk() (*string, bool)`

GetPermalinkOk returns a tuple with the Permalink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermalink

`func (o *LegacyDashboardSnapshot) SetPermalink(v string)`

SetPermalink sets Permalink field to given value.

### HasPermalink

`func (o *LegacyDashboardSnapshot) HasPermalink() bool`

HasPermalink returns a boolean if a field has been set.


### GetApiLinks

`func (o *LegacyDashboardSnapshot) GetApiLinks() []map[string]interface{}`

GetApiLinks returns the ApiLinks field if non-nil, zero value otherwise.

### GetApiLinksOk

`func (o *LegacyDashboardSnapshot) GetApiLinksOk() ([]map[string]interface{}, bool)`

GetApiLinksOk returns a tuple with the ApiLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLinks

`func (o *LegacyDashboardSnapshot) SetApiLinks(v []map[string]interface{})`

SetApiLinks sets ApiLinks field to given value.

### HasApiLinks

`func (o *LegacyDashboardSnapshot) HasApiLinks() bool`

HasApiLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


