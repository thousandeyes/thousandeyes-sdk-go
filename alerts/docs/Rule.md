# Rule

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
**Notifications** | Pointer to [**AlertNotification**](AlertNotification.md) |  | [optional] 
**TestIds** | Pointer to **[]string** | Array of test IDs to link to alert rule (get &#x60;testId&#x60; from &#x60;/tests&#x60; endpoint). | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewRule

`func NewRule(ruleName string, expression string, alertType AlertType, roundsViolatingOutOf int32) *Rule`

NewRule instantiates a new Rule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleWithDefaults

`func NewRuleWithDefaults() *Rule`

NewRuleWithDefaults instantiates a new Rule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *Rule) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *Rule) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *Rule) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *Rule) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetRuleName

`func (o *Rule) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *Rule) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *Rule) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.


### GetExpression

`func (o *Rule) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *Rule) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *Rule) SetExpression(v string)`

SetExpression sets Expression field to given value.


### GetDescription

`func (o *Rule) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *Rule) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *Rule) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *Rule) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetDirection

`func (o *Rule) GetDirection() AlertDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *Rule) GetDirectionOk() (*AlertDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *Rule) SetDirection(v AlertDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *Rule) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetNotifyOnClear

`func (o *Rule) GetNotifyOnClear() bool`

GetNotifyOnClear returns the NotifyOnClear field if non-nil, zero value otherwise.

### GetNotifyOnClearOk

`func (o *Rule) GetNotifyOnClearOk() (*bool, bool)`

GetNotifyOnClearOk returns a tuple with the NotifyOnClear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOnClear

`func (o *Rule) SetNotifyOnClear(v bool)`

SetNotifyOnClear sets NotifyOnClear field to given value.

### HasNotifyOnClear

`func (o *Rule) HasNotifyOnClear() bool`

HasNotifyOnClear returns a boolean if a field has been set.


### GetIsDefault

`func (o *Rule) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *Rule) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *Rule) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *Rule) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.


### GetAlertType

`func (o *Rule) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *Rule) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *Rule) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.


### GetAlertGroupType

`func (o *Rule) GetAlertGroupType() AlertGroupType`

GetAlertGroupType returns the AlertGroupType field if non-nil, zero value otherwise.

### GetAlertGroupTypeOk

`func (o *Rule) GetAlertGroupTypeOk() (*AlertGroupType, bool)`

GetAlertGroupTypeOk returns a tuple with the AlertGroupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertGroupType

`func (o *Rule) SetAlertGroupType(v AlertGroupType)`

SetAlertGroupType sets AlertGroupType field to given value.

### HasAlertGroupType

`func (o *Rule) HasAlertGroupType() bool`

HasAlertGroupType returns a boolean if a field has been set.


### GetMinimumSources

`func (o *Rule) GetMinimumSources() int32`

GetMinimumSources returns the MinimumSources field if non-nil, zero value otherwise.

### GetMinimumSourcesOk

`func (o *Rule) GetMinimumSourcesOk() (*int32, bool)`

GetMinimumSourcesOk returns a tuple with the MinimumSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSources

`func (o *Rule) SetMinimumSources(v int32)`

SetMinimumSources sets MinimumSources field to given value.

### HasMinimumSources

`func (o *Rule) HasMinimumSources() bool`

HasMinimumSources returns a boolean if a field has been set.


### GetMinimumSourcesPct

`func (o *Rule) GetMinimumSourcesPct() int32`

GetMinimumSourcesPct returns the MinimumSourcesPct field if non-nil, zero value otherwise.

### GetMinimumSourcesPctOk

`func (o *Rule) GetMinimumSourcesPctOk() (*int32, bool)`

GetMinimumSourcesPctOk returns a tuple with the MinimumSourcesPct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSourcesPct

`func (o *Rule) SetMinimumSourcesPct(v int32)`

SetMinimumSourcesPct sets MinimumSourcesPct field to given value.

### HasMinimumSourcesPct

`func (o *Rule) HasMinimumSourcesPct() bool`

HasMinimumSourcesPct returns a boolean if a field has been set.


### GetRoundsViolatingMode

`func (o *Rule) GetRoundsViolatingMode() AlertRoundsViolationMode`

GetRoundsViolatingMode returns the RoundsViolatingMode field if non-nil, zero value otherwise.

### GetRoundsViolatingModeOk

`func (o *Rule) GetRoundsViolatingModeOk() (*AlertRoundsViolationMode, bool)`

GetRoundsViolatingModeOk returns a tuple with the RoundsViolatingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingMode

`func (o *Rule) SetRoundsViolatingMode(v AlertRoundsViolationMode)`

SetRoundsViolatingMode sets RoundsViolatingMode field to given value.

### HasRoundsViolatingMode

`func (o *Rule) HasRoundsViolatingMode() bool`

HasRoundsViolatingMode returns a boolean if a field has been set.


### GetRoundsViolatingOutOf

`func (o *Rule) GetRoundsViolatingOutOf() int32`

GetRoundsViolatingOutOf returns the RoundsViolatingOutOf field if non-nil, zero value otherwise.

### GetRoundsViolatingOutOfOk

`func (o *Rule) GetRoundsViolatingOutOfOk() (*int32, bool)`

GetRoundsViolatingOutOfOk returns a tuple with the RoundsViolatingOutOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingOutOf

`func (o *Rule) SetRoundsViolatingOutOf(v int32)`

SetRoundsViolatingOutOf sets RoundsViolatingOutOf field to given value.


### GetRoundsViolatingRequired

`func (o *Rule) GetRoundsViolatingRequired() int32`

GetRoundsViolatingRequired returns the RoundsViolatingRequired field if non-nil, zero value otherwise.

### GetRoundsViolatingRequiredOk

`func (o *Rule) GetRoundsViolatingRequiredOk() (*int32, bool)`

GetRoundsViolatingRequiredOk returns a tuple with the RoundsViolatingRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingRequired

`func (o *Rule) SetRoundsViolatingRequired(v int32)`

SetRoundsViolatingRequired sets RoundsViolatingRequired field to given value.

### HasRoundsViolatingRequired

`func (o *Rule) HasRoundsViolatingRequired() bool`

HasRoundsViolatingRequired returns a boolean if a field has been set.


### GetIncludeCoveredPrefixes

`func (o *Rule) GetIncludeCoveredPrefixes() bool`

GetIncludeCoveredPrefixes returns the IncludeCoveredPrefixes field if non-nil, zero value otherwise.

### GetIncludeCoveredPrefixesOk

`func (o *Rule) GetIncludeCoveredPrefixesOk() (*bool, bool)`

GetIncludeCoveredPrefixesOk returns a tuple with the IncludeCoveredPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeCoveredPrefixes

`func (o *Rule) SetIncludeCoveredPrefixes(v bool)`

SetIncludeCoveredPrefixes sets IncludeCoveredPrefixes field to given value.

### HasIncludeCoveredPrefixes

`func (o *Rule) HasIncludeCoveredPrefixes() bool`

HasIncludeCoveredPrefixes returns a boolean if a field has been set.


### GetSensitivityLevel

`func (o *Rule) GetSensitivityLevel() SensitivityLevel`

GetSensitivityLevel returns the SensitivityLevel field if non-nil, zero value otherwise.

### GetSensitivityLevelOk

`func (o *Rule) GetSensitivityLevelOk() (*SensitivityLevel, bool)`

GetSensitivityLevelOk returns a tuple with the SensitivityLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSensitivityLevel

`func (o *Rule) SetSensitivityLevel(v SensitivityLevel)`

SetSensitivityLevel sets SensitivityLevel field to given value.

### HasSensitivityLevel

`func (o *Rule) HasSensitivityLevel() bool`

HasSensitivityLevel returns a boolean if a field has been set.


### GetSeverity

`func (o *Rule) GetSeverity() Severity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *Rule) GetSeverityOk() (*Severity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *Rule) SetSeverity(v Severity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *Rule) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetEndpointAgentIds

