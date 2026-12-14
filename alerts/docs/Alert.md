# Alert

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
**AlertId** | Pointer to **string** | A unique ID for each individual alert occurrence. | [optional] [readonly] 
**DateStart** | Pointer to **string** | The start date and time for querying alerts. | [optional] [readonly] 
**DateEnd** | Pointer to **string** | The end date and time for querying alerts. | [optional] [readonly] 
**RuleId** | Pointer to **int64** | Unique ID of the rule. | [optional] [readonly] 
**State** | Pointer to **string** | Current state of the alert. Possible values: clear or trigger. | [optional] [readonly] 
**Severity** | Pointer to **string** | The severity of the alert. | [optional] 
**Permalink** | Pointer to **string** | Hyperlink to alerts list, with row expanded | [optional] 
**ApiLinks** | Pointer to **[]map[string]interface{}** | List of hyperlinks to other areas of the API | [optional] 
**AlertRuleId** | Pointer to **string** | Unique ID of the rule. | [optional] [readonly] 
**AlertState** | Pointer to [**State**](State.md) |  | [optional] 
**AlertSeverity** | Pointer to [**Severity**](Severity.md) |  | [optional] 

## Methods

### NewAlert

`func NewAlert() *Alert`

NewAlert instantiates a new Alert object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertWithDefaults

`func NewAlertWithDefaults() *Alert`

NewAlertWithDefaults instantiates a new Alert object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *Alert) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *Alert) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *Alert) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *Alert) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAlertType

`func (o *Alert) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *Alert) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *Alert) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.

### HasAlertType

`func (o *Alert) HasAlertType() bool`

HasAlertType returns a boolean if a field has been set.


### GetStartDate

`func (o *Alert) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *Alert) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *Alert) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *Alert) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *Alert) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *Alert) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *Alert) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *Alert) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetViolationCount

`func (o *Alert) GetViolationCount() int32`

GetViolationCount returns the ViolationCount field if non-nil, zero value otherwise.

### GetViolationCountOk

`func (o *Alert) GetViolationCountOk() (*int32, bool)`

GetViolationCountOk returns a tuple with the ViolationCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetViolationCount

`func (o *Alert) SetViolationCount(v int32)`

SetViolationCount sets ViolationCount field to given value.

### HasViolationCount

`func (o *Alert) HasViolationCount() bool`

HasViolationCount returns a boolean if a field has been set.


### GetDuration

`func (o *Alert) GetDuration() int64`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *Alert) GetDurationOk() (*int64, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *Alert) SetDuration(v int64)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *Alert) HasDuration() bool`

HasDuration returns a boolean if a field has been set.


### GetSuppressed

`func (o *Alert) GetSuppressed() bool`

GetSuppressed returns the Suppressed field if non-nil, zero value otherwise.

### GetSuppressedOk

`func (o *Alert) GetSuppressedOk() (*bool, bool)`

GetSuppressedOk returns a tuple with the Suppressed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressed

`func (o *Alert) SetSuppressed(v bool)`

SetSuppressed sets Suppressed field to given value.

### HasSuppressed

`func (o *Alert) HasSuppressed() bool`

HasSuppressed returns a boolean if a field has been set.


### GetMeta

`func (o *Alert) GetMeta() AlertMeta`

GetMeta returns the Meta field if non-nil, zero value otherwise.

### GetMetaOk

`func (o *Alert) GetMetaOk() (*AlertMeta, bool)`

GetMetaOk returns a tuple with the Meta field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMeta

`func (o *Alert) SetMeta(v AlertMeta)`

SetMeta sets Meta field to given value.

### HasMeta

`func (o *Alert) HasMeta() bool`

HasMeta returns a boolean if a field has been set.


### GetLinks

`func (o *Alert) GetLinks() AlertLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Alert) GetLinksOk() (*AlertLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Alert) SetLinks(v AlertLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Alert) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetAlertId

`func (o *Alert) GetAlertId() string`

GetAlertId returns the AlertId field if non-nil, zero value otherwise.

### GetAlertIdOk

`func (o *Alert) GetAlertIdOk() (*string, bool)`

GetAlertIdOk returns a tuple with the AlertId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertId

`func (o *Alert) SetAlertId(v string)`

SetAlertId sets AlertId field to given value.

### HasAlertId

`func (o *Alert) HasAlertId() bool`

HasAlertId returns a boolean if a field has been set.


