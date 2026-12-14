# AzureInventoryIntegrationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The name of the Azure inventory monitoring integration. | 
**AppId** | **string** | The Application (client) ID of the service principal. | 
**Password** | **string** | The client secret value. | 
**AzureTenantId** | **string** | The Azure Active Directory tenant ID. | 

## Methods

### NewAzureInventoryIntegrationRequest

`func NewAzureInventoryIntegrationRequest(name string, appId string, password string, azureTenantId string) *AzureInventoryIntegrationRequest`

NewAzureInventoryIntegrationRequest instantiates a new AzureInventoryIntegrationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureInventoryIntegrationRequestWithDefaults

`func NewAzureInventoryIntegrationRequestWithDefaults() *AzureInventoryIntegrationRequest`

NewAzureInventoryIntegrationRequestWithDefaults instantiates a new AzureInventoryIntegrationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *AzureInventoryIntegrationRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AzureInventoryIntegrationRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AzureInventoryIntegrationRequest) SetName(v string)`

SetName sets Name field to given value.


### GetAppId

`func (o *AzureInventoryIntegrationRequest) GetAppId() string`

GetAppId returns the AppId field if non-nil, zero value otherwise.

### GetAppIdOk

`func (o *AzureInventoryIntegrationRequest) GetAppIdOk() (*string, bool)`

GetAppIdOk returns a tuple with the AppId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAppId

`func (o *AzureInventoryIntegrationRequest) SetAppId(v string)`

SetAppId sets AppId field to given value.


### GetPassword

`func (o *AzureInventoryIntegrationRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *AzureInventoryIntegrationRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *AzureInventoryIntegrationRequest) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetAzureTenantId

`func (o *AzureInventoryIntegrationRequest) GetAzureTenantId() string`

GetAzureTenantId returns the AzureTenantId field if non-nil, zero value otherwise.

### GetAzureTenantIdOk

`func (o *AzureInventoryIntegrationRequest) GetAzureTenantIdOk() (*string, bool)`

GetAzureTenantIdOk returns a tuple with the AzureTenantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAzureTenantId

`func (o *AzureInventoryIntegrationRequest) SetAzureTenantId(v string)`

SetAzureTenantId sets AzureTenantId field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


