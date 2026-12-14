# RuleListItem

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | Unique ID of the rule. | [optional] [readonly] 
**RuleName** | **string** | Name of the alert rule. | 
**Expression** | **string** | The expression of the alert rule. | 
**Description** | Pointer to **string** | A description of the alert rule. | [optional] 
**Direction** | Pointer to [**AlertDirection**](AlertDirection.md) |  | [optional] 
**NotifyOnClear** | Pointer to **bool** | Send notification when alert clears. | [optional] 
**IsDefault** | Pointer to **bool** | If set to &#x60;true&#x60;, this alert rule becomes the default for its test type and is automatically applied to newly created tests with relevant metrics. Only one default alert rule is allowed per test type. | [optional] 
**AlertType** | [**AlertType**](AlertType.md) |  | 
**AlertGroupType** | Pointer to [**AlertGroupType**](AlertGroupType.md) |  | [optional] 
**MinimumSources** | Pointer to **int32** | The minimum number of agents or monitors that must meet the specified criteria to trigger the alert. | [optional] 
**MinimumSourcesPct** | Pointer to **int32** | The minimum percentage of all assigned agents or monitors that must meet the specified criteria to trigger the alert. | [optional] 
**RoundsViolatingMode** | Pointer to [**AlertRoundsViolationMode**](AlertRoundsViolationMode.md) |  | [optional] 
**RoundsViolatingOutOf** | **int32** | Specifies the divisor (y value) in the “X of Y times” condition. | 
**RoundsViolatingRequired** | Pointer to **int32** | Specifies the numerator (x value) in the “X of Y times” condition. | [optional] 
**IncludeCoveredPrefixes** | Pointer to **bool** | Set true to include covered prefixes in the BGP alert rule. Only applicable to BGP alert rules. | [optional] 
**SensitivityLevel** | Pointer to [**SensitivityLevel**](SensitivityLevel.md) |  | [optional] 
**Severity** | Pointer to [**Severity**](Severity.md) |  | [optional] 
**EndpointAgentIds** | Pointer to **[]string** | An array of endpoint agent IDs associated with the rule (get &#x60;id&#x60; from &#x60;/endpoint/agents&#x60; API). This is applicable when &#x60;alertGroupType&#x60; is &#x60;browser-session&#x60;. | [optional] 
**EndpointLabelIds** | Pointer to **[]string** | An array of label IDs used to assign specific Endpoint Agents to the test (get &#x60;id&#x60; from &#x60;/endpoint/labels&#x60;). This is applicable when &#x60;alertGroupType&#x60; is &#x60;browser-session&#x60;. | [optional] 
**VisitedSitesFilter** | Pointer to **[]string** | A list of website domains visited during the session. This is applicable when &#x60;alertGroupType&#x60; is &#x60;browser-session&#x60;. | [optional] 
**HasOptimization** | Pointer to **bool** | Indicates whether the authorized optimization lookup found an active optimization for this rule. &#x60;true&#x60; means the lookup completed and an active optimization exists. &#x60;false&#x60; means the lookup completed and no active optimization exists. If this field is omitted, optimization enrichment could not be completed and the absence must not be interpreted as &#x60;false&#x60;. This field is not nullable; its three states are &#x60;true&#x60;, &#x60;false&#x60;, or absent. | [optional] [readonly] 

## Methods

### NewRuleListItem

`func NewRuleListItem(ruleName string, expression string, alertType AlertType, roundsViolatingOutOf int32) *RuleListItem`

NewRuleListItem instantiates a new RuleListItem object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleListItemWithDefaults

`func NewRuleListItemWithDefaults() *RuleListItem`

NewRuleListItemWithDefaults instantiates a new RuleListItem object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *RuleListItem) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *RuleListItem) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *RuleListItem) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *RuleListItem) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetRuleName

`func (o *RuleListItem) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *RuleListItem) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *RuleListItem) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.


### GetExpression

`func (o *RuleListItem) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *RuleListItem) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *RuleListItem) SetExpression(v string)`

SetExpression sets Expression field to given value.


### GetDescription

`func (o *RuleListItem) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RuleListItem) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RuleListItem) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RuleListItem) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetDirection

`func (o *RuleListItem) GetDirection() AlertDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *RuleListItem) GetDirectionOk() (*AlertDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *RuleListItem) SetDirection(v AlertDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *RuleListItem) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetNotifyOnClear

`func (o *RuleListItem) GetNotifyOnClear() bool`

GetNotifyOnClear returns the NotifyOnClear field if non-nil, zero value otherwise.

### GetNotifyOnClearOk

`func (o *RuleListItem) GetNotifyOnClearOk() (*bool, bool)`

GetNotifyOnClearOk returns a tuple with the NotifyOnClear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOnClear

`func (o *RuleListItem) SetNotifyOnClear(v bool)`

SetNotifyOnClear sets NotifyOnClear field to given value.

### HasNotifyOnClear

`func (o *RuleListItem) HasNotifyOnClear() bool`

HasNotifyOnClear returns a boolean if a field has been set.


### GetIsDefault

`func (o *RuleListItem) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *RuleListItem) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *RuleListItem) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *RuleListItem) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.


