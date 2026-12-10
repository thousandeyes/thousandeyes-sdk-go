# NotificationCustomWebhook

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IntegrationId** | Pointer to **string** | Integration ID. | [optional] 
**IntegrationType** | Pointer to [**CustomWebhookIntegrationType**](CustomWebhookIntegrationType.md) |  | [optional] 
**IntegrationName** | Pointer to **string** | User-configured name of the integration. | [optional] 
**Target** | Pointer to **string** | Webhook target URL. | [optional] 

## Methods

### NewNotificationCustomWebhook

`func NewNotificationCustomWebhook() *NotificationCustomWebhook`

NewNotificationCustomWebhook instantiates a new NotificationCustomWebhook object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNotificationCustomWebhookWithDefaults

`func NewNotificationCustomWebhookWithDefaults() *NotificationCustomWebhook`

NewNotificationCustomWebhookWithDefaults instantiates a new NotificationCustomWebhook object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegrationId

`func (o *NotificationCustomWebhook) GetIntegrationId() string`

GetIntegrationId returns the IntegrationId field if non-nil, zero value otherwise.

### GetIntegrationIdOk

`func (o *NotificationCustomWebhook) GetIntegrationIdOk() (*string, bool)`

GetIntegrationIdOk returns a tuple with the IntegrationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationId

`func (o *NotificationCustomWebhook) SetIntegrationId(v string)`

SetIntegrationId sets IntegrationId field to given value.

### HasIntegrationId

`func (o *NotificationCustomWebhook) HasIntegrationId() bool`

HasIntegrationId returns a boolean if a field has been set.


### GetIntegrationType

`func (o *NotificationCustomWebhook) GetIntegrationType() CustomWebhookIntegrationType`

GetIntegrationType returns the IntegrationType field if non-nil, zero value otherwise.

### GetIntegrationTypeOk

`func (o *NotificationCustomWebhook) GetIntegrationTypeOk() (*CustomWebhookIntegrationType, bool)`

GetIntegrationTypeOk returns a tuple with the IntegrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationType

`func (o *NotificationCustomWebhook) SetIntegrationType(v CustomWebhookIntegrationType)`

SetIntegrationType sets IntegrationType field to given value.

### HasIntegrationType

`func (o *NotificationCustomWebhook) HasIntegrationType() bool`

HasIntegrationType returns a boolean if a field has been set.


### GetIntegrationName

`func (o *NotificationCustomWebhook) GetIntegrationName() string`

GetIntegrationName returns the IntegrationName field if non-nil, zero value otherwise.

### GetIntegrationNameOk

`func (o *NotificationCustomWebhook) GetIntegrationNameOk() (*string, bool)`

GetIntegrationNameOk returns a tuple with the IntegrationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationName

`func (o *NotificationCustomWebhook) SetIntegrationName(v string)`

SetIntegrationName sets IntegrationName field to given value.

### HasIntegrationName

`func (o *NotificationCustomWebhook) HasIntegrationName() bool`

HasIntegrationName returns a boolean if a field has been set.


### GetTarget

`func (o *NotificationCustomWebhook) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *NotificationCustomWebhook) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *NotificationCustomWebhook) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *NotificationCustomWebhook) HasTarget() bool`

HasTarget returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


