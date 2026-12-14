# ListNotificationRulesResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AgentAlertRules** | Pointer to [**[]NotificationRule**](NotificationRule.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewListNotificationRulesResponse

`func NewListNotificationRulesResponse() *ListNotificationRulesResponse`

NewListNotificationRulesResponse instantiates a new ListNotificationRulesResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewListNotificationRulesResponseWithDefaults

`func NewListNotificationRulesResponseWithDefaults() *ListNotificationRulesResponse`

NewListNotificationRulesResponseWithDefaults instantiates a new ListNotificationRulesResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAgentAlertRules

`func (o *ListNotificationRulesResponse) GetAgentAlertRules() []NotificationRule`

GetAgentAlertRules returns the AgentAlertRules field if non-nil, zero value otherwise.

### GetAgentAlertRulesOk

`func (o *ListNotificationRulesResponse) GetAgentAlertRulesOk() ([]NotificationRule, bool)`

GetAgentAlertRulesOk returns a tuple with the AgentAlertRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentAlertRules

`func (o *ListNotificationRulesResponse) SetAgentAlertRules(v []NotificationRule)`

SetAgentAlertRules sets AgentAlertRules field to given value.

### HasAgentAlertRules

`func (o *ListNotificationRulesResponse) HasAgentAlertRules() bool`

HasAgentAlertRules returns a boolean if a field has been set.


### GetLinks

`func (o *ListNotificationRulesResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ListNotificationRulesResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ListNotificationRulesResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ListNotificationRulesResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


