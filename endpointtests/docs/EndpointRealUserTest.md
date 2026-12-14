# EndpointRealUserTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ProfileId** | **string** | Unique ID of the monitoring profile. | [readonly] 
**Aid** | **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | 
**Name** | **string** | Monitoring profile name. | [readonly] 
**IncludedDomains** | **[]string** | Domains included in real user monitoring. | 
**ExcludedDomains** | **[]string** | Domains excluded from real user monitoring. | 
**MonitoringSettings** | [**EndpointMonitoringSettings**](EndpointMonitoringSettings.md) |  | 

## Methods

### NewEndpointRealUserTest

`func NewEndpointRealUserTest(profileId string, aid string, name string, includedDomains []string, excludedDomains []string, monitoringSettings EndpointMonitoringSettings) *EndpointRealUserTest`

NewEndpointRealUserTest instantiates a new EndpointRealUserTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointRealUserTestWithDefaults

`func NewEndpointRealUserTestWithDefaults() *EndpointRealUserTest`

NewEndpointRealUserTestWithDefaults instantiates a new EndpointRealUserTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetProfileId

`func (o *EndpointRealUserTest) GetProfileId() string`

GetProfileId returns the ProfileId field if non-nil, zero value otherwise.

### GetProfileIdOk

`func (o *EndpointRealUserTest) GetProfileIdOk() (*string, bool)`

GetProfileIdOk returns a tuple with the ProfileId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfileId

`func (o *EndpointRealUserTest) SetProfileId(v string)`

SetProfileId sets ProfileId field to given value.


### GetAid

`func (o *EndpointRealUserTest) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *EndpointRealUserTest) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *EndpointRealUserTest) SetAid(v string)`

SetAid sets Aid field to given value.


### GetName

`func (o *EndpointRealUserTest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EndpointRealUserTest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EndpointRealUserTest) SetName(v string)`

SetName sets Name field to given value.


### GetIncludedDomains

`func (o *EndpointRealUserTest) GetIncludedDomains() []string`

GetIncludedDomains returns the IncludedDomains field if non-nil, zero value otherwise.

### GetIncludedDomainsOk

`func (o *EndpointRealUserTest) GetIncludedDomainsOk() ([]string, bool)`

GetIncludedDomainsOk returns a tuple with the IncludedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIncludedDomains

`func (o *EndpointRealUserTest) SetIncludedDomains(v []string)`

SetIncludedDomains sets IncludedDomains field to given value.


### GetExcludedDomains

`func (o *EndpointRealUserTest) GetExcludedDomains() []string`

GetExcludedDomains returns the ExcludedDomains field if non-nil, zero value otherwise.

### GetExcludedDomainsOk

`func (o *EndpointRealUserTest) GetExcludedDomainsOk() ([]string, bool)`

GetExcludedDomainsOk returns a tuple with the ExcludedDomains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExcludedDomains

`func (o *EndpointRealUserTest) SetExcludedDomains(v []string)`

SetExcludedDomains sets ExcludedDomains field to given value.


### GetMonitoringSettings

`func (o *EndpointRealUserTest) GetMonitoringSettings() EndpointMonitoringSettings`

GetMonitoringSettings returns the MonitoringSettings field if non-nil, zero value otherwise.

### GetMonitoringSettingsOk

`func (o *EndpointRealUserTest) GetMonitoringSettingsOk() (*EndpointMonitoringSettings, bool)`

GetMonitoringSettingsOk returns a tuple with the MonitoringSettings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoringSettings

`func (o *EndpointRealUserTest) SetMonitoringSettings(v EndpointMonitoringSettings)`

SetMonitoringSettings sets MonitoringSettings field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


