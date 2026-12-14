# RuleDetail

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
**Tests** | Pointer to [**[]AlertSimpleTest**](AlertSimpleTest.md) |  | [optional] [readonly] 
**TestIds** | Pointer to **[]string** | Array of test IDs to link to alert rule (get &#x60;testId&#x60; from &#x60;/tests&#x60; endpoint). | [optional] [readonly] 
**Optimization** | Pointer to [**NullableAlertRuleOptimization**](AlertRuleOptimization.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewRuleDetail

`func NewRuleDetail(ruleName string, expression string, alertType AlertType, roundsViolatingOutOf int32) *RuleDetail`

NewRuleDetail instantiates a new RuleDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleDetailWithDefaults

`func NewRuleDetailWithDefaults() *RuleDetail`

NewRuleDetailWithDefaults instantiates a new RuleDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *RuleDetail) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *RuleDetail) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *RuleDetail) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *RuleDetail) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetRuleName

`func (o *RuleDetail) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *RuleDetail) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *RuleDetail) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.


### GetExpression

`func (o *RuleDetail) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *RuleDetail) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *RuleDetail) SetExpression(v string)`

SetExpression sets Expression field to given value.


### GetDescription

`func (o *RuleDetail) GetDescription() string`

GetDescription returns the Description field if non-nil, zero value otherwise.

### GetDescriptionOk

`func (o *RuleDetail) GetDescriptionOk() (*string, bool)`

GetDescriptionOk returns a tuple with the Description field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDescription

`func (o *RuleDetail) SetDescription(v string)`

SetDescription sets Description field to given value.

### HasDescription

`func (o *RuleDetail) HasDescription() bool`

HasDescription returns a boolean if a field has been set.


### GetDirection

`func (o *RuleDetail) GetDirection() AlertDirection`

GetDirection returns the Direction field if non-nil, zero value otherwise.

### GetDirectionOk

`func (o *RuleDetail) GetDirectionOk() (*AlertDirection, bool)`

GetDirectionOk returns a tuple with the Direction field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDirection

`func (o *RuleDetail) SetDirection(v AlertDirection)`

SetDirection sets Direction field to given value.

### HasDirection

`func (o *RuleDetail) HasDirection() bool`

HasDirection returns a boolean if a field has been set.


### GetNotifyOnClear

`func (o *RuleDetail) GetNotifyOnClear() bool`

GetNotifyOnClear returns the NotifyOnClear field if non-nil, zero value otherwise.

### GetNotifyOnClearOk

`func (o *RuleDetail) GetNotifyOnClearOk() (*bool, bool)`

GetNotifyOnClearOk returns a tuple with the NotifyOnClear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOnClear

`func (o *RuleDetail) SetNotifyOnClear(v bool)`

SetNotifyOnClear sets NotifyOnClear field to given value.

### HasNotifyOnClear

`func (o *RuleDetail) HasNotifyOnClear() bool`

HasNotifyOnClear returns a boolean if a field has been set.


### GetIsDefault

`func (o *RuleDetail) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *RuleDetail) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *RuleDetail) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *RuleDetail) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.


### GetAlertType

`func (o *RuleDetail) GetAlertType() AlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *RuleDetail) GetAlertTypeOk() (*AlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *RuleDetail) SetAlertType(v AlertType)`

SetAlertType sets AlertType field to given value.


### GetAlertGroupType

`func (o *RuleDetail) GetAlertGroupType() AlertGroupType`

GetAlertGroupType returns the AlertGroupType field if non-nil, zero value otherwise.

### GetAlertGroupTypeOk

`func (o *RuleDetail) GetAlertGroupTypeOk() (*AlertGroupType, bool)`

GetAlertGroupTypeOk returns a tuple with the AlertGroupType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertGroupType

`func (o *RuleDetail) SetAlertGroupType(v AlertGroupType)`

SetAlertGroupType sets AlertGroupType field to given value.

### HasAlertGroupType

`func (o *RuleDetail) HasAlertGroupType() bool`

HasAlertGroupType returns a boolean if a field has been set.


### GetMinimumSources

`func (o *RuleDetail) GetMinimumSources() int32`

GetMinimumSources returns the MinimumSources field if non-nil, zero value otherwise.

### GetMinimumSourcesOk

`func (o *RuleDetail) GetMinimumSourcesOk() (*int32, bool)`

GetMinimumSourcesOk returns a tuple with the MinimumSources field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSources

`func (o *RuleDetail) SetMinimumSources(v int32)`

SetMinimumSources sets MinimumSources field to given value.

### HasMinimumSources

`func (o *RuleDetail) HasMinimumSources() bool`