### GetAlertType

`func (o *RuleListItem) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *RuleListItem) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *RuleListItem) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.


### GetAlertGroupType

`func (o *RuleListItem) GetAlertGroupType() AlertGroupType`

GetAlertGroupType returns the AlertGroupType field if non-nil, zero value otherwise.

### GetAlertGroupTypeOk

`func (o *RuleListItem) GetAlertGroupTypeOk() (*AlertGroupType, bool)`

GetAlertGroupTypeOk returns a tuple with the AlertGroupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertGroupType

`func (o *RuleListItem) SetAlertGroupType(v AlertGroupType)`

SetAlertGroupType sets AlertGroupType field to given value.

### HasAlertGroupType

`func (o *RuleListItem) HasAlertGroupType() bool`

HasAlertGroupType returns a boolean if a field has been set.


### GetMinimumSources

`func (o *RuleListItem) GetMinimumSources() int32`

GetMinimumSources returns the MinimumSources field if non-nil, zero value otherwise.

### GetMinimumSourcesOk

`func (o *RuleListItem) GetMinimumSourcesOk() (*int32, bool)`

GetMinimumSourcesOk returns a tuple with the MinimumSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSources

`func (o *RuleListItem) SetMinimumSources(v int32)`

SetMinimumSources sets MinimumSources field to given value.

### HasMinimumSources

`func (o *RuleListItem) HasMinimumSources() bool`

HasMinimumSources returns a boolean if a field has been set.


### GetMinimumSourcesPct

`func (o *RuleListItem) GetMinimumSourcesPct() int32`

GetMinimumSourcesPct returns the MinimumSourcesPct field if non-nil, zero value otherwise.

### GetMinimumSourcesPctOk

`func (o *RuleListItem) GetMinimumSourcesPctOk() (*int32, bool)`

GetMinimumSourcesPctOk returns a tuple with the MinimumSourcesPct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSourcesPct

`func (o *RuleListItem) SetMinimumSourcesPct(v int32)`

SetMinimumSourcesPct sets MinimumSourcesPct field to given value.

### HasMinimumSourcesPct

`func (o *RuleListItem) HasMinimumSourcesPct() bool`

HasMinimumSourcesPct returns a boolean if a field has been set.


### GetRoundsViolatingMode

`func (o *RuleListItem) GetRoundsViolatingMode() AlertRoundsViolationMode`

GetRoundsViolatingMode returns the RoundsViolatingMode field if non-nil, zero value otherwise.

### GetRoundsViolatingModeOk

`func (o *RuleListItem) GetRoundsViolatingModeOk() (*AlertRoundsViolationMode, bool)`

GetRoundsViolatingModeOk returns a tuple with the RoundsViolatingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingMode

`func (o *RuleListItem) SetRoundsViolatingMode(v AlertRoundsViolationMode)`

SetRoundsViolatingMode sets RoundsViolatingMode field to given value.

### HasRoundsViolatingMode

`func (o *RuleListItem) HasRoundsViolatingMode() bool`

HasRoundsViolatingMode returns a boolean if a field has been set.


### GetRoundsViolatingOutOf

`func (o *RuleListItem) GetRoundsViolatingOutOf() int32`

GetRoundsViolatingOutOf returns the RoundsViolatingOutOf field if non-nil, zero value otherwise.

### GetRoundsViolatingOutOfOk

`func (o *RuleListItem) GetRoundsViolatingOutOfOk() (*int32, bool)`

GetRoundsViolatingOutOfOk returns a tuple with the RoundsViolatingOutOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingOutOf

`func (o *RuleListItem) SetRoundsViolatingOutOf(v int32)`

SetRoundsViolatingOutOf sets RoundsViolatingOutOf field to given value.


### GetRoundsViolatingRequired

`func (o *RuleListItem) GetRoundsViolatingRequired() int32`

GetRoundsViolatingRequired returns the RoundsViolatingRequired field if non-nil, zero value otherwise.

### GetRoundsViolatingRequiredOk

`func (o *RuleListItem) GetRoundsViolatingRequiredOk() (*int32, bool)`

GetRoundsViolatingRequiredOk returns a tuple with the RoundsViolatingRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingRequired

`func (o *RuleListItem) SetRoundsViolatingRequired(v int32)`

SetRoundsViolatingRequired sets RoundsViolatingRequired field to given value.

### HasRoundsViolatingRequired

`func (o *RuleListItem) HasRoundsViolatingRequired() bool`

HasRoundsViolatingRequired returns a boolean if a field has been set.


### GetIncludeCoveredPrefixes

`func (o *RuleListItem) GetIncludeCoveredPrefixes() bool`

GetIncludeCoveredPrefixes returns the IncludeCoveredPrefixes field if non-nil, zero value otherwise.

### GetIncludeCoveredPrefixesOk

`func (o *RuleListItem) GetIncludeCoveredPrefixesOk() (*bool, bool)`

GetIncludeCoveredPrefixesOk returns a tuple with the IncludeCoveredPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeCoveredPrefixes

`func (o *RuleListItem) SetIncludeCoveredPrefixes(v bool)`

SetIncludeCoveredPrefixes sets IncludeCoveredPrefixes field to given value.

### HasIncludeCoveredPrefixes

`func (o *RuleListItem) HasIncludeCoveredPrefixes() bool`

HasIncludeCoveredPrefixes returns a boolean if a field has been set.


### GetSensitivityLevel

`func (o *RuleListItem) GetSensitivityLevel() SensitivityLevel`

GetSensitivityLevel returns the SensitivityLevel field if non-nil, zero value otherwise.

### GetSensitivityLevelOk

`func (o *RuleListItem) GetSensitivityLevelOk() (*SensitivityLevel, bool)`

GetSensitivityLevelOk returns a tuple with the SensitivityLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSensitivityLevel

`func (o *RuleListItem) SetSensitivityLevel(v SensitivityLevel)`

SetSensitivityLevel sets SensitivityLevel field to given value.

### HasSensitivityLevel

`func (o *RuleListItem) HasSensitivityLevel() bool`

HasSensitivityLevel returns a boolean if a field has been set.


### GetSeverity

`func (o *RuleListItem) GetSeverity() Severity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *RuleListItem) GetSeverityOk() (*Severity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *RuleListItem) SetSeverity(v Severity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *RuleListItem) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetEndpointAgentIds

