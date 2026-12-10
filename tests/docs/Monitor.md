# Monitor

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CountryId** | Pointer to **string** | Country ID | [optional] [readonly] 
**MonitorId** | Pointer to **string** | BGP monitor ID | [optional] [readonly] 
**IpAddress** | Pointer to **string** | IP address of the BGP monitor | [optional] 
**Network** | Pointer to **string** | Name of the autonomous system in which the monitor is found | [optional] 
**MonitorType** | Pointer to [**MonitorType**](MonitorType.md) |  | [optional] 
**MonitorName** | Pointer to **string** | Display name of the BGP monitor | [optional] 

## Methods

### NewMonitor

`func NewMonitor() *Monitor`

NewMonitor instantiates a new Monitor object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMonitorWithDefaults

`func NewMonitorWithDefaults() *Monitor`

NewMonitorWithDefaults instantiates a new Monitor object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCountryId

`func (o *Monitor) GetCountryId() string`

GetCountryId returns the CountryId field if non-nil, zero value otherwise.

### GetCountryIdOk

`func (o *Monitor) GetCountryIdOk() (*string, bool)`

GetCountryIdOk returns a tuple with the CountryId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCountryId

`func (o *Monitor) SetCountryId(v string)`

SetCountryId sets CountryId field to given value.

### HasCountryId

`func (o *Monitor) HasCountryId() bool`

HasCountryId returns a boolean if a field has been set.


### GetMonitorId

`func (o *Monitor) GetMonitorId() string`

GetMonitorId returns the MonitorId field if non-nil, zero value otherwise.

### GetMonitorIdOk

`func (o *Monitor) GetMonitorIdOk() (*string, bool)`

GetMonitorIdOk returns a tuple with the MonitorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorId

`func (o *Monitor) SetMonitorId(v string)`

SetMonitorId sets MonitorId field to given value.

### HasMonitorId

`func (o *Monitor) HasMonitorId() bool`

HasMonitorId returns a boolean if a field has been set.


### GetIpAddress

`func (o *Monitor) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *Monitor) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *Monitor) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *Monitor) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetNetwork

`func (o *Monitor) GetNetwork() string`

GetNetwork returns the Network field if non-nil, zero value otherwise.

### GetNetworkOk

`func (o *Monitor) GetNetworkOk() (*string, bool)`

GetNetworkOk returns a tuple with the Network field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNetwork

`func (o *Monitor) SetNetwork(v string)`

SetNetwork sets Network field to given value.

### HasNetwork

`func (o *Monitor) HasNetwork() bool`

HasNetwork returns a boolean if a field has been set.


### GetMonitorType

`func (o *Monitor) GetMonitorType() MonitorType`

GetMonitorType returns the MonitorType field if non-nil, zero value otherwise.

### GetMonitorTypeOk

`func (o *Monitor) GetMonitorTypeOk() (*MonitorType, bool)`

GetMonitorTypeOk returns a tuple with the MonitorType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorType

`func (o *Monitor) SetMonitorType(v MonitorType)`

SetMonitorType sets MonitorType field to given value.

### HasMonitorType

`func (o *Monitor) HasMonitorType() bool`

HasMonitorType returns a boolean if a field has been set.


### GetMonitorName

`func (o *Monitor) GetMonitorName() string`

GetMonitorName returns the MonitorName field if non-nil, zero value otherwise.

### GetMonitorNameOk

`func (o *Monitor) GetMonitorNameOk() (*string, bool)`

GetMonitorNameOk returns a tuple with the MonitorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorName

`func (o *Monitor) SetMonitorName(v string)`

SetMonitorName sets MonitorName field to given value.

### HasMonitorName

`func (o *Monitor) HasMonitorName() bool`

HasMonitorName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