HasMinimumSources returns a boolean if a field has been set.


### GetMinimumSourcesPct

`func (o *RuleDetail) GetMinimumSourcesPct() int32`

GetMinimumSourcesPct returns the MinimumSourcesPct field if non-nil, zero value otherwise.

### GetMinimumSourcesPctOk

`func (o *RuleDetail) GetMinimumSourcesPctOk() (*int32, bool)`

GetMinimumSourcesPctOk returns a tuple with the MinimumSourcesPct field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumSourcesPct

`func (o *RuleDetail) SetMinimumSourcesPct(v int32)`

SetMinimumSourcesPct sets MinimumSourcesPct field to given value.

### HasMinimumSourcesPct

`func (o *RuleDetail) HasMinimumSourcesPct() bool`

HasMinimumSourcesPct returns a boolean if a field has been set.


### GetRoundsViolatingMode

`func (o *RuleDetail) GetRoundsViolatingMode() AlertRoundsViolationMode`

GetRoundsViolatingMode returns the RoundsViolatingMode field if non-nil, zero value otherwise.

### GetRoundsViolatingModeOk

`func (o *RuleDetail) GetRoundsViolatingModeOk() (*AlertRoundsViolationMode, bool)`

GetRoundsViolatingModeOk returns a tuple with the RoundsViolatingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingMode

`func (o *RuleDetail) SetRoundsViolatingMode(v AlertRoundsViolationMode)`

SetRoundsViolatingMode sets RoundsViolatingMode field to given value.

### HasRoundsViolatingMode

`func (o *RuleDetail) HasRoundsViolatingMode() bool`

HasRoundsViolatingMode returns a boolean if a field has been set.


### GetRoundsViolatingOutOf

`func (o *RuleDetail) GetRoundsViolatingOutOf() int32`

GetRoundsViolatingOutOf returns the RoundsViolatingOutOf field if non-nil, zero value otherwise.

### GetRoundsViolatingOutOfOk

`func (o *RuleDetail) GetRoundsViolatingOutOfOk() (*int32, bool)`

GetRoundsViolatingOutOfOk returns a tuple with the RoundsViolatingOutOf field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingOutOf

`func (o *RuleDetail) SetRoundsViolatingOutOf(v int32)`

SetRoundsViolatingOutOf sets RoundsViolatingOutOf field to given value.


### GetRoundsViolatingRequired

`func (o *RuleDetail) GetRoundsViolatingRequired() int32`

GetRoundsViolatingRequired returns the RoundsViolatingRequired field if non-nil, zero value otherwise.

### GetRoundsViolatingRequiredOk

`func (o *RuleDetail) GetRoundsViolatingRequiredOk() (*int32, bool)`

GetRoundsViolatingRequiredOk returns a tuple with the RoundsViolatingRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundsViolatingRequired

`func (o *RuleDetail) SetRoundsViolatingRequired(v int32)`

SetRoundsViolatingRequired sets RoundsViolatingRequired field to given value.

### HasRoundsViolatingRequired

`func (o *RuleDetail) HasRoundsViolatingRequired() bool`

HasRoundsViolatingRequired returns a boolean if a field has been set.


### GetIncludeCoveredPrefixes

`func (o *RuleDetail) GetIncludeCoveredPrefixes() bool`

GetIncludeCoveredPrefixes returns the IncludeCoveredPrefixes field if non-nil, zero value otherwise.

### GetIncludeCoveredPrefixesOk

`func (o *RuleDetail) GetIncludeCoveredPrefixesOk() (*bool, bool)`

GetIncludeCoveredPrefixesOk returns a tuple with the IncludeCoveredPrefixes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludeCoveredPrefixes

`func (o *RuleDetail) SetIncludeCoveredPrefixes(v bool)`

SetIncludeCoveredPrefixes sets IncludeCoveredPrefixes field to given value.

### HasIncludeCoveredPrefixes

`func (o *RuleDetail) HasIncludeCoveredPrefixes() bool`

HasIncludeCoveredPrefixes returns a boolean if a field has been set.


### GetSensitivityLevel

`func (o *RuleDetail) GetSensitivityLevel() SensitivityLevel`

GetSensitivityLevel returns the SensitivityLevel field if non-nil, zero value otherwise.

### GetSensitivityLevelOk

`func (o *RuleDetail) GetSensitivityLevelOk() (*SensitivityLevel, bool)`

GetSensitivityLevelOk returns a tuple with the SensitivityLevel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSensitivityLevel

`func (o *RuleDetail) SetSensitivityLevel(v SensitivityLevel)`

SetSensitivityLevel sets SensitivityLevel field to given value.

### HasSensitivityLevel

