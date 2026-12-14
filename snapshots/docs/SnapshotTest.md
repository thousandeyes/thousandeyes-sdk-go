# SnapshotTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Interval** | Pointer to [**TestInterval**](TestInterval.md) |  | [optional] [default to TESTINTERVAL__60]
**AlertsEnabled** | Pointer to **bool** | Indicates if alerts are enabled. | [optional] 
**Enabled** | Pointer to **bool** | Test is enabled. | [optional] [default to true]
**CreatedBy** | Pointer to **string** | User that created the test. | [optional] [readonly] 
**CreatedDate** | Pointer to **time.Time** | UTC created date (ISO date-time format). | [optional] [readonly] 
**Description** | Pointer to **string** | A description of the test. | [optional] 
**LiveShare** | Pointer to **bool** | Indicates if the test is shared with the account group. | [optional] [readonly] 
**ModifiedBy** | Pointer to **string** | User that modified the test. | [optional] [readonly] 
**ModifiedDate** | Pointer to **time.Time** | UTC last modification date (ISO date-time format). | [optional] [readonly] 
**SavedEvent** | Pointer to **bool** | Indicates if the test is a saved event.  **Note**: **Saved Events** are now called **Private Snapshots** in the user interface. This change does not affect API.  | [optional] [readonly] 
**TestId** | Pointer to **string** | Each test is assigned an unique ID; this is used to access test information and results from other endpoints. | [optional] [readonly] 
**TestName** | Pointer to **string** | The name of the test. Test name must be unique. | [optional] 
**Type** | Pointer to [**TestType**](TestType.md) |  | [optional] 
**Links** | Pointer to [**TestLinks**](TestLinks.md) |  | [optional] 

## Methods

### NewSnapshotTest

`func NewSnapshotTest() *SnapshotTest`

NewSnapshotTest instantiates a new SnapshotTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnapshotTestWithDefaults

`func NewSnapshotTestWithDefaults() *SnapshotTest`

NewSnapshotTestWithDefaults instantiates a new SnapshotTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetInterval

`func (o *SnapshotTest) GetInterval() TestInterval`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *SnapshotTest) GetIntervalOk() (*TestInterval, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *SnapshotTest) SetInterval(v TestInterval)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *SnapshotTest) HasInterval() bool`

HasInterval returns a boolean if a field has been set.


### GetAlertsEnabled

`func (o *SnapshotTest) GetAlertsEnabled() bool`

GetAlertsEnabled returns the AlertsEnabled field if non-nil, zero value otherwise.

### GetAlertsEnabledOk

`func (o *SnapshotTest) GetAlertsEnabledOk() (*bool, bool)`

GetAlertsEnabledOk returns a tuple with the AlertsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertsEnabled

`func (o *SnapshotTest) SetAlertsEnabled(v bool)`

SetAlertsEnabled sets AlertsEnabled field to given value.

### HasAlertsEnabled

`func (o *SnapshotTest) HasAlertsEnabled() bool`

HasAlertsEnabled returns a boolean if a field has been set.


### GetEnabled

`func (o *SnapshotTest) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *SnapshotTest) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *SnapshotTest) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *SnapshotTest) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetCreatedBy

`func (o *SnapshotTest) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *SnapshotTest) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *SnapshotTest) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *SnapshotTest) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.


### GetCreatedDate

`func (o *SnapshotTest) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *SnapshotTest) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *SnapshotTest) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.

### HasCreatedDate

`func (o *SnapshotTest) HasCreatedDate() bool`

HasCreatedDate returns a boolean if a field has been set.


### GetDescription

`func (o *SnapshotTest) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *SnapshotTest) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *SnapshotTest) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *SnapshotTest) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetLiveShare

`func (o *SnapshotTest) GetLiveShare() bool`

GetLiveShare returns the LiveShare field if non-nil, zero value otherwise.

### GetLiveShareOk

`func (o *SnapshotTest) GetLiveShareOk() (*bool, bool)`

GetLiveShareOk returns a tuple with the LiveShare field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLiveShare

`func (o *SnapshotTest) SetLiveShare(v bool)`

SetLiveShare sets LiveShare field to given value.

### HasLiveShare

`func (o *SnapshotTest) HasLiveShare() bool`

HasLiveShare returns a boolean if a field has been set.


### GetModifiedBy

`func (o *SnapshotTest) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *SnapshotTest) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *SnapshotTest) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *SnapshotTest) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.


### GetModifiedDate

`func (o *SnapshotTest) GetModifiedDate() time.Time`

GetModifiedDate returns the ModifiedDate field if non-nil, zero value otherwise.

### GetModifiedDateOk

`func (o *SnapshotTest) GetModifiedDateOk() (*time.Time, bool)`

GetModifiedDateOk returns a tuple with the ModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedDate

`func (o *SnapshotTest) SetModifiedDate(v time.Time)`

SetModifiedDate sets ModifiedDate field to given value.

### HasModifiedDate

`func (o *SnapshotTest) HasModifiedDate() bool`

HasModifiedDate returns a boolean if a field has been set.


### GetSavedEvent

`func (o *SnapshotTest) GetSavedEvent() bool`

GetSavedEvent returns the SavedEvent field if non-nil, zero value otherwise.

### GetSavedEventOk

`func (o *SnapshotTest) GetSavedEventOk() (*bool, bool)`

GetSavedEventOk returns a tuple with the SavedEvent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSavedEvent

`func (o *SnapshotTest) SetSavedEvent(v bool)`

SetSavedEvent sets SavedEvent field to given value.

### HasSavedEvent

`func (o *SnapshotTest) HasSavedEvent() bool`

HasSavedEvent returns a boolean if a field has been set.


### GetTestId

`func (o *SnapshotTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *SnapshotTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *SnapshotTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *SnapshotTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestName

`func (o *SnapshotTest) GetTestName() string`

GetTestName returns the TestName field if non-nil, zero value otherwise.

### GetTestNameOk

`func (o *SnapshotTest) GetTestNameOk() (*string, bool)`

GetTestNameOk returns a tuple with the TestName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestName

`func (o *SnapshotTest) SetTestName(v string)`

SetTestName sets TestName field to given value.

### HasTestName

`func (o *SnapshotTest) HasTestName() bool`

HasTestName returns a boolean if a field has been set.


### GetType

`func (o *SnapshotTest) GetType() TestType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SnapshotTest) GetTypeOk() (*TestType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SnapshotTest) SetType(v TestType)`

SetType sets Type field to given value.

### HasType

`func (o *SnapshotTest) HasType() bool`

HasType returns a boolean if a field has been set.


### GetLinks

`func (o *SnapshotTest) GetLinks() TestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SnapshotTest) GetLinksOk() (*TestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SnapshotTest) SetLinks(v TestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SnapshotTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