`func (o *Rule) GetEndpointAgentIds() []string`

GetEndpointAgentIds returns the EndpointAgentIds field if non-nil, zero value otherwise.

### GetEndpointAgentIdsOk

`func (o *Rule) GetEndpointAgentIdsOk() ([]string, bool)`

GetEndpointAgentIdsOk returns a tuple with the EndpointAgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentIds

`func (o *Rule) SetEndpointAgentIds(v []string)`

SetEndpointAgentIds sets EndpointAgentIds field to given value.

### HasEndpointAgentIds

`func (o *Rule) HasEndpointAgentIds() bool`

HasEndpointAgentIds returns a boolean if a field has been set.


### GetEndpointLabelIds

`func (o *Rule) GetEndpointLabelIds() []string`

GetEndpointLabelIds returns the EndpointLabelIds field if non-nil, zero value otherwise.

### GetEndpointLabelIdsOk

`func (o *Rule) GetEndpointLabelIdsOk() ([]string, bool)`

GetEndpointLabelIdsOk returns a tuple with the EndpointLabelIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointLabelIds

`func (o *Rule) SetEndpointLabelIds(v []string)`

SetEndpointLabelIds sets EndpointLabelIds field to given value.

### HasEndpointLabelIds

`func (o *Rule) HasEndpointLabelIds() bool`

HasEndpointLabelIds returns a boolean if a field has been set.


### GetVisitedSitesFilter

`func (o *Rule) GetVisitedSitesFilter() []string`

GetVisitedSitesFilter returns the VisitedSitesFilter field if non-nil, zero value otherwise.

### GetVisitedSitesFilterOk

`func (o *Rule) GetVisitedSitesFilterOk() ([]string, bool)`

GetVisitedSitesFilterOk returns a tuple with the VisitedSitesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSitesFilter

`func (o *Rule) SetVisitedSitesFilter(v []string)`

SetVisitedSitesFilter sets VisitedSitesFilter field to given value.

### HasVisitedSitesFilter

`func (o *Rule) HasVisitedSitesFilter() bool`

HasVisitedSitesFilter returns a boolean if a field has been set.


### GetNotifications

`func (o *Rule) GetNotifications() AlertNotification`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *Rule) GetNotificationsOk() (*AlertNotification, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *Rule) SetNotifications(v AlertNotification)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *Rule) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.


### GetTestIds

`func (o *Rule) GetTestIds() []string`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *Rule) GetTestIdsOk() ([]string, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *Rule) SetTestIds(v []string)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *Rule) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetLinks

`func (o *Rule) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Rule) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Rule) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Rule) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


