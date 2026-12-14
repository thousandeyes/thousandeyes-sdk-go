# LegacyAlert

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AlertId** | Pointer to **string** | A unique ID for each individual alert occurrence. | [optional] [readonly] 
**DateStart** | Pointer to **string** | The start date and time for querying alerts. | [optional] [readonly] 
**DateEnd** | Pointer to **string** | The end date and time for querying alerts. | [optional] [readonly] 
**RuleId** | Pointer to **int64** | Unique ID of the rule. | [optional] [readonly] 
**State** | Pointer to **string** | Current state of the alert. Possible values: clear or trigger. | [optional] [readonly] 
**Severity** | Pointer to **string** | The severity of the alert. | [optional] 
**Permalink** | Pointer to **string** | Hyperlink to alerts list, with row expanded | [optional] 
**ApiLinks** | Pointer to **[]map[string]interface{}** | List of hyperlinks to other areas of the API | [optional] 

## Methods

### NewLegacyAlert

`func NewLegacyAlert() *LegacyAlert`

NewLegacyAlert instantiates a new LegacyAlert object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLegacyAlertWithDefaults

`func NewLegacyAlertWithDefaults() *LegacyAlert`

NewLegacyAlertWithDefaults instantiates a new LegacyAlert object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlertId

`func (o *LegacyAlert) GetAlertId() string`

GetAlertId returns the AlertId field if non-nil, zero value otherwise.

### GetAlertIdOk

`func (o *LegacyAlert) GetAlertIdOk() (*string, bool)`

GetAlertIdOk returns a tuple with the AlertId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertId

`func (o *LegacyAlert) SetAlertId(v string)`

SetAlertId sets AlertId field to given value.

### HasAlertId

`func (o *LegacyAlert) HasAlertId() bool`

HasAlertId returns a boolean if a field has been set.


### GetDateStart

`func (o *LegacyAlert) GetDateStart() string`

GetDateStart returns the DateStart field if non-nil, zero value otherwise.

### GetDateStartOk

`func (o *LegacyAlert) GetDateStartOk() (*string, bool)`

GetDateStartOk returns a tuple with the DateStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateStart

`func (o *LegacyAlert) SetDateStart(v string)`

SetDateStart sets DateStart field to given value.

### HasDateStart

`func (o *LegacyAlert) HasDateStart() bool`

HasDateStart returns a boolean if a field has been set.


### GetDateEnd

`func (o *LegacyAlert) GetDateEnd() string`

GetDateEnd returns the DateEnd field if non-nil, zero value otherwise.

### GetDateEndOk

`func (o *LegacyAlert) GetDateEndOk() (*string, bool)`

GetDateEndOk returns a tuple with the DateEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDateEnd

`func (o *LegacyAlert) SetDateEnd(v string)`

SetDateEnd sets DateEnd field to given value.

### HasDateEnd

`func (o *LegacyAlert) HasDateEnd() bool`

HasDateEnd returns a boolean if a field has been set.


### GetRuleId

`func (o *LegacyAlert) GetRuleId() int64`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *LegacyAlert) GetRuleIdOk() (*int64, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *LegacyAlert) SetRuleId(v int64)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *LegacyAlert) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetState

`func (o *LegacyAlert) GetState() string`

GetState returns the State field if non-nil, zero value otherwise.

### GetStateOk

`func (o *LegacyAlert) GetStateOk() (*string, bool)`

GetStateOk returns a tuple with the State field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetState

`func (o *LegacyAlert) SetState(v string)`

SetState sets State field to given value.

### HasState

`func (o *LegacyAlert) HasState() bool`

HasState returns a boolean if a field has been set.


### GetSeverity

`func (o *LegacyAlert) GetSeverity() string`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *LegacyAlert) GetSeverityOk() (*string, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *LegacyAlert) SetSeverity(v string)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *LegacyAlert) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetPermalink

`func (o *LegacyAlert) GetPermalink() string`

GetPermalink returns the Permalink field if non-nil, zero value otherwise.

### GetPermalinkOk

`func (o *LegacyAlert) GetPermalinkOk() (*string, bool)`

GetPermalinkOk returns a tuple with the Permalink field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPermalink

`func (o *LegacyAlert) SetPermalink(v string)`

SetPermalink sets Permalink field to given value.

### HasPermalink

`func (o *LegacyAlert) HasPermalink() bool`

HasPermalink returns a boolean if a field has been set.


### GetApiLinks

`func (o *LegacyAlert) GetApiLinks() []map[string]interface{}`

GetApiLinks returns the ApiLinks field if non-nil, zero value otherwise.

### GetApiLinksOk

`func (o *LegacyAlert) GetApiLinksOk() ([]map[string]interface{}, bool)`

GetApiLinksOk returns a tuple with the ApiLinks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiLinks

`func (o *LegacyAlert) SetApiLinks(v []map[string]interface{})`

SetApiLinks sets ApiLinks field to given value.

### HasApiLinks

`func (o *LegacyAlert) HasApiLinks() bool`

HasApiLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


