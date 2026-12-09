# AlertDetail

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
**State** | Pointer to [**State**](State.md) |  | [optional] 
**Severity** | Pointer to [**Severity**](Severity.md) |  | [optional] 
**AlertState** | Pointer to [**State**](State.md) |  | [optional] 
**AlertSeverity** | Pointer to [**Severity**](Severity.md) |  | [optional] 
**Details** | Pointer to [**[]AlertMetricDetail**](AlertMetricDetail.md) |  | [optional] 
**Embedded** | Pointer to [**AlertEmbedded**](AlertEmbedded.md) |  | [optional] 

## Methods

### NewAlertDetail

`func NewAlertDetail() *AlertDetail`

NewAlertDetail instantiates a new AlertDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertDetailWithDefaults

`func NewAlertDetailWithDefaults() *AlertDetail`

NewAlertDetailWithDefaults instantiates a new AlertDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AlertDetail) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AlertDetail) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AlertDetail) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *AlertDetail) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAlertType

`func (o *AlertDetail) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *AlertDetail) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *AlertDetail) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.

### HasAlertType

`func (o *AlertDetail) HasAlertType() bool`

HasAlertType returns a boolean if a field has been set.


### GetStartDate

`func (o *AlertDetail) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *AlertDetail) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *AlertDetail) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *AlertDetail) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *AlertDetail) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *AlertDetail) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *AlertDetail) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *AlertDetail) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetViolationCount

`func (o *AlertDetail) GetViolationCount() int32`

GetViolationCount returns the ViolationCount field if non-nil, zero value otherwise.

### GetViolationCountOk

`func (o *AlertDetail) GetViolationCountOk() (*int32, bool)`

GetViolationCountOk returns a tuple with the ViolationCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViolationCount

`func (o *AlertDetail) SetViolationCount(v int32)`

SetViolationCount sets ViolationCount field to given value.

### HasViolationCount

`func (o *AlertDetail) HasViolationCount() bool`

HasViolationCount returns a boolean if a field has been set.


### GetDuration

`func (o *AlertDetail) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *AlertDetail) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *AlertDetail) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *AlertDetail) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetSuppressed

`func (o *AlertDetail) GetSuppressed() bool`

GetSuppressed returns the Suppressed field if non-nil, zero value otherwise.

### GetSuppressedOk

`func (o *AlertDetail) GetSuppressedOk() (*bool, bool)`

GetSuppressedOk returns a tuple with the Suppressed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressed

`func (o *AlertDetail) SetSuppressed(v bool)`

SetSuppressed sets Suppressed field to given value.

### HasSuppressed

`func (o *AlertDetail) HasSuppressed() bool`

HasSuppressed returns a boolean if a field has been set.


### GetMeta

`func (o *AlertDetail) GetMeta() AlertMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *AlertDetail) GetMetaOk() (*AlertMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *AlertDetail) SetMeta(v AlertMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *AlertDetail) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


### GetLinks

`func (o *AlertDetail) GetLinks() AlertLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AlertDetail) GetLinksOk() (*AlertLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AlertDetail) SetLinks(v AlertLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AlertDetail) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetState

`func (o *AlertDetail) GetState() State`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *AlertDetail) GetStateOk() (*State, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *AlertDetail) SetState(v State)`

SetState sets State field to given value.

### HasState

`func (o *AlertDetail) HasState() bool`

HasState returns a boolean if a field has been set.


### GetSeverity

`func (o *AlertDetail) GetSeverity() Severity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *AlertDetail) GetSeverityOk() (*Severity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *AlertDetail) SetSeverity(v Severity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *AlertDetail) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetAlertState

`func (o *AlertDetail) GetAlertState() State`

GetAlertState returns the AlertState field if non-nil, zero value otherwise.

### GetAlertStateOk

`func (o *AlertDetail) GetAlertStateOk() (*State, bool)`

GetAlertStateOk returns a tuple with the AlertState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertState

`func (o *AlertDetail) SetAlertState(v State)`

SetAlertState sets AlertState field to given value.

### HasAlertState

`func (o *AlertDetail) HasAlertState() bool`

HasAlertState returns a boolean if a field has been set.


### GetAlertSeverity

`func (o *AlertDetail) GetAlertSeverity() Severity`

GetAlertSeverity returns the AlertSeverity field if non-nil, zero value otherwise.

### GetAlertSeverityOk

`func (o *AlertDetail) GetAlertSeverityOk() (*Severity, bool)`

GetAlertSeverityOk returns a tuple with the AlertSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSeverity

`func (o *AlertDetail) SetAlertSeverity(v Severity)`

SetAlertSeverity sets AlertSeverity field to given value.

### HasAlertSeverity

`func (o *AlertDetail) HasAlertSeverity() bool`

HasAlertSeverity returns a boolean if a field has been set.


### GetDetails

`func (o *AlertDetail) GetDetails() []AlertMetricDetail`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *AlertDetail) GetDetailsOk() ([]AlertMetricDetail, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *AlertDetail) SetDetails(v []AlertMetricDetail)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *AlertDetail) HasDetails() bool`

HasDetails returns a boolean if a field has been set.


### GetEmbedded

`func (o *AlertDetail) GetEmbedded() AlertEmbedded`

GetEmbedded returns the Embedded field if non-nil, zero value otherwise.

### GetEmbeddedOk

`func (o *AlertDetail) GetEmbeddedOk() (*AlertEmbedded, bool)`

GetEmbeddedOk returns a tuple with the Embedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmbedded

`func (o *AlertDetail) SetEmbedded(v AlertEmbedded)`

SetEmbedded sets Embedded field to given value.

### HasEmbedded

`func (o *AlertDetail) HasEmbedded() bool`

HasEmbedded returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


