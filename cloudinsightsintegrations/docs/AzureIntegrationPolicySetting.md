# AzureIntegrationPolicySetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnabledResourceGroupTypes** | [**[]AzureResourceGroupType**](AzureResourceGroupType.md) | The set of Azure resource group types included in inventory monitoring. | 
**SubscriptionsPolicy** | [**SubscriptionsPolicy**](SubscriptionsPolicy.md) |  | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAzureIntegrationPolicySetting

`func NewAzureIntegrationPolicySetting(enabledResourceGroupTypes []AzureResourceGroupType, subscriptionsPolicy SubscriptionsPolicy) *AzureIntegrationPolicySetting`

NewAzureIntegrationPolicySetting instantiates a new AzureIntegrationPolicySetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAzureIntegrationPolicySettingWithDefaults

`func NewAzureIntegrationPolicySettingWithDefaults() *AzureIntegrationPolicySetting`

NewAzureIntegrationPolicySettingWithDefaults instantiates a new AzureIntegrationPolicySetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabledResourceGroupTypes

`func (o *AzureIntegrationPolicySetting) GetEnabledResourceGroupTypes() []AzureResourceGroupType`

GetEnabledResourceGroupTypes returns the EnabledResourceGroupTypes field if non-nil, zero value otherwise.

### GetEnabledResourceGroupTypesOk

`func (o *AzureIntegrationPolicySetting) GetEnabledResourceGroupTypesOk() ([]AzureResourceGroupType, bool)`

GetEnabledResourceGroupTypesOk returns a tuple with the EnabledResourceGroupTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabledResourceGroupTypes

`func (o *AzureIntegrationPolicySetting) SetEnabledResourceGroupTypes(v []AzureResourceGroupType)`

SetEnabledResourceGroupTypes sets EnabledResourceGroupTypes field to given value.


### GetSubscriptionsPolicy

`func (o *AzureIntegrationPolicySetting) GetSubscriptionsPolicy() SubscriptionsPolicy`

GetSubscriptionsPolicy returns the SubscriptionsPolicy field if non-nil, zero value otherwise.

### GetSubscriptionsPolicyOk

`func (o *AzureIntegrationPolicySetting) GetSubscriptionsPolicyOk() (*SubscriptionsPolicy, bool)`

GetSubscriptionsPolicyOk returns a tuple with the SubscriptionsPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSubscriptionsPolicy

`func (o *AzureIntegrationPolicySetting) SetSubscriptionsPolicy(v SubscriptionsPolicy)`

SetSubscriptionsPolicy sets SubscriptionsPolicy field to given value.


### GetLinks

`func (o *AzureIntegrationPolicySetting) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AzureIntegrationPolicySetting) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AzureIntegrationPolicySetting) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AzureIntegrationPolicySetting) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


