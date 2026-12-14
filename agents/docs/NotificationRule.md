# NotificationRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | Agent notification rule ID | [optional] [readonly] 
**RuleName** | Pointer to **string** | Name of the agent notification rule | [optional] 
**Expression** | Pointer to **string** | Expression of agent notification rule | [optional] 
**NotifyOnClear** | Pointer to **bool** | Send notification when notification clears | [optional] 
**IsDefault** | Pointer to **bool** | Agent notification rule will be automatically included on all new Enterprise Agents. | [optional] 

## Methods

### NewNotificationRule

`func NewNotificationRule() *NotificationRule`

NewNotificationRule instantiates a new NotificationRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationRuleWithDefaults

`func NewNotificationRuleWithDefaults() *NotificationRule`

NewNotificationRuleWithDefaults instantiates a new NotificationRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *NotificationRule) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *NotificationRule) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *NotificationRule) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *NotificationRule) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetRuleName

`func (o *NotificationRule) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *NotificationRule) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *NotificationRule) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.

### HasRuleName

`func (o *NotificationRule) HasRuleName() bool`

HasRuleName returns a boolean if a field has been set.


### GetExpression

`func (o *NotificationRule) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *NotificationRule) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *NotificationRule) SetExpression(v string)`

SetExpression sets Expression field to given value.

### HasExpression

`func (o *NotificationRule) HasExpression() bool`

HasExpression returns a boolean if a field has been set.


### GetNotifyOnClear

`func (o *NotificationRule) GetNotifyOnClear() bool`

GetNotifyOnClear returns the NotifyOnClear field if non-nil, zero value otherwise.

### GetNotifyOnClearOk

`func (o *NotificationRule) GetNotifyOnClearOk() (*bool, bool)`

GetNotifyOnClearOk returns a tuple with the NotifyOnClear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOnClear

`func (o *NotificationRule) SetNotifyOnClear(v bool)`

SetNotifyOnClear sets NotifyOnClear field to given value.

### HasNotifyOnClear

`func (o *NotificationRule) HasNotifyOnClear() bool`

HasNotifyOnClear returns a boolean if a field has been set.


### GetIsDefault

`func (o *NotificationRule) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *NotificationRule) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *NotificationRule) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *NotificationRule) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


