# AlertRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | Unique ID of the rule. | [optional] [readonly] 
**RuleName** | Pointer to **string** | Name of the alert rule | [optional] [readonly] 
**Expression** | Pointer to **string** | String expression of alert rule | [optional] [readonly] 
**Direction** | Pointer to [**AlertDirection**](AlertDirection.md) |  | [optional] 
**IsDefault** | Pointer to **bool** | Alert rules allow up to 1 alert rule to be selected as a default for each type. By checking the default option, this alert rule will be automatically included on subsequently created tests that test a metric used in alerting here | [optional] [readonly] 
**AlertType** | Pointer to [**AlertType**](AlertType.md) |  | [optional] 
**MinimumSources** | Pointer to **int32** | The minimum number of agents or monitors that must meet the specified criteria in order to trigger the alert | [optional] [readonly] 
**MinimumSourcesPct** | Pointer to **int32** | the minimum percentage of all assigned agents or monitors that must meet the specified criteria in order to trigger the alert | [optional] [readonly] 
**RoundsViolatingMode** | Pointer to [**AlertRoundsViolationMode**](AlertRoundsViolationMode.md) |  | [optional] 
**RoundsViolatingOutOf** | Pointer to **int32** | Specifies the divisor (y value) for the “X of Y times” condition. | [optional] [readonly] 
**RoundsViolatingRequired** | Pointer to **int32** | Specifies the numerator (x value) for the “X of Y times” condition | [optional] [readonly] 
**SensitivityLevel** | Pointer to [**SensitivityLevel**](SensitivityLevel.md) |  | [optional] 
**Severity** | Pointer to [**Severity**](Severity.md) |  | [optional] 

## Methods

### NewAlertRule

`func NewAlertRule() *AlertRule`

NewAlertRule instantiates a new AlertRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertRuleWithDefaults

`func NewAlertRuleWithDefaults() *AlertRule`

NewAlertRuleWithDefaults instantiates a new AlertRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *AlertRule) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *AlertRule) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *AlertRule) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *AlertRule) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetRuleName

`func (o *AlertRule) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *AlertRule) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *AlertRule) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.

### HasRuleName

`func (o *AlertRule) HasRuleName() bool`

HasRuleName returns a boolean if a field has been set.


### GetExpression

`func (o *AlertRule) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *AlertRule) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *AlertRule) SetExpression(v string)`

SetExpression sets Expression field to given value.

### HasExpression

`func (o *AlertRule) HasExpression() bool`

HasExpression returns a boolean if a field has been set.


### GetDirection

`func (o *AlertRule) GetDirection() AlertDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *AlertRule) GetDirectionOk() (*AlertDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *AlertRule) SetDirection(v AlertDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *AlertRule) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetIsDefault

`func (o *AlertRule) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *AlertRule) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *AlertRule) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *AlertRule) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.


### GetAlertType

`func (o *AlertRule) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *AlertRule) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *AlertRule) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.

### HasAlertType

`func (o *AlertRule) HasAlertType() bool`

HasAlertType returns a boolean if a field has been set.


### GetMinimumSources

`func (o *AlertRule) GetMinimumSources() int32`

GetMinimumSources returns the MinimumSources field if non-nil, zero value otherwise.

### GetMinimumSourcesOk

`func (o *AlertRule) GetMinimumSourcesOk() (*int32, bool)`

GetMinimumSourcesOk returns a tuple with the MinimumSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSources

`func (o *AlertRule) SetMinimumSources(v int32)`

SetMinimumSources sets MinimumSources field to given value.

### HasMinimumSources

`func (o *AlertRule) HasMinimumSources() bool`

HasMinimumSources returns a boolean if a field has been set.


### GetMinimumSourcesPct

`func (o *AlertRule) GetMinimumSourcesPct() int32`

GetMinimumSourcesPct returns the MinimumSourcesPct field if non-nil, zero value otherwise.

### GetMinimumSourcesPctOk

