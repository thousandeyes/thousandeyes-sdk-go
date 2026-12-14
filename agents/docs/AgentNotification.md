# AgentNotification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to [**AlertEmail**](AlertEmail.md) |  | [optional] 
**ThirdParty** | Pointer to [**[]AlertIntegrationBase**](AlertIntegrationBase.md) |  | [optional] 
**Webhook** | Pointer to [**[]AlertIntegrationBase**](AlertIntegrationBase.md) |  | [optional] 

## Methods

### NewAgentNotification

`func NewAgentNotification() *AgentNotification`

NewAgentNotification instantiates a new AgentNotification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAgentNotificationWithDefaults

`func NewAgentNotificationWithDefaults() *AgentNotification`

NewAgentNotificationWithDefaults instantiates a new AgentNotification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *AgentNotification) GetEmail() AlertEmail`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *AgentNotification) GetEmailOk() (*AlertEmail, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *AgentNotification) SetEmail(v AlertEmail)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *AgentNotification) HasEmail() bool`

HasEmail returns a boolean if a field has been set.


### GetThirdParty

`func (o *AgentNotification) GetThirdParty() []AlertIntegrationBase`

GetThirdParty returns the ThirdParty field if non-nil, zero value otherwise.

### GetThirdPartyOk

`func (o *AgentNotification) GetThirdPartyOk() ([]AlertIntegrationBase, bool)`

GetThirdPartyOk returns a tuple with the ThirdParty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdParty

`func (o *AgentNotification) SetThirdParty(v []AlertIntegrationBase)`

SetThirdParty sets ThirdParty field to given value.

### HasThirdParty

`func (o *AgentNotification) HasThirdParty() bool`

HasThirdParty returns a boolean if a field has been set.


### GetWebhook

`func (o *AgentNotification) GetWebhook() []AlertIntegrationBase`

GetWebhook returns the Webhook field if non-nil, zero value otherwise.

### GetWebhookOk

`func (o *AgentNotification) GetWebhookOk() ([]AlertIntegrationBase, bool)`

GetWebhookOk returns a tuple with the Webhook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhook

`func (o *AgentNotification) SetWebhook(v []AlertIntegrationBase)`

SetWebhook sets Webhook field to given value.

### HasWebhook

`func (o *AgentNotification) HasWebhook() bool`

HasWebhook returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


