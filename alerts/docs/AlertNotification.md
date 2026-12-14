# AlertNotification

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Email** | Pointer to [**NotificationEmail**](NotificationEmail.md) |  | [optional] 
**ThirdParty** | Pointer to [**[]NotificationThirdParty**](NotificationThirdParty.md) | Third party notifications. | [optional] 
**Webhook** | Pointer to [**[]NotificationWebhook**](NotificationWebhook.md) | Webhook notifications. | [optional] 
**CustomWebhook** | Pointer to [**[]NotificationCustomWebhook**](NotificationCustomWebhook.md) | Custom webhook notifications. | [optional] 

## Methods

### NewAlertNotification

`func NewAlertNotification() *AlertNotification`

NewAlertNotification instantiates a new AlertNotification object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertNotificationWithDefaults

`func NewAlertNotificationWithDefaults() *AlertNotification`

NewAlertNotificationWithDefaults instantiates a new AlertNotification object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEmail

`func (o *AlertNotification) GetEmail() NotificationEmail`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *AlertNotification) GetEmailOk() (*NotificationEmail, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *AlertNotification) SetEmail(v NotificationEmail)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *AlertNotification) HasEmail() bool`

HasEmail returns a boolean if a field has been set.


### GetThirdParty

`func (o *AlertNotification) GetThirdParty() []NotificationThirdParty`

GetThirdParty returns the ThirdParty field if non-nil, zero value otherwise.

### GetThirdPartyOk

`func (o *AlertNotification) GetThirdPartyOk() ([]NotificationThirdParty, bool)`

GetThirdPartyOk returns a tuple with the ThirdParty field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetThirdParty

`func (o *AlertNotification) SetThirdParty(v []NotificationThirdParty)`

SetThirdParty sets ThirdParty field to given value.

### HasThirdParty

`func (o *AlertNotification) HasThirdParty() bool`

HasThirdParty returns a boolean if a field has been set.


### GetWebhook

`func (o *AlertNotification) GetWebhook() []NotificationWebhook`

GetWebhook returns the Webhook field if non-nil, zero value otherwise.

### GetWebhookOk

`func (o *AlertNotification) GetWebhookOk() ([]NotificationWebhook, bool)`

GetWebhookOk returns a tuple with the Webhook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWebhook

`func (o *AlertNotification) SetWebhook(v []NotificationWebhook)`

SetWebhook sets Webhook field to given value.

### HasWebhook

`func (o *AlertNotification) HasWebhook() bool`

HasWebhook returns a boolean if a field has been set.


### GetCustomWebhook

`func (o *AlertNotification) GetCustomWebhook() []NotificationCustomWebhook`

GetCustomWebhook returns the CustomWebhook field if non-nil, zero value otherwise.

### GetCustomWebhookOk

`func (o *AlertNotification) GetCustomWebhookOk() ([]NotificationCustomWebhook, bool)`

GetCustomWebhookOk returns a tuple with the CustomWebhook field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomWebhook

`func (o *AlertNotification) SetCustomWebhook(v []NotificationCustomWebhook)`

SetCustomWebhook sets CustomWebhook field to given value.

### HasCustomWebhook

`func (o *AlertNotification) HasCustomWebhook() bool`

HasCustomWebhook returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


