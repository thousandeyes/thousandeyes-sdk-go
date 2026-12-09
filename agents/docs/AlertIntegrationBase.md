# AlertIntegrationBase

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IntegrationId** | Pointer to **string** | Unique ID of the integration. | [optional] 
**IntegrationName** | Pointer to **string** | Name of the integration. | [optional] 
**IntegrationType** | Pointer to [**AlertIntegrationType**](AlertIntegrationType.md) |  | [optional] 
**Target** | Pointer to **string** | Target URL of the integration. | [optional] 
**AuthMethod** | Pointer to **string** | (PagerDuty only) Authentication method. | [optional] 
**AuthUser** | Pointer to **string** | (PagerDuty only) Authentication user. | [optional] 
**AuthToken** | Pointer to **string** | (PagerDuty only) Authentication token. | [optional] 
**Channel** | Pointer to **string** | (Slack only) Slack &#x60;#channel&#x60; or &#x60;@user&#x60;. | [optional] 

## Methods

### NewAlertIntegrationBase

`func NewAlertIntegrationBase() *AlertIntegrationBase`

NewAlertIntegrationBase instantiates a new AlertIntegrationBase object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertIntegrationBaseWithDefaults

`func NewAlertIntegrationBaseWithDefaults() *AlertIntegrationBase`

NewAlertIntegrationBaseWithDefaults instantiates a new AlertIntegrationBase object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegrationId

`func (o *AlertIntegrationBase) GetIntegrationId() string`

GetIntegrationId returns the IntegrationId field if non-nil, zero value otherwise.

### GetIntegrationIdOk

`func (o *AlertIntegrationBase) GetIntegrationIdOk() (*string, bool)`

GetIntegrationIdOk returns a tuple with the IntegrationId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationId

`func (o *AlertIntegrationBase) SetIntegrationId(v string)`

SetIntegrationId sets IntegrationId field to given value.

### HasIntegrationId

`func (o *AlertIntegrationBase) HasIntegrationId() bool`

HasIntegrationId returns a boolean if a field has been set.


### GetIntegrationName

`func (o *AlertIntegrationBase) GetIntegrationName() string`

GetIntegrationName returns the IntegrationName field if non-nil, zero value otherwise.

### GetIntegrationNameOk

`func (o *AlertIntegrationBase) GetIntegrationNameOk() (*string, bool)`

GetIntegrationNameOk returns a tuple with the IntegrationName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationName

`func (o *AlertIntegrationBase) SetIntegrationName(v string)`

SetIntegrationName sets IntegrationName field to given value.

### HasIntegrationName

`func (o *AlertIntegrationBase) HasIntegrationName() bool`

HasIntegrationName returns a boolean if a field has been set.


### GetIntegrationType

`func (o *AlertIntegrationBase) GetIntegrationType() AlertIntegrationType`

GetIntegrationType returns the IntegrationType field if non-nil, zero value otherwise.

### GetIntegrationTypeOk

`func (o *AlertIntegrationBase) GetIntegrationTypeOk() (*AlertIntegrationType, bool)`

GetIntegrationTypeOk returns a tuple with the IntegrationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationType

`func (o *AlertIntegrationBase) SetIntegrationType(v AlertIntegrationType)`

SetIntegrationType sets IntegrationType field to given value.

### HasIntegrationType

`func (o *AlertIntegrationBase) HasIntegrationType() bool`

HasIntegrationType returns a boolean if a field has been set.


### GetTarget

`func (o *AlertIntegrationBase) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *AlertIntegrationBase) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *AlertIntegrationBase) SetTarget(v string)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *AlertIntegrationBase) HasTarget() bool`

HasTarget returns a boolean if a field has been set.


### GetAuthMethod

`func (o *AlertIntegrationBase) GetAuthMethod() string`

GetAuthMethod returns the AuthMethod field if non-nil, zero value otherwise.

### GetAuthMethodOk

`func (o *AlertIntegrationBase) GetAuthMethodOk() (*string, bool)`

GetAuthMethodOk returns a tuple with the AuthMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthMethod

`func (o *AlertIntegrationBase) SetAuthMethod(v string)`

SetAuthMethod sets AuthMethod field to given value.

### HasAuthMethod

`func (o *AlertIntegrationBase) HasAuthMethod() bool`

HasAuthMethod returns a boolean if a field has been set.


### GetAuthUser

`func (o *AlertIntegrationBase) GetAuthUser() string`

GetAuthUser returns the AuthUser field if non-nil, zero value otherwise.

### GetAuthUserOk

`func (o *AlertIntegrationBase) GetAuthUserOk() (*string, bool)`

GetAuthUserOk returns a tuple with the AuthUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthUser

`func (o *AlertIntegrationBase) SetAuthUser(v string)`

SetAuthUser sets AuthUser field to given value.

### HasAuthUser

`func (o *AlertIntegrationBase) HasAuthUser() bool`

HasAuthUser returns a boolean if a field has been set.


### GetAuthToken

`func (o *AlertIntegrationBase) GetAuthToken() string`

GetAuthToken returns the AuthToken field if non-nil, zero value otherwise.

### GetAuthTokenOk

`func (o *AlertIntegrationBase) GetAuthTokenOk() (*string, bool)`

GetAuthTokenOk returns a tuple with the AuthToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthToken

`func (o *AlertIntegrationBase) SetAuthToken(v string)`

SetAuthToken sets AuthToken field to given value.

### HasAuthToken

`func (o *AlertIntegrationBase) HasAuthToken() bool`

HasAuthToken returns a boolean if a field has been set.


### GetChannel

`func (o *AlertIntegrationBase) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *AlertIntegrationBase) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *AlertIntegrationBase) SetChannel(v string)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *AlertIntegrationBase) HasChannel() bool`

HasChannel returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


