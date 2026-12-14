# NotificationRuleDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**RuleId** | Pointer to **string** | Agent notification rule ID | [optional] [readonly] 
**RuleName** | Pointer to **string** | Name of the agent notification rule | [optional] 
**Expression** | Pointer to **string** | Expression of agent notification rule | [optional] 
**NotifyOnClear** | Pointer to **bool** | Send notification when notification clears | [optional] 
**IsDefault** | Pointer to **bool** | Agent notification rule will be automatically included on all new Enterprise Agents. | [optional] 
**Notifications** | Pointer to [**AgentNotification**](AgentNotification.md) |  | [optional] 
**Agents** | Pointer to [**[]AgentResponse**](AgentResponse.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewNotificationRuleDetail

`func NewNotificationRuleDetail() *NotificationRuleDetail`

NewNotificationRuleDetail instantiates a new NotificationRuleDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationRuleDetailWithDefaults

`func NewNotificationRuleDetailWithDefaults() *NotificationRuleDetail`

NewNotificationRuleDetailWithDefaults instantiates a new NotificationRuleDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRuleId

`func (o *NotificationRuleDetail) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *NotificationRuleDetail) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *NotificationRuleDetail) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *NotificationRuleDetail) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetRuleName

`func (o *NotificationRuleDetail) GetRuleName() string`

GetRuleName returns the RuleName field if non-nil, zero value otherwise.

### GetRuleNameOk

`func (o *NotificationRuleDetail) GetRuleNameOk() (*string, bool)`

GetRuleNameOk returns a tuple with the RuleName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleName

`func (o *NotificationRuleDetail) SetRuleName(v string)`

SetRuleName sets RuleName field to given value.

### HasRuleName

`func (o *NotificationRuleDetail) HasRuleName() bool`

HasRuleName returns a boolean if a field has been set.


### GetExpression

`func (o *NotificationRuleDetail) GetExpression() string`

GetExpression returns the Expression field if non-nil, zero value otherwise.

### GetExpressionOk

`func (o *NotificationRuleDetail) GetExpressionOk() (*string, bool)`

GetExpressionOk returns a tuple with the Expression field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpression

`func (o *NotificationRuleDetail) SetExpression(v string)`

SetExpression sets Expression field to given value.

### HasExpression

`func (o *NotificationRuleDetail) HasExpression() bool`

HasExpression returns a boolean if a field has been set.


### GetNotifyOnClear

`func (o *NotificationRuleDetail) GetNotifyOnClear() bool`

GetNotifyOnClear returns the NotifyOnClear field if non-nil, zero value otherwise.

### GetNotifyOnClearOk

`func (o *NotificationRuleDetail) GetNotifyOnClearOk() (*bool, bool)`

GetNotifyOnClearOk returns a tuple with the NotifyOnClear field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifyOnClear

`func (o *NotificationRuleDetail) SetNotifyOnClear(v bool)`

SetNotifyOnClear sets NotifyOnClear field to given value.

### HasNotifyOnClear

`func (o *NotificationRuleDetail) HasNotifyOnClear() bool`

HasNotifyOnClear returns a boolean if a field has been set.


### GetIsDefault

`func (o *NotificationRuleDetail) GetIsDefault() bool`

GetIsDefault returns the IsDefault field if non-nil, zero value otherwise.

### GetIsDefaultOk

`func (o *NotificationRuleDetail) GetIsDefaultOk() (*bool, bool)`

GetIsDefaultOk returns a tuple with the IsDefault field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDefault

`func (o *NotificationRuleDetail) SetIsDefault(v bool)`

SetIsDefault sets IsDefault field to given value.

### HasIsDefault

`func (o *NotificationRuleDetail) HasIsDefault() bool`

HasIsDefault returns a boolean if a field has been set.


### GetNotifications

`func (o *NotificationRuleDetail) GetNotifications() AgentNotification`

GetNotifications returns the Notifications field if non-nil, zero value otherwise.

### GetNotificationsOk

`func (o *NotificationRuleDetail) GetNotificationsOk() (*AgentNotification, bool)`

GetNotificationsOk returns a tuple with the Notifications field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotifications

`func (o *NotificationRuleDetail) SetNotifications(v AgentNotification)`

SetNotifications sets Notifications field to given value.

### HasNotifications

`func (o *NotificationRuleDetail) HasNotifications() bool`

HasNotifications returns a boolean if a field has been set.


### GetAgents

`func (o *NotificationRuleDetail) GetAgents() []AgentResponse`

GetAgents returns the Agents field if non-nil, zero value otherwise.

### GetAgentsOk

`func (o *NotificationRuleDetail) GetAgentsOk() ([]AgentResponse, bool)`

GetAgentsOk returns a tuple with the Agents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgents

`func (o *NotificationRuleDetail) SetAgents(v []AgentResponse)`

SetAgents sets Agents field to given value.

### HasAgents

`func (o *NotificationRuleDetail) HasAgents() bool`

HasAgents returns a boolean if a field has been set.


### GetLinks

`func (o *NotificationRuleDetail) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *NotificationRuleDetail) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *NotificationRuleDetail) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *NotificationRuleDetail) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


