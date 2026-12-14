# UsageQuota

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MonthStart** | Pointer to **time.Time** | Beginning of usage period in UTC (ISO date-time format). | [optional] 
**MonthEnd** | Pointer to **time.Time** | End of usage period in UTC (ISO date-time format).. | [optional] 
**CloudUnitsIncluded** | Pointer to **int64** | Monthly number of cloud units allocated, as part of the contract. | [optional] 
**DeviceAgentsIncluded** | Pointer to **int64** | Number of device agents (connected devices product) allocated monthly, as specified in the contract. | [optional] 
**EndpointAgentsIncluded** | Pointer to **int64** | Monthly number of endpoint agents allocated, as part of the contract. | [optional] 
**EndpointAgentsEssentialsIncluded** | Pointer to **int64** | Monthly number of endpoint agents essentials allocated, as part of the contract. | [optional] 
**EndpointAgentsEmbeddedIncluded** | Pointer to **int64** | Number of embedded endpoint agents allocated monthly, as specified in the contract. | [optional] 
**EnterpriseAgentsIncluded** | Pointer to **int64** | Monthly number of enterprise agents allocated, as part of the contract. Returns non-zero value only for organizations with legacy billing. | [optional] 

## Methods

### NewUsageQuota

`func NewUsageQuota() *UsageQuota`

NewUsageQuota instantiates a new UsageQuota object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageQuotaWithDefaults

`func NewUsageQuotaWithDefaults() *UsageQuota`

NewUsageQuotaWithDefaults instantiates a new UsageQuota object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMonthStart

`func (o *UsageQuota) GetMonthStart() time.Time`

GetMonthStart returns the MonthStart field if non-nil, zero value otherwise.

### GetMonthStartOk

`func (o *UsageQuota) GetMonthStartOk() (*time.Time, bool)`

GetMonthStartOk returns a tuple with the MonthStart field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthStart

`func (o *UsageQuota) SetMonthStart(v time.Time)`

SetMonthStart sets MonthStart field to given value.

### HasMonthStart

`func (o *UsageQuota) HasMonthStart() bool`

HasMonthStart returns a boolean if a field has been set.


### GetMonthEnd

`func (o *UsageQuota) GetMonthEnd() time.Time`

GetMonthEnd returns the MonthEnd field if non-nil, zero value otherwise.

### GetMonthEndOk

`func (o *UsageQuota) GetMonthEndOk() (*time.Time, bool)`

GetMonthEndOk returns a tuple with the MonthEnd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonthEnd

`func (o *UsageQuota) SetMonthEnd(v time.Time)`

SetMonthEnd sets MonthEnd field to given value.

### HasMonthEnd

`func (o *UsageQuota) HasMonthEnd() bool`

HasMonthEnd returns a boolean if a field has been set.


### GetCloudUnitsIncluded

`func (o *UsageQuota) GetCloudUnitsIncluded() int64`

GetCloudUnitsIncluded returns the CloudUnitsIncluded field if non-nil, zero value otherwise.

### GetCloudUnitsIncludedOk

`func (o *UsageQuota) GetCloudUnitsIncludedOk() (*int64, bool)`

GetCloudUnitsIncludedOk returns a tuple with the CloudUnitsIncluded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudUnitsIncluded

`func (o *UsageQuota) SetCloudUnitsIncluded(v int64)`

SetCloudUnitsIncluded sets CloudUnitsIncluded field to given value.

### HasCloudUnitsIncluded

`func (o *UsageQuota) HasCloudUnitsIncluded() bool`

HasCloudUnitsIncluded returns a boolean if a field has been set.


### GetDeviceAgentsIncluded

`func (o *UsageQuota) GetDeviceAgentsIncluded() int64`

GetDeviceAgentsIncluded returns the DeviceAgentsIncluded field if non-nil, zero value otherwise.

### GetDeviceAgentsIncludedOk

`func (o *UsageQuota) GetDeviceAgentsIncludedOk() (*int64, bool)`

GetDeviceAgentsIncludedOk returns a tuple with the DeviceAgentsIncluded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDeviceAgentsIncluded

`func (o *UsageQuota) SetDeviceAgentsIncluded(v int64)`