`func (o *AlertRule) GetMinimumSourcesPctOk() (*int32, bool)`

GetMinimumSourcesPctOk returns a tuple with the MinimumSourcesPct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSourcesPct

`func (o *AlertRule) SetMinimumSourcesPct(v int32)`

SetMinimumSourcesPct sets MinimumSourcesPct field to given value.

### HasMinimumSourcesPct

`func (o *AlertRule) HasMinimumSourcesPct() bool`

HasMinimumSourcesPct returns a boolean if a field has been set.


### GetRoundsViolatingMode

`func (o *AlertRule) GetRoundsViolatingMode() AlertRoundsViolationMode`

GetRoundsViolatingMode returns the RoundsViolatingMode field if non-nil, zero value otherwise.

### GetRoundsViolatingModeOk

`func (o *AlertRule) GetRoundsViolatingModeOk() (*AlertRoundsViolationMode, bool)`

GetRoundsViolatingModeOk returns a tuple with the RoundsViolatingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingMode

`func (o *AlertRule) SetRoundsViolatingMode(v AlertRoundsViolationMode)`

SetRoundsViolatingMode sets RoundsViolatingMode field to given value.

### HasRoundsViolatingMode

`func (o *AlertRule) HasRoundsViolatingMode() bool`

HasRoundsViolatingMode returns a boolean if a field has been set.


### GetRoundsViolatingOutOf

`func (o *AlertRule) GetRoundsViolatingOutOf() int32`

GetRoundsViolatingOutOf returns the RoundsViolatingOutOf field if non-nil, zero value otherwise.

### GetRoundsViolatingOutOfOk

`func (o *AlertRule) GetRoundsViolatingOutOfOk() (*int32, bool)`

GetRoundsViolatingOutOfOk returns a tuple with the RoundsViolatingOutOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingOutOf

`func (o *AlertRule) SetRoundsViolatingOutOf(v int32)`

SetRoundsViolatingOutOf sets RoundsViolatingOutOf field to given value.

### HasRoundsViolatingOutOf

`func (o *AlertRule) HasRoundsViolatingOutOf() bool`

HasRoundsViolatingOutOf returns a boolean if a field has been set.


### GetRoundsViolatingRequired

`func (o *AlertRule) GetRoundsViolatingRequired() int32`

GetRoundsViolatingRequired returns the RoundsViolatingRequired field if non-nil, zero value otherwise.

### GetRoundsViolatingRequiredOk

`func (o *AlertRule) GetRoundsViolatingRequiredOk() (*int32, bool)`

GetRoundsViolatingRequiredOk returns a tuple with the RoundsViolatingRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingRequired

`func (o *AlertRule) SetRoundsViolatingRequired(v int32)`

SetRoundsViolatingRequired sets RoundsViolatingRequired field to given value.

### HasRoundsViolatingRequired

`func (o *AlertRule) HasRoundsViolatingRequired() bool`

HasRoundsViolatingRequired returns a boolean if a field has been set.


### GetSensitivityLevel

`func (o *AlertRule) GetSensitivityLevel() SensitivityLevel`

GetSensitivityLevel returns the SensitivityLevel field if non-nil, zero value otherwise.

### GetSensitivityLevelOk

`func (o *AlertRule) GetSensitivityLevelOk() (*SensitivityLevel, bool)`

GetSensitivityLevelOk returns a tuple with the SensitivityLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSensitivityLevel

`func (o *AlertRule) SetSensitivityLevel(v SensitivityLevel)`

SetSensitivityLevel sets SensitivityLevel field to given value.

### HasSensitivityLevel

`func (o *AlertRule) HasSensitivityLevel() bool`

HasSensitivityLevel returns a boolean if a field has been set.


### GetSeverity

`func (o *AlertRule) GetSeverity() Severity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *AlertRule) GetSeverityOk() (*Severity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *AlertRule) SetSeverity(v Severity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *AlertRule) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