### GetDateStart

`func (o *Alert) GetDateStart() string`

GetDateStart returns the DateStart field if non-nil, zero value otherwise.

### GetDateStartOk

`func (o *Alert) GetDateStartOk() (*string, bool)`

GetDateStartOk returns a tuple with the DateStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateStart

`func (o *Alert) SetDateStart(v string)`

SetDateStart sets DateStart field to given value.

### HasDateStart

`func (o *Alert) HasDateStart() bool`

HasDateStart returns a boolean if a field has been set.


### GetDateEnd

`func (o *Alert) GetDateEnd() string`

GetDateEnd returns the DateEnd field if non-nil, zero value otherwise.

### GetDateEndOk

`func (o *Alert) GetDateEndOk() (*string, bool)`

GetDateEndOk returns a tuple with the DateEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateEnd

`func (o *Alert) SetDateEnd(v string)`

SetDateEnd sets DateEnd field to given value.

### HasDateEnd

`func (o *Alert) HasDateEnd() bool`

HasDateEnd returns a boolean if a field has been set.


### GetRuleId

`func (o *Alert) GetRuleId() int64`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *Alert) GetRuleIdOk() (*int64, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *Alert) SetRuleId(v int64)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *Alert) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetState

`func (o *Alert) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *Alert) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *Alert) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *Alert) HasState() bool`

HasState returns a boolean if a field has been set.


### GetSeverity

`func (o *Alert) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *Alert) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *Alert) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *Alert) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetPermalink

`func (o *Alert) GetPermalink() string`

GetPermalink returns the Permalink field if non-nil, zero value otherwise.

### GetPermalinkOk

`func (o *Alert) GetPermalinkOk() (*string, bool)`

GetPermalinkOk returns a tuple with the Permalink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermalink

`func (o *Alert) SetPermalink(v string)`

SetPermalink sets Permalink field to given value.

### HasPermalink

`func (o *Alert) HasPermalink() bool`

HasPermalink returns a boolean if a field has been set.


### GetApiLinks

`func (o *Alert) GetApiLinks() []map[string]interface{}`

GetApiLinks returns the ApiLinks field if non-nil, zero value otherwise.

### GetApiLinksOk

`func (o *Alert) GetApiLinksOk() ([]map[string]interface{}, bool)`

GetApiLinksOk returns a tuple with the ApiLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLinks

`func (o *Alert) SetApiLinks(v []map[string]interface{})`

SetApiLinks sets ApiLinks field to given value.

### HasApiLinks

`func (o *Alert) HasApiLinks() bool`

HasApiLinks returns a boolean if a field has been set.


### GetAlertRuleId

`func (o *Alert) GetAlertRuleId() string`

GetAlertRuleId returns the AlertRuleId field if non-nil, zero value otherwise.

### GetAlertRuleIdOk

`func (o *Alert) GetAlertRuleIdOk() (*string, bool)`

GetAlertRuleIdOk returns a tuple with the AlertRuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertRuleId

`func (o *Alert) SetAlertRuleId(v string)`

SetAlertRuleId sets AlertRuleId field to given value.

### HasAlertRuleId

`func (o *Alert) HasAlertRuleId() bool`

HasAlertRuleId returns a boolean if a field has been set.


### GetAlertState

`func (o *Alert) GetAlertState() State`

GetAlertState returns the AlertState field if non-nil, zero value otherwise.

### GetAlertStateOk

`func (o *Alert) GetAlertStateOk() (*State, bool)`

GetAlertStateOk returns a tuple with the AlertState field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertState

`func (o *Alert) SetAlertState(v State)`

SetAlertState sets AlertState field to given value.

### HasAlertState

`func (o *Alert) HasAlertState() bool`

HasAlertState returns a boolean if a field has been set.


### GetAlertSeverity

`func (o *Alert) GetAlertSeverity() Severity`

GetAlertSeverity returns the AlertSeverity field if non-nil, zero value otherwise.

### GetAlertSeverityOk

`func (o *Alert) GetAlertSeverityOk() (*Severity, bool)`

GetAlertSeverityOk returns a tuple with the AlertSeverity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSeverity

`func (o *Alert) SetAlertSeverity(v Severity)`

SetAlertSeverity sets AlertSeverity field to given value.

### HasAlertSeverity

`func (o *Alert) HasAlertSeverity() bool`

HasAlertSeverity returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