SetDeviceAgentsIncluded sets DeviceAgentsIncluded field to given value.

### HasDeviceAgentsIncluded

`func (o *UsageQuota) HasDeviceAgentsIncluded() bool`

HasDeviceAgentsIncluded returns a boolean if a field has been set.


### GetEndpointAgentsIncluded

`func (o *UsageQuota) GetEndpointAgentsIncluded() int64`

GetEndpointAgentsIncluded returns the EndpointAgentsIncluded field if non-nil, zero value otherwise.

### GetEndpointAgentsIncludedOk

`func (o *UsageQuota) GetEndpointAgentsIncludedOk() (*int64, bool)`

GetEndpointAgentsIncludedOk returns a tuple with the EndpointAgentsIncluded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsIncluded

`func (o *UsageQuota) SetEndpointAgentsIncluded(v int64)`

SetEndpointAgentsIncluded sets EndpointAgentsIncluded field to given value.

### HasEndpointAgentsIncluded

`func (o *UsageQuota) HasEndpointAgentsIncluded() bool`

HasEndpointAgentsIncluded returns a boolean if a field has been set.


### GetEndpointAgentsEssentialsIncluded

`func (o *UsageQuota) GetEndpointAgentsEssentialsIncluded() int64`

GetEndpointAgentsEssentialsIncluded returns the EndpointAgentsEssentialsIncluded field if non-nil, zero value otherwise.

### GetEndpointAgentsEssentialsIncludedOk

`func (o *UsageQuota) GetEndpointAgentsEssentialsIncludedOk() (*int64, bool)`

GetEndpointAgentsEssentialsIncludedOk returns a tuple with the EndpointAgentsEssentialsIncluded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEssentialsIncluded

`func (o *UsageQuota) SetEndpointAgentsEssentialsIncluded(v int64)`

SetEndpointAgentsEssentialsIncluded sets EndpointAgentsEssentialsIncluded field to given value.

### HasEndpointAgentsEssentialsIncluded

`func (o *UsageQuota) HasEndpointAgentsEssentialsIncluded() bool`

HasEndpointAgentsEssentialsIncluded returns a boolean if a field has been set.


### GetEndpointAgentsEmbeddedIncluded

`func (o *UsageQuota) GetEndpointAgentsEmbeddedIncluded() int64`

GetEndpointAgentsEmbeddedIncluded returns the EndpointAgentsEmbeddedIncluded field if non-nil, zero value otherwise.

### GetEndpointAgentsEmbeddedIncludedOk

`func (o *UsageQuota) GetEndpointAgentsEmbeddedIncludedOk() (*int64, bool)`

GetEndpointAgentsEmbeddedIncludedOk returns a tuple with the EndpointAgentsEmbeddedIncluded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEmbeddedIncluded

`func (o *UsageQuota) SetEndpointAgentsEmbeddedIncluded(v int64)`

SetEndpointAgentsEmbeddedIncluded sets EndpointAgentsEmbeddedIncluded field to given value.

### HasEndpointAgentsEmbeddedIncluded

`func (o *UsageQuota) HasEndpointAgentsEmbeddedIncluded() bool`

HasEndpointAgentsEmbeddedIncluded returns a boolean if a field has been set.


### GetEnterpriseAgentsIncluded

`func (o *UsageQuota) GetEnterpriseAgentsIncluded() int64`

GetEnterpriseAgentsIncluded returns the EnterpriseAgentsIncluded field if non-nil, zero value otherwise.

### GetEnterpriseAgentsIncludedOk

`func (o *UsageQuota) GetEnterpriseAgentsIncludedOk() (*int64, bool)`

GetEnterpriseAgentsIncludedOk returns a tuple with the EnterpriseAgentsIncluded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseAgentsIncluded

`func (o *UsageQuota) SetEnterpriseAgentsIncluded(v int64)`

SetEnterpriseAgentsIncluded sets EnterpriseAgentsIncluded field to given value.

### HasEnterpriseAgentsIncluded

`func (o *UsageQuota) HasEnterpriseAgentsIncluded() bool`

HasEnterpriseAgentsIncluded returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


