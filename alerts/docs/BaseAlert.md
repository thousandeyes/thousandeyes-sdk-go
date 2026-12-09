# BaseAlert

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | A unique ID for each individual alert occurrence. | [optional] [readonly] 
**AlertType** | Pointer to [**AlertType**](AlertType.md) |  | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**ViolationCount** | Pointer to **int32** | Number of sources that meet the alert criteria. | [optional] 
**Duration** | Pointer to **int64** | Duration in seconds the alert was active | [optional] 
**Suppressed** | Pointer to **bool** | Indicates whether the alert is currently suppressed by a real-time ASW. | [optional] 
**Meta** | Pointer to [**AlertMeta**](AlertMeta.md) |  | [optional] 
**Links** | Pointer to [**AlertLinks**](AlertLinks.md) |  | [optional] 

## Methods

### NewBaseAlert

`func NewBaseAlert() *BaseAlert`

NewBaseAlert instantiates a new BaseAlert object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBaseAlertWithDefaults

`func NewBaseAlertWithDefaults() *BaseAlert`

NewBaseAlertWithDefaults instantiates a new BaseAlert object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *BaseAlert) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *BaseAlert) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *BaseAlert) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *BaseAlert) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAlertType

`func (o *BaseAlert) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *BaseAlert) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *BaseAlert) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.

### HasAlertType

`func (o *BaseAlert) HasAlertType() bool`

HasAlertType returns a boolean if a field has been set.


### GetStartDate

`func (o *BaseAlert) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *BaseAlert) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *BaseAlert) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *BaseAlert) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *BaseAlert) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *BaseAlert) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *BaseAlert) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *BaseAlert) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetViolationCount

`func (o *BaseAlert) GetViolationCount() int32`

GetViolationCount returns the ViolationCount field if non-nil, zero value otherwise.

### GetViolationCountOk

`func (o *BaseAlert) GetViolationCountOk() (*int32, bool)`

GetViolationCountOk returns a tuple with the ViolationCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViolationCount

`func (o *BaseAlert) SetViolationCount(v int32)`

SetViolationCount sets ViolationCount field to given value.

### HasViolationCount

`func (o *BaseAlert) HasViolationCount() bool`

HasViolationCount returns a boolean if a field has been set.


### GetDuration

`func (o *BaseAlert) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *BaseAlert) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *BaseAlert) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *BaseAlert) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetSuppressed

`func (o *BaseAlert) GetSuppressed() bool`

GetSuppressed returns the Suppressed field if non-nil, zero value otherwise.

### GetSuppressedOk

`func (o *BaseAlert) GetSuppressedOk() (*bool, bool)`

GetSuppressedOk returns a tuple with the Suppressed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressed

`func (o *BaseAlert) SetSuppressed(v bool)`

SetSuppressed sets Suppressed field to given value.

### HasSuppressed

`func (o *BaseAlert) HasSuppressed() bool`

HasSuppressed returns a boolean if a field has been set.


### GetMeta

`func (o *BaseAlert) GetMeta() AlertMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *BaseAlert) GetMetaOk() (*AlertMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *BaseAlert) SetMeta(v AlertMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *BaseAlert) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


### GetLinks

`func (o *BaseAlert) GetLinks() AlertLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BaseAlert) GetLinksOk() (*AlertLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BaseAlert) SetLinks(v AlertLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BaseAlert) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


