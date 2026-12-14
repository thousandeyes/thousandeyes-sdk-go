# BgpMonitor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CountryId** | Pointer to **string** | Country ID | [optional] [readonly] 
**MonitorId** | Pointer to **string** | BGP monitor ID | [optional] [readonly] 
**IpAddress** | Pointer to **string** | IP address of the BGP monitor | [optional] 
**Network** | Pointer to **string** | Name of the autonomous system in which the monitor is found | [optional] 
**MonitorType** | Pointer to [**MonitorType**](MonitorType.md) |  | [optional] 
**MonitorName** | Pointer to **string** | Display name of the BGP monitor | [optional] 
**Asn** | Pointer to **int64** | Autonomous system number in which the monitor is found. | [optional] 

## Methods

### NewBgpMonitor

`func NewBgpMonitor() *BgpMonitor`

NewBgpMonitor instantiates a new BgpMonitor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpMonitorWithDefaults

`func NewBgpMonitorWithDefaults() *BgpMonitor`

NewBgpMonitorWithDefaults instantiates a new BgpMonitor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCountryId

`func (o *BgpMonitor) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *BgpMonitor) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *BgpMonitor) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *BgpMonitor) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetMonitorId

`func (o *BgpMonitor) GetMonitorId() string`

GetMonitorId returns the MonitorId field if non-nil, zero value otherwise.

### GetMonitorIdOk

`func (o *BgpMonitor) GetMonitorIdOk() (*string, bool)`

GetMonitorIdOk returns a tuple with the MonitorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorId

`func (o *BgpMonitor) SetMonitorId(v string)`

SetMonitorId sets MonitorId field to given value.

### HasMonitorId

`func (o *BgpMonitor) HasMonitorId() bool`

HasMonitorId returns a boolean if a field has been set.


### GetIpAddress

`func (o *BgpMonitor) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *BgpMonitor) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *BgpMonitor) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *BgpMonitor) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetNetwork

`func (o *BgpMonitor) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *BgpMonitor) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *BgpMonitor) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *BgpMonitor) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetMonitorType

`func (o *BgpMonitor) GetMonitorType() MonitorType`

GetMonitorType returns the MonitorType field if non-nil, zero value otherwise.

### GetMonitorTypeOk

`func (o *BgpMonitor) GetMonitorTypeOk() (*MonitorType, bool)`

GetMonitorTypeOk returns a tuple with the MonitorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorType

`func (o *BgpMonitor) SetMonitorType(v MonitorType)`

SetMonitorType sets MonitorType field to given value.

### HasMonitorType

`func (o *BgpMonitor) HasMonitorType() bool`

HasMonitorType returns a boolean if a field has been set.


### GetMonitorName

`func (o *BgpMonitor) GetMonitorName() string`

GetMonitorName returns the MonitorName field if non-nil, zero value otherwise.

### GetMonitorNameOk

`func (o *BgpMonitor) GetMonitorNameOk() (*string, bool)`

GetMonitorNameOk returns a tuple with the MonitorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorName

`func (o *BgpMonitor) SetMonitorName(v string)`

SetMonitorName sets MonitorName field to given value.

### HasMonitorName

`func (o *BgpMonitor) HasMonitorName() bool`

HasMonitorName returns a boolean if a field has been set.


### GetAsn

`func (o *BgpMonitor) GetAsn() int64`

GetAsn returns the Asn field if non-nil, zero value otherwise.

### GetAsnOk

`func (o *BgpMonitor) GetAsnOk() (*int64, bool)`

GetAsnOk returns a tuple with the Asn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsn

`func (o *BgpMonitor) SetAsn(v int64)`

SetAsn sets Asn field to given value.

### HasAsn

`func (o *BgpMonitor) HasAsn() bool`

HasAsn returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