`func (o *RuleDetail) HasSensitivityLevel() bool`

HasSensitivityLevel returns a boolean if a field has been set.


### GetSeverity

`func (o *RuleDetail) GetSeverity() Severity`

GetSeverity returns the Severity field if non-nil, zero value otherwise.

### GetSeverityOk

`func (o *RuleDetail) GetSeverityOk() (*Severity, bool)`

GetSeverityOk returns a tuple with the Severity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSeverity

`func (o *RuleDetail) SetSeverity(v Severity)`

SetSeverity sets Severity field to given value.

### HasSeverity

`func (o *RuleDetail) HasSeverity() bool`

HasSeverity returns a boolean if a field has been set.


### GetEndpointAgentIds

`func (o *RuleDetail) GetEndpointAgentIds() []string`

GetEndpointAgentIds returns the EndpointAgentIds field if non-nil, zero value otherwise.

### GetEndpointAgentIdsOk

`func (o *RuleDetail) GetEndpointAgentIdsOk() ([]string, bool)`

GetEndpointAgentIdsOk returns a tuple with the EndpointAgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentIds

`func (o *RuleDetail) SetEndpointAgentIds(v []string)`

SetEndpointAgentIds sets EndpointAgentIds field to given value.

### HasEndpointAgentIds

`func (o *RuleDetail) HasEndpointAgentIds() bool`

HasEndpointAgentIds returns a boolean if a field has been set.


### GetEndpointLabelIds

`func (o *RuleDetail) GetEndpointLabelIds() []string`

GetEndpointLabelIds returns the EndpointLabelIds field if non-nil, zero value otherwise.

### GetEndpointLabelIdsOk

`func (o *RuleDetail) GetEndpointLabelIdsOk() ([]string, bool)`

GetEndpointLabelIdsOk returns a tuple with the EndpointLabelIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointLabelIds

`func (o *RuleDetail) SetEndpointLabelIds(v []string)`

SetEndpointLabelIds sets EndpointLabelIds field to given value.

### HasEndpointLabelIds

`func (o *RuleDetail) HasEndpointLabelIds() bool`

HasEndpointLabelIds returns a boolean if a field has been set.


### GetVisitedSitesFilter

`func (o *RuleDetail) GetVisitedSitesFilter() []string`

GetVisitedSitesFilter returns the VisitedSitesFilter field if non-nil, zero value otherwise.

### GetVisitedSitesFilterOk

`func (o *RuleDetail) GetVisitedSitesFilterOk() ([]string, bool)`

GetVisitedSitesFilterOk returns a tuple with the VisitedSitesFilter field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVisitedSitesFilter

`func (o *RuleDetail) SetVisitedSitesFilter(v []string)`

SetVisitedSitesFilter sets VisitedSitesFilter field to given value.

### HasVisitedSitesFilter

`func (o *RuleDetail) HasVisitedSitesFilter() bool`

HasVisitedSitesFilter returns a boolean if a field has been set.


### GetNotifications

`func (o *RuleDetail) GetNotifications() AlertNotification`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *RuleDetail) GetNotificationsOk() (*AlertNotification, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *RuleDetail) SetNotifications(v AlertNotification)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *RuleDetail) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.


### GetTests

`func (o *RuleDetail) GetTests() []AlertSimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *RuleDetail) GetTestsOk() ([]AlertSimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *RuleDetail) SetTests(v []AlertSimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *RuleDetail) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetTestIds

`func (o *RuleDetail) GetTestIds() []string`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *RuleDetail) GetTestIdsOk() ([]string, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *RuleDetail) SetTestIds(v []string)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *RuleDetail) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetOptimization

`func (o *RuleDetail) GetOptimization() AlertRuleOptimization`

GetOptimization returns the Optimization field if non-nil, zero value otherwise.

### GetOptimizationOk

`func (o *RuleDetail) GetOptimizationOk() (*AlertRuleOptimization, bool)`

GetOptimizationOk returns a tuple with the Optimization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOptimization

`func (o *RuleDetail) SetOptimization(v AlertRuleOptimization)`

SetOptimization sets Optimization field to given value.

### HasOptimization

`func (o *RuleDetail) HasOptimization() bool`

HasOptimization returns a boolean if a field has been set.

### SetOptimizationNil

`func (o *RuleDetail) SetOptimizationNil()`

SetOptimizationNil sets the value for Optimization to be an explicit nil

### UnsetOptimization

`func (o *RuleDetail) UnsetOptimization()`

UnsetOptimization ensures that no value is present for Optimization, not even an explicit nil

### GetLinks

`func (o *RuleDetail) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *RuleDetail) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *RuleDetail) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *RuleDetail) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


