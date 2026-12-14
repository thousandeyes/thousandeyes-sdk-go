# NotificationWebhook

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IntegrationId** | Pointer to **string** | Integration ID. | [optional] 
**IntegrationType** | Pointer to [**WebhookIntegrationType**](WebhookIntegrationType.md) |  | [optional] 
**IntegrationName** | Pointer to **string** | Name of the integration, configured by the user. | [optional] 
**Target** | Pointer to **string** | Webhook target URL. | [optional] 

## Methods

### NewNotificationWebhook

`func NewNotificationWebhook() *NotificationWebhook`

NewNotificationWebhook instantiates a new NotificationWebhook object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationWebhookWithDefaults

`func NewNotificationWebhookWithDefaults() *NotificationWebhook`

NewNotificationWebhookWithDefaults instantiates a new NotificationWebhook object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegrationId

`func (o *NotificationWebhook) GetIntegrationId() string`

GetIntegrationId returns the IntegrationId field if non-nil, zero value otherwise.

### GetIntegrationIdOk

`func (o *NotificationWebhook) GetIntegrationIdOk() (*string, bool)`

GetIntegrationIdOk returns a tuple with the IntegrationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationId

`func (o *NotificationWebhook) SetIntegrationId(v string)`

SetIntegrationId sets IntegrationId field to given value.

### HasIntegrationId

`func (o *NotificationWebhook) HasIntegrationId() bool`

HasIntegrationId returns a boolean if a field has been set.


### GetIntegrationType

`func (o *NotificationWebhook) GetIntegrationType() WebhookIntegrationType`

GetIntegrationType returns the IntegrationType field if non-nil, zero value otherwise.

### GetIntegrationTypeOk

`func (o *NotificationWebhook) GetIntegrationTypeOk() (*WebhookIntegrationType, bool)`

GetIntegrationTypeOk returns a tuple with the IntegrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationType

`func (o *NotificationWebhook) SetIntegrationType(v WebhookIntegrationType)`

SetIntegrationType sets IntegrationType field to given value.

### HasIntegrationType

`func (o *NotificationWebhook) HasIntegrationType() bool`

HasIntegrationType returns a boolean if a field has been set.


### GetIntegrationName

`func (o *NotificationWebhook) GetIntegrationName() string`

GetIntegrationName returns the IntegrationName field if non-nil, zero value otherwise.

### GetIntegrationNameOk

`func (o *NotificationWebhook) GetIntegrationNameOk() (*string, bool)`

GetIntegrationNameOk returns a tuple with the IntegrationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationName

`func (o *NotificationWebhook) SetIntegrationName(v string)`

SetIntegrationName sets IntegrationName field to given value.

### HasIntegrationName

`func (o *NotificationWebhook) HasIntegrationName() bool`

HasIntegrationName returns a boolean if a field has been set.


### GetTarget

`func (o *NotificationWebhook) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *NotificationWebhook) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *NotificationWebhook) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *NotificationWebhook) HasTarget() bool`

HasTarget returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


