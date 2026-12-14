# AlertSuppressionWindow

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
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAlertSuppressionWindow

`func NewAlertSuppressionWindow() *AlertSuppressionWindow`

NewAlertSuppressionWindow instantiates a new AlertSuppressionWindow object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertSuppressionWindowWithDefaults

`func NewAlertSuppressionWindowWithDefaults() *AlertSuppressionWindow`

NewAlertSuppressionWindowWithDefaults instantiates a new AlertSuppressionWindow object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlertSuppressionWindowId

`func (o *AlertSuppressionWindow) GetAlertSuppressionWindowId() string`

GetAlertSuppressionWindowId returns the AlertSuppressionWindowId field if non-nil, zero value otherwise.

### GetAlertSuppressionWindowIdOk

`func (o *AlertSuppressionWindow) GetAlertSuppressionWindowIdOk() (*string, bool)`

GetAlertSuppressionWindowIdOk returns a tuple with the AlertSuppressionWindowId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSuppressionWindowId

`func (o *AlertSuppressionWindow) SetAlertSuppressionWindowId(v string)`

SetAlertSuppressionWindowId sets AlertSuppressionWindowId field to given value.

### HasAlertSuppressionWindowId

`func (o *AlertSuppressionWindow) HasAlertSuppressionWindowId() bool`

HasAlertSuppressionWindowId returns a boolean if a field has been set.


### GetName

`func (o *AlertSuppressionWindow) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AlertSuppressionWindow) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AlertSuppressionWindow) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *AlertSuppressionWindow) HasName() bool`

HasName returns a boolean if a field has been set.


### GetIsEnabled

`func (o *AlertSuppressionWindow) GetIsEnabled() bool`

GetIsEnabled returns the IsEnabled field if non-nil, zero value otherwise.

### GetIsEnabledOk

`func (o *AlertSuppressionWindow) GetIsEnabledOk() (*bool, bool)`

GetIsEnabledOk returns a tuple with the IsEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEnabled

`func (o *AlertSuppressionWindow) SetIsEnabled(v bool)`

SetIsEnabled sets IsEnabled field to given value.

### HasIsEnabled

`func (o *AlertSuppressionWindow) HasIsEnabled() bool`

HasIsEnabled returns a boolean if a field has been set.


### GetStatus

`func (o *AlertSuppressionWindow) GetStatus() AlertSuppressionWindowState`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AlertSuppressionWindow) GetStatusOk() (*AlertSuppressionWindowState, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AlertSuppressionWindow) SetStatus(v AlertSuppressionWindowState)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *AlertSuppressionWindow) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetStartDate

`func (o *AlertSuppressionWindow) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *AlertSuppressionWindow) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *AlertSuppressionWindow) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *AlertSuppressionWindow) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetDuration

`func (o *AlertSuppressionWindow) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *AlertSuppressionWindow) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *AlertSuppressionWindow) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *AlertSuppressionWindow) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetRepeat

`func (o *AlertSuppressionWindow) GetRepeat() Repeat`

GetRepeat returns the Repeat field if non-nil, zero value otherwise.

### GetRepeatOk

`func (o *AlertSuppressionWindow) GetRepeatOk() (*Repeat, bool)`

GetRepeatOk returns a tuple with the Repeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRepeat

`func (o *AlertSuppressionWindow) SetRepeat(v Repeat)`

SetRepeat sets Repeat field to given value.

### HasRepeat

`func (o *AlertSuppressionWindow) HasRepeat() bool`

HasRepeat returns a boolean if a field has been set.


### GetEndRepeat

`func (o *AlertSuppressionWindow) GetEndRepeat() EndRepeat`

GetEndRepeat returns the EndRepeat field if non-nil, zero value otherwise.

### GetEndRepeatOk

`func (o *AlertSuppressionWindow) GetEndRepeatOk() (*EndRepeat, bool)`

GetEndRepeatOk returns a tuple with the EndRepeat field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRepeat

`func (o *AlertSuppressionWindow) SetEndRepeat(v EndRepeat)`

SetEndRepeat sets EndRepeat field to given value.

### HasEndRepeat

`func (o *AlertSuppressionWindow) HasEndRepeat() bool`

HasEndRepeat returns a boolean if a field has been set.


### GetLinks

`func (o *AlertSuppressionWindow) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AlertSuppressionWindow) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AlertSuppressionWindow) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AlertSuppressionWindow) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


