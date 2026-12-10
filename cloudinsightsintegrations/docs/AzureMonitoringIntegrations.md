# AzureMonitoringIntegrations

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Integrations** | [**[]AzureMonitoringIntegration**](AzureMonitoringIntegration.md) | The list of Azure inventory and flow logs monitoring integrations. | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAzureMonitoringIntegrations

`func NewAzureMonitoringIntegrations(integrations []AzureMonitoringIntegration) *AzureMonitoringIntegrations`

NewAzureMonitoringIntegrations instantiates a new AzureMonitoringIntegrations object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureMonitoringIntegrationsWithDefaults

`func NewAzureMonitoringIntegrationsWithDefaults() *AzureMonitoringIntegrations`

NewAzureMonitoringIntegrationsWithDefaults instantiates a new AzureMonitoringIntegrations object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegrations

`func (o *AzureMonitoringIntegrations) GetIntegrations() []AzureMonitoringIntegration`

GetIntegrations returns the Integrations field if non-nil, zero value otherwise.

### GetIntegrationsOk

`func (o *AzureMonitoringIntegrations) GetIntegrationsOk() ([]AzureMonitoringIntegration, bool)`

GetIntegrationsOk returns a tuple with the Integrations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrations

`func (o *AzureMonitoringIntegrations) SetIntegrations(v []AzureMonitoringIntegration)`

SetIntegrations sets Integrations field to given value.


### GetLinks

`func (o *AzureMonitoringIntegrations) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AzureMonitoringIntegrations) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AzureMonitoringIntegrations) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AzureMonitoringIntegrations) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


