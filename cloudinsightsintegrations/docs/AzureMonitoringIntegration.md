# AzureMonitoringIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique ID for the Azure inventory or flow logs monitoring integration. | 
**Name** | **string** | The name of the Azure inventory or flow logs monitoring integration. | 
**AppId** | **string** | The Application (client) ID of the service principal. | 
**Password** | **string** | The client secret value. For security reasons, the client secret value is masked. | 
**AzureTenantId** | **string** | The Azure Active Directory tenant ID. | 
**ServiceBusQueueUrl** | Pointer to **string** | The URL of the Service Bus Queue. Relevant only for flow logs monitoring integrations. | [optional] 
**MonitoringType** | **string** | The type of monitoring integration. | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAzureMonitoringIntegration

`func NewAzureMonitoringIntegration(id string, name string, appId string, password string, azureTenantId string, monitoringType string) *AzureMonitoringIntegration`

NewAzureMonitoringIntegration instantiates a new AzureMonitoringIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureMonitoringIntegrationWithDefaults

`func NewAzureMonitoringIntegrationWithDefaults() *AzureMonitoringIntegration`

NewAzureMonitoringIntegrationWithDefaults instantiates a new AzureMonitoringIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AzureMonitoringIntegration) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AzureMonitoringIntegration) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AzureMonitoringIntegration) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *AzureMonitoringIntegration) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AzureMonitoringIntegration) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AzureMonitoringIntegration) SetName(v string)`

SetName sets Name field to given value.


### GetAppId

`func (o *AzureMonitoringIntegration) GetAppId() string`

GetAppId returns the AppId field if non-nil, zero value otherwise.

### GetAppIdOk

`func (o *AzureMonitoringIntegration) GetAppIdOk() (*string, bool)`

GetAppIdOk returns a tuple with the AppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppId

`func (o *AzureMonitoringIntegration) SetAppId(v string)`

SetAppId sets AppId field to given value.


### GetPassword

`func (o *AzureMonitoringIntegration) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *AzureMonitoringIntegration) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *AzureMonitoringIntegration) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetAzureTenantId

`func (o *AzureMonitoringIntegration) GetAzureTenantId() string`

GetAzureTenantId returns the AzureTenantId field if non-nil, zero value otherwise.

### GetAzureTenantIdOk

`func (o *AzureMonitoringIntegration) GetAzureTenantIdOk() (*string, bool)`

GetAzureTenantIdOk returns a tuple with the AzureTenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureTenantId

`func (o *AzureMonitoringIntegration) SetAzureTenantId(v string)`

SetAzureTenantId sets AzureTenantId field to given value.


### GetServiceBusQueueUrl

`func (o *AzureMonitoringIntegration) GetServiceBusQueueUrl() string`

GetServiceBusQueueUrl returns the ServiceBusQueueUrl field if non-nil, zero value otherwise.

### GetServiceBusQueueUrlOk

`func (o *AzureMonitoringIntegration) GetServiceBusQueueUrlOk() (*string, bool)`

GetServiceBusQueueUrlOk returns a tuple with the ServiceBusQueueUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServiceBusQueueUrl

`func (o *AzureMonitoringIntegration) SetServiceBusQueueUrl(v string)`

SetServiceBusQueueUrl sets ServiceBusQueueUrl field to given value.

### HasServiceBusQueueUrl

`func (o *AzureMonitoringIntegration) HasServiceBusQueueUrl() bool`

HasServiceBusQueueUrl returns a boolean if a field has been set.


### GetMonitoringType

`func (o *AzureMonitoringIntegration) GetMonitoringType() string`

GetMonitoringType returns the MonitoringType field if non-nil, zero value otherwise.

### GetMonitoringTypeOk

`func (o *AzureMonitoringIntegration) GetMonitoringTypeOk() (*string, bool)`

GetMonitoringTypeOk returns a tuple with the MonitoringType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoringType

`func (o *AzureMonitoringIntegration) SetMonitoringType(v string)`

SetMonitoringType sets MonitoringType field to given value.


### GetLinks

`func (o *AzureMonitoringIntegration) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AzureMonitoringIntegration) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AzureMonitoringIntegration) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AzureMonitoringIntegration) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


