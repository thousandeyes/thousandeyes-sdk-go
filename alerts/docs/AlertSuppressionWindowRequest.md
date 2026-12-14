# AlertSuppressionWindowRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AlertSuppressionWindowId** | Pointer to **string** | Unique ID of the alert suppression window. | [optional] [readonly] 
**Name** | Pointer to **string** | Name of the alert suppression window. | [optional] 
**IsEnabled** | Pointer to **bool** | Set to &#x60;false&#x60; for &#x60;disabled&#x60;, &#x60;true&#x60; for &#x60;enabled&#x60;. | [optional] 
**Status** | Pointer to [**AlertSuppressionWindowState**](AlertSuppressionWindowState.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | The date/time when the alert suppression window starts (ISO date-time format). | [optional] 
**Duration** | Pointer to **int32** | Duration in seconds the suppression window is active. | [optional] 
**Repeat** | Pointer to [**Repeat**](Repeat.md) |  | [optional] 
**EndRepeat** | Pointer to [**EndRepeat**](EndRepeat.md) |  | [optional] 
**TestIds** | Pointer to **[]string** | List of test IDs to assign to the alert suppression window. | [optional] 

## Methods

### NewAlertSuppressionWindowRequest

`func NewAlertSuppressionWindowRequest() *AlertSuppressionWindowRequest`

NewAlertSuppressionWindowRequest instantiates a new AlertSuppressionWindowRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertSuppressionWindowRequestWithDefaults

`func NewAlertSuppressionWindowRequestWithDefaults() *AlertSuppressionWindowRequest`

NewAlertSuppressionWindowRequestWithDefaults instantiates a new AlertSuppressionWindowRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlertSuppressionWindowId

`func (o *AlertSuppressionWindowRequest) GetAlertSuppressionWindowId() string`

GetAlertSuppressionWindowId returns the AlertSuppressionWindowId field if non-nil, zero value otherwise.

### GetAlertSuppressionWindowIdOk

`func (o *AlertSuppressionWindowRequest) GetAlertSuppressionWindowIdOk() (*string, bool)`

GetAlertSuppressionWindowIdOk returns a tuple with the AlertSuppressionWindowId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSuppressionWindowId

`func (o *AlertSuppressionWindowRequest) SetAlertSuppressionWindowId(v string)`

SetAlertSuppressionWindowId sets AlertSuppressionWindowId field to given value.

### HasAlertSuppressionWindowId

`func (o *AlertSuppressionWindowRequest) HasAlertSuppressionWindowId() bool`

HasAlertSuppressionWindowId returns a boolean if a field has been set.


### GetName

`func (o *AlertSuppressionWindowRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AlertSuppressionWindowRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AlertSuppressionWindowRequest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AlertSuppressionWindowRequest) HasName() bool`

HasName returns a boolean if a field has been set.


### GetIsEnabled

`func (o *AlertSuppressionWindowRequest) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *AlertSuppressionWindowRequest) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *AlertSuppressionWindowRequest) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *AlertSuppressionWindowRequest) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetStatus

`func (o *AlertSuppressionWindowRequest) GetStatus() AlertSuppressionWindowState`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AlertSuppressionWindowRequest) GetStatusOk() (*AlertSuppressionWindowState, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AlertSuppressionWindowRequest) SetStatus(v AlertSuppressionWindowState)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AlertSuppressionWindowRequest) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetStartDate

`func (o *AlertSuppressionWindowRequest) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *AlertSuppressionWindowRequest) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *AlertSuppressionWindowRequest) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *AlertSuppressionWindowRequest) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetDuration

`func (o *AlertSuppressionWindowRequest) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *AlertSuppressionWindowRequest) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *AlertSuppressionWindowRequest) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *AlertSuppressionWindowRequest) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetRepeat

`func (o *AlertSuppressionWindowRequest) GetRepeat() Repeat`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *AlertSuppressionWindowRequest) GetRepeatOk() (*Repeat, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *AlertSuppressionWindowRequest) SetRepeat(v Repeat)`

SetRepeat sets Repeat field to given value.

### HasRepeat

`func (o *AlertSuppressionWindowRequest) HasRepeat() bool`

HasRepeat returns a boolean if a field has been set.


### GetEndRepeat

`func (o *AlertSuppressionWindowRequest) GetEndRepeat() EndRepeat`

GetEndRepeat returns the EndRepeat field if non-nil, zero value otherwise.

### GetEndRepeatOk

`func (o *AlertSuppressionWindowRequest) GetEndRepeatOk() (*EndRepeat, bool)`

GetEndRepeatOk returns a tuple with the EndRepeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRepeat

`func (o *AlertSuppressionWindowRequest) SetEndRepeat(v EndRepeat)`

SetEndRepeat sets EndRepeat field to given value.

### HasEndRepeat

`func (o *AlertSuppressionWindowRequest) HasEndRepeat() bool`

HasEndRepeat returns a boolean if a field has been set.


### GetTestIds

`func (o *AlertSuppressionWindowRequest) GetTestIds() []string`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *AlertSuppressionWindowRequest) GetTestIdsOk() ([]string, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *AlertSuppressionWindowRequest) SetTestIds(v []string)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *AlertSuppressionWindowRequest) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