`func (o *RuleListItem) GetEndpointAgentIds() []string`

GetEndpointAgentIds returns the EndpointAgentIds field if non-nil, zero value otherwise.

### GetEndpointAgentIdsOk

`func (o *RuleListItem) GetEndpointAgentIdsOk() ([]string, bool)`

GetEndpointAgentIdsOk returns a tuple with the EndpointAgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentIds

`func (o *RuleListItem) SetEndpointAgentIds(v []string)`

SetEndpointAgentIds sets EndpointAgentIds field to given value.

### HasEndpointAgentIds

`func (o *RuleListItem) HasEndpointAgentIds() bool`

HasEndpointAgentIds returns a boolean if a field has been set.


### GetEndpointLabelIds

`func (o *RuleListItem) GetEndpointLabelIds() []string`

GetEndpointLabelIds returns the EndpointLabelIds field if non-nil, zero value otherwise.

### GetEndpointLabelIdsOk

`func (o *RuleListItem) GetEndpointLabelIdsOk() ([]string, bool)`

GetEndpointLabelIdsOk returns a tuple with the EndpointLabelIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointLabelIds

`func (o *RuleListItem) SetEndpointLabelIds(v []string)`

SetEndpointLabelIds sets EndpointLabelIds field to given value.

### HasEndpointLabelIds

`func (o *RuleListItem) HasEndpointLabelIds() bool`

HasEndpointLabelIds returns a boolean if a field has been set.


### GetVisitedSitesFilter

`func (o *RuleListItem) GetVisitedSitesFilter() []string`

GetVisitedSitesFilter returns the VisitedSitesFilter field if non-nil, zero value otherwise.

### GetVisitedSitesFilterOk

`func (o *RuleListItem) GetVisitedSitesFilterOk() ([]string, bool)`

GetVisitedSitesFilterOk returns a tuple with the VisitedSitesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSitesFilter

`func (o *RuleListItem) SetVisitedSitesFilter(v []string)`

SetVisitedSitesFilter sets VisitedSitesFilter field to given value.

### HasVisitedSitesFilter

`func (o *RuleListItem) HasVisitedSitesFilter() bool`

HasVisitedSitesFilter returns a boolean if a field has been set.


### GetHasOptimization

`func (o *RuleListItem) GetHasOptimization() bool`

GetHasOptimization returns the HasOptimization field if non-nil, zero value otherwise.

### GetHasOptimizationOk

`func (o *RuleListItem) GetHasOptimizationOk() (*bool, bool)`

GetHasOptimizationOk returns a tuple with the HasOptimization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasOptimization

`func (o *RuleListItem) SetHasOptimization(v bool)`

SetHasOptimization sets HasOptimization field to given value.

### HasHasOptimization

`func (o *RuleListItem) HasHasOptimization() bool`

HasHasOptimization returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


