# AwsIntegrationPolicySetting

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EnabledResourceGroupTypes** | [**[]AwsResourceGroupType**](AwsResourceGroupType.md) | The set of AWS resource group types included in inventory monitoring. | 
**EnabledRegions** | [**[]AwsRegion**](AwsRegion.md) | The AWS regions that ThousandEyes inventories for the account group. | 
**EnabledCloudtrail** | **bool** | Indicates whether CloudTrail integration is enabled for AWS inventory monitoring. | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAwsIntegrationPolicySetting

`func NewAwsIntegrationPolicySetting(enabledResourceGroupTypes []AwsResourceGroupType, enabledRegions []AwsRegion, enabledCloudtrail bool) *AwsIntegrationPolicySetting`

NewAwsIntegrationPolicySetting instantiates a new AwsIntegrationPolicySetting object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsIntegrationPolicySettingWithDefaults

`func NewAwsIntegrationPolicySettingWithDefaults() *AwsIntegrationPolicySetting`

NewAwsIntegrationPolicySettingWithDefaults instantiates a new AwsIntegrationPolicySetting object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEnabledResourceGroupTypes

`func (o *AwsIntegrationPolicySetting) GetEnabledResourceGroupTypes() []AwsResourceGroupType`

GetEnabledResourceGroupTypes returns the EnabledResourceGroupTypes field if non-nil, zero value otherwise.

### GetEnabledResourceGroupTypesOk

`func (o *AwsIntegrationPolicySetting) GetEnabledResourceGroupTypesOk() ([]AwsResourceGroupType, bool)`

GetEnabledResourceGroupTypesOk returns a tuple with the EnabledResourceGroupTypes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabledResourceGroupTypes

`func (o *AwsIntegrationPolicySetting) SetEnabledResourceGroupTypes(v []AwsResourceGroupType)`

SetEnabledResourceGroupTypes sets EnabledResourceGroupTypes field to given value.


### GetEnabledRegions

`func (o *AwsIntegrationPolicySetting) GetEnabledRegions() []AwsRegion`

GetEnabledRegions returns the EnabledRegions field if non-nil, zero value otherwise.

### GetEnabledRegionsOk

`func (o *AwsIntegrationPolicySetting) GetEnabledRegionsOk() ([]AwsRegion, bool)`

GetEnabledRegionsOk returns a tuple with the EnabledRegions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabledRegions

`func (o *AwsIntegrationPolicySetting) SetEnabledRegions(v []AwsRegion)`

SetEnabledRegions sets EnabledRegions field to given value.


### GetEnabledCloudtrail

`func (o *AwsIntegrationPolicySetting) GetEnabledCloudtrail() bool`

GetEnabledCloudtrail returns the EnabledCloudtrail field if non-nil, zero value otherwise.

### GetEnabledCloudtrailOk

`func (o *AwsIntegrationPolicySetting) GetEnabledCloudtrailOk() (*bool, bool)`

GetEnabledCloudtrailOk returns a tuple with the EnabledCloudtrail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabledCloudtrail

`func (o *AwsIntegrationPolicySetting) SetEnabledCloudtrail(v bool)`

SetEnabledCloudtrail sets EnabledCloudtrail field to given value.


### GetLinks

`func (o *AwsIntegrationPolicySetting) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AwsIntegrationPolicySetting) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AwsIntegrationPolicySetting) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AwsIntegrationPolicySetting) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


