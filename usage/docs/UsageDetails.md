# UsageDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Quota** | Pointer to [**UsageQuota**](UsageQuota.md) |  | [optional] 
**CloudUnitsUsed** | Pointer to **int64** | Number of cloud units consumed thus far in the usage period. | [optional] 
**CloudUnitsProjected** | Pointer to **int64** | Number of cloud units projected in the current usage period, based on units consumed to date and configuration of enabled tests. This value is updated hourly. | [optional] 
**CloudUnitsNextBillingPeriod** | Pointer to **int64** | Number of cloud units projected in the upcoming usage period, based on configuration of enabled tests. This value is updated hourly. | [optional] 
**EnterpriseUnitsUsed** | Pointer to **int64** | Number of enterprise units consumed in the usage period. Returns non-zero value only for organizations with metered billing. | [optional] 
**EnterpriseUnitsProjected** | Pointer to **int64** | Number of enterprise units projected in the current usage period, based on units consumed to date and configuration of enabled tests. This value is updated hourly. Returns non-zero value only for organizations with metered billing. | [optional] 
**EnterpriseUnitsNextBillingPeriod** | Pointer to **int64** | Projected number of enterprise units for the upcoming usage period, based on the configuration of enabled tests. This value is updated hourly and returns a non-zero value only for organizations with metered billing. | [optional] 
**ConnectedDevicesUnitsUsed** | Pointer to **int64** | Number of connected device units consumed in the usage period. | [optional] 
**ConnectedDevicesUnitsProjected** | Pointer to **int64** | Projected number of connected device units for the current usage period. This projection is based on the units consumed to date and the configuration of enabled tests. The value is updated hourly. | [optional] 
**ConnectedDevicesUnitsNextBillingPeriod** | Pointer to **int64** | Projected number of connected device units for the upcoming usage period. This projection is based on the configuration of enabled tests and is updated hourly. | [optional] 
**EndpointAgentsUsed** | Pointer to **int64** | Number of endpoint agents used in the current usage period. This number is calculated by taking the maximum number of agents enabled for any one-hour period in the usage period. Disabled agents are excluded from this calculation. | [optional] 
**EndpointAgentsEssentialsUsed** | Pointer to **int64** | Number of endpoint agents essentials used in the current usage period. This number is calculated by taking the maximum number of agents enabled for any one-hour period in the usage period. Disabled agents are excluded from this calculation. | [optional] 
**EndpointAgentsEmbeddedUsed** | Pointer to **int64** | Number of embedded endpoint agents used in the current usage period. This number is calculated by taking the maximum number of agents enabled for any one-hour period in the usage period. Disabled agents are excluded from this calculation. | [optional] 
**EnterpriseAgentsUsed** | Pointer to **int64** | Number of enterprise agents used in the current usage period. This number is calculated by taking the maximum number of agents enabled for any one-hour period in the usage period. Disabled agents are excluded from this calculation. | [optional] 
**EnterpriseAgentUnits** | Pointer to [**[]EnterpriseAgentUnits**](EnterpriseAgentUnits.md) | A breakdown of enterprise unit consumption for each agent during the current monthly period. Each entry provides data for both the current actual usage and the projected usage. Returns non-zero values for organizations with metered billing. | [optional] 
**Tests** | Pointer to [**[]TestUsage**](TestUsage.md) | A breakdown of unit consumption for each test during the current monthly period. Each entry provides information about both the current actual usage and the projected usage. | [optional] 
**EndpointAgents** | Pointer to [**[]EndpointAgentsUsage**](EndpointAgentsUsage.md) | Endpoint agents used by account group. | [optional] 
**EndpointAgentsEssentials** | Pointer to [**[]EndpointAgentsEssentials**](EndpointAgentsEssentials.md) | Endpoint agents essentials used by account group. | [optional] 
**EndpointAgentsEmbedded** | Pointer to [**[]EndpointAgentsEmbedded**](EndpointAgentsEmbedded.md) | Endpoint agents embedded used by account group. | [optional] 
**EnterpriseAgents** | Pointer to [**[]EnterpriseAgents**](EnterpriseAgents.md) | Enterprise agents used by account group. | [optional] 
**Allocations** | Pointer to [**UnitAllocationSummary**](UnitAllocationSummary.md) |  | [optional] 

## Methods

### NewUsageDetails

`func NewUsageDetails() *UsageDetails`

NewUsageDetails instantiates a new UsageDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUsageDetailsWithDefaults

`func NewUsageDetailsWithDefaults() *UsageDetails`

NewUsageDetailsWithDefaults instantiates a new UsageDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuota

`func (o *UsageDetails) GetQuota() UsageQuota`

GetQuota returns the Quota field if non-nil, zero value otherwise.

### GetQuotaOk

`func (o *UsageDetails) GetQuotaOk() (*UsageQuota, bool)`

GetQuotaOk returns a tuple with the Quota field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuota

`func (o *UsageDetails) SetQuota(v UsageQuota)`

SetQuota sets Quota field to given value.

### HasQuota

`func (o *UsageDetails) HasQuota() bool`

HasQuota returns a boolean if a field has been set.


### GetCloudUnitsUsed

`func (o *UsageDetails) GetCloudUnitsUsed() int64`

GetCloudUnitsUsed returns the CloudUnitsUsed field if non-nil, zero value otherwise.

### GetCloudUnitsUsedOk

`func (o *UsageDetails) GetCloudUnitsUsedOk() (*int64, bool)`

GetCloudUnitsUsedOk returns a tuple with the CloudUnitsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudUnitsUsed

`func (o *UsageDetails) SetCloudUnitsUsed(v int64)`

SetCloudUnitsUsed sets CloudUnitsUsed field to given value.

### HasCloudUnitsUsed

`func (o *UsageDetails) HasCloudUnitsUsed() bool`

HasCloudUnitsUsed returns a boolean if a field has been set.


### GetCloudUnitsProjected

`func (o *UsageDetails) GetCloudUnitsProjected() int64`

GetCloudUnitsProjected returns the CloudUnitsProjected field if non-nil, zero value otherwise.

### GetCloudUnitsProjectedOk

`func (o *UsageDetails) GetCloudUnitsProjectedOk() (*int64, bool)`

GetCloudUnitsProjectedOk returns a tuple with the CloudUnitsProjected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudUnitsProjected

`func (o *UsageDetails) SetCloudUnitsProjected(v int64)`

SetCloudUnitsProjected sets CloudUnitsProjected field to given value.

### HasCloudUnitsProjected

`func (o *UsageDetails) HasCloudUnitsProjected() bool`

HasCloudUnitsProjected returns a boolean if a field has been set.


### GetCloudUnitsNextBillingPeriod

`func (o *UsageDetails) GetCloudUnitsNextBillingPeriod() int64`

GetCloudUnitsNextBillingPeriod returns the CloudUnitsNextBillingPeriod field if non-nil, zero value otherwise.

### GetCloudUnitsNextBillingPeriodOk

`func (o *UsageDetails) GetCloudUnitsNextBillingPeriodOk() (*int64, bool)`

GetCloudUnitsNextBillingPeriodOk returns a tuple with the CloudUnitsNextBillingPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCloudUnitsNextBillingPeriod

`func (o *UsageDetails) SetCloudUnitsNextBillingPeriod(v int64)`

SetCloudUnitsNextBillingPeriod sets CloudUnitsNextBillingPeriod field to given value.

### HasCloudUnitsNextBillingPeriod

`func (o *UsageDetails) HasCloudUnitsNextBillingPeriod() bool`

HasCloudUnitsNextBillingPeriod returns a boolean if a field has been set.


### GetEnterpriseUnitsUsed

`func (o *UsageDetails) GetEnterpriseUnitsUsed() int64`

GetEnterpriseUnitsUsed returns the EnterpriseUnitsUsed field if non-nil, zero value otherwise.

### GetEnterpriseUnitsUsedOk

`func (o *UsageDetails) GetEnterpriseUnitsUsedOk() (*int64, bool)`

GetEnterpriseUnitsUsedOk returns a tuple with the EnterpriseUnitsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseUnitsUsed

`func (o *UsageDetails) SetEnterpriseUnitsUsed(v int64)`

SetEnterpriseUnitsUsed sets EnterpriseUnitsUsed field to given value.

### HasEnterpriseUnitsUsed

`func (o *UsageDetails) HasEnterpriseUnitsUsed() bool`

HasEnterpriseUnitsUsed returns a boolean if a field has been set.


### GetEnterpriseUnitsProjected

`func (o *UsageDetails) GetEnterpriseUnitsProjected() int64`

GetEnterpriseUnitsProjected returns the EnterpriseUnitsProjected field if non-nil, zero value otherwise.

### GetEnterpriseUnitsProjectedOk

`func (o *UsageDetails) GetEnterpriseUnitsProjectedOk() (*int64, bool)`

GetEnterpriseUnitsProjectedOk returns a tuple with the EnterpriseUnitsProjected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseUnitsProjected

`func (o *UsageDetails) SetEnterpriseUnitsProjected(v int64)`

SetEnterpriseUnitsProjected sets EnterpriseUnitsProjected field to given value.

### HasEnterpriseUnitsProjected

`func (o *UsageDetails) HasEnterpriseUnitsProjected() bool`

HasEnterpriseUnitsProjected returns a boolean if a field has been set.


### GetEnterpriseUnitsNextBillingPeriod

`func (o *UsageDetails) GetEnterpriseUnitsNextBillingPeriod() int64`

GetEnterpriseUnitsNextBillingPeriod returns the EnterpriseUnitsNextBillingPeriod field if non-nil, zero value otherwise.

### GetEnterpriseUnitsNextBillingPeriodOk

`func (o *UsageDetails) GetEnterpriseUnitsNextBillingPeriodOk() (*int64, bool)`

GetEnterpriseUnitsNextBillingPeriodOk returns a tuple with the EnterpriseUnitsNextBillingPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseUnitsNextBillingPeriod

`func (o *UsageDetails) SetEnterpriseUnitsNextBillingPeriod(v int64)`

SetEnterpriseUnitsNextBillingPeriod sets EnterpriseUnitsNextBillingPeriod field to given value.

### HasEnterpriseUnitsNextBillingPeriod

`func (o *UsageDetails) HasEnterpriseUnitsNextBillingPeriod() bool`

HasEnterpriseUnitsNextBillingPeriod returns a boolean if a field has been set.


### GetConnectedDevicesUnitsUsed

`func (o *UsageDetails) GetConnectedDevicesUnitsUsed() int64`

GetConnectedDevicesUnitsUsed returns the ConnectedDevicesUnitsUsed field if non-nil, zero value otherwise.

### GetConnectedDevicesUnitsUsedOk

`func (o *UsageDetails) GetConnectedDevicesUnitsUsedOk() (*int64, bool)`

GetConnectedDevicesUnitsUsedOk returns a tuple with the ConnectedDevicesUnitsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectedDevicesUnitsUsed

`func (o *UsageDetails) SetConnectedDevicesUnitsUsed(v int64)`

SetConnectedDevicesUnitsUsed sets ConnectedDevicesUnitsUsed field to given value.

### HasConnectedDevicesUnitsUsed

`func (o *UsageDetails) HasConnectedDevicesUnitsUsed() bool`

HasConnectedDevicesUnitsUsed returns a boolean if a field has been set.


### GetConnectedDevicesUnitsProjected

`func (o *UsageDetails) GetConnectedDevicesUnitsProjected() int64`

GetConnectedDevicesUnitsProjected returns the ConnectedDevicesUnitsProjected field if non-nil, zero value otherwise.

### GetConnectedDevicesUnitsProjectedOk

`func (o *UsageDetails) GetConnectedDevicesUnitsProjectedOk() (*int64, bool)`

GetConnectedDevicesUnitsProjectedOk returns a tuple with the ConnectedDevicesUnitsProjected field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectedDevicesUnitsProjected

`func (o *UsageDetails) SetConnectedDevicesUnitsProjected(v int64)`

SetConnectedDevicesUnitsProjected sets ConnectedDevicesUnitsProjected field to given value.

### HasConnectedDevicesUnitsProjected

`func (o *UsageDetails) HasConnectedDevicesUnitsProjected() bool`

HasConnectedDevicesUnitsProjected returns a boolean if a field has been set.


### GetConnectedDevicesUnitsNextBillingPeriod

`func (o *UsageDetails) GetConnectedDevicesUnitsNextBillingPeriod() int64`

GetConnectedDevicesUnitsNextBillingPeriod returns the ConnectedDevicesUnitsNextBillingPeriod field if non-nil, zero value otherwise.

### GetConnectedDevicesUnitsNextBillingPeriodOk

`func (o *UsageDetails) GetConnectedDevicesUnitsNextBillingPeriodOk() (*int64, bool)`

GetConnectedDevicesUnitsNextBillingPeriodOk returns a tuple with the ConnectedDevicesUnitsNextBillingPeriod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectedDevicesUnitsNextBillingPeriod

`func (o *UsageDetails) SetConnectedDevicesUnitsNextBillingPeriod(v int64)`

SetConnectedDevicesUnitsNextBillingPeriod sets ConnectedDevicesUnitsNextBillingPeriod field to given value.

### HasConnectedDevicesUnitsNextBillingPeriod

`func (o *UsageDetails) HasConnectedDevicesUnitsNextBillingPeriod() bool`

HasConnectedDevicesUnitsNextBillingPeriod returns a boolean if a field has been set.


### GetEndpointAgentsUsed

`func (o *UsageDetails) GetEndpointAgentsUsed() int64`

GetEndpointAgentsUsed returns the EndpointAgentsUsed field if non-nil, zero value otherwise.

### GetEndpointAgentsUsedOk

`func (o *UsageDetails) GetEndpointAgentsUsedOk() (*int64, bool)`

GetEndpointAgentsUsedOk returns a tuple with the EndpointAgentsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsUsed

`func (o *UsageDetails) SetEndpointAgentsUsed(v int64)`

SetEndpointAgentsUsed sets EndpointAgentsUsed field to given value.

### HasEndpointAgentsUsed

`func (o *UsageDetails) HasEndpointAgentsUsed() bool`

HasEndpointAgentsUsed returns a boolean if a field has been set.


### GetEndpointAgentsEssentialsUsed

`func (o *UsageDetails) GetEndpointAgentsEssentialsUsed() int64`

GetEndpointAgentsEssentialsUsed returns the EndpointAgentsEssentialsUsed field if non-nil, zero value otherwise.

### GetEndpointAgentsEssentialsUsedOk

`func (o *UsageDetails) GetEndpointAgentsEssentialsUsedOk() (*int64, bool)`

GetEndpointAgentsEssentialsUsedOk returns a tuple with the EndpointAgentsEssentialsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEssentialsUsed

`func (o *UsageDetails) SetEndpointAgentsEssentialsUsed(v int64)`

SetEndpointAgentsEssentialsUsed sets EndpointAgentsEssentialsUsed field to given value.

### HasEndpointAgentsEssentialsUsed

`func (o *UsageDetails) HasEndpointAgentsEssentialsUsed() bool`

HasEndpointAgentsEssentialsUsed returns a boolean if a field has been set.


### GetEndpointAgentsEmbeddedUsed

`func (o *UsageDetails) GetEndpointAgentsEmbeddedUsed() int64`

GetEndpointAgentsEmbeddedUsed returns the EndpointAgentsEmbeddedUsed field if non-nil, zero value otherwise.

### GetEndpointAgentsEmbeddedUsedOk

`func (o *UsageDetails) GetEndpointAgentsEmbeddedUsedOk() (*int64, bool)`

GetEndpointAgentsEmbeddedUsedOk returns a tuple with the EndpointAgentsEmbeddedUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEmbeddedUsed

`func (o *UsageDetails) SetEndpointAgentsEmbeddedUsed(v int64)`

SetEndpointAgentsEmbeddedUsed sets EndpointAgentsEmbeddedUsed field to given value.

### HasEndpointAgentsEmbeddedUsed

`func (o *UsageDetails) HasEndpointAgentsEmbeddedUsed() bool`

HasEndpointAgentsEmbeddedUsed returns a boolean if a field has been set.


### GetEnterpriseAgentsUsed

`func (o *UsageDetails) GetEnterpriseAgentsUsed() int64`

GetEnterpriseAgentsUsed returns the EnterpriseAgentsUsed field if non-nil, zero value otherwise.

### GetEnterpriseAgentsUsedOk

`func (o *UsageDetails) GetEnterpriseAgentsUsedOk() (*int64, bool)`

GetEnterpriseAgentsUsedOk returns a tuple with the EnterpriseAgentsUsed field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseAgentsUsed

`func (o *UsageDetails) SetEnterpriseAgentsUsed(v int64)`

SetEnterpriseAgentsUsed sets EnterpriseAgentsUsed field to given value.

### HasEnterpriseAgentsUsed

`func (o *UsageDetails) HasEnterpriseAgentsUsed() bool`

HasEnterpriseAgentsUsed returns a boolean if a field has been set.


### GetEnterpriseAgentUnits

`func (o *UsageDetails) GetEnterpriseAgentUnits() []EnterpriseAgentUnits`

GetEnterpriseAgentUnits returns the EnterpriseAgentUnits field if non-nil, zero value otherwise.

### GetEnterpriseAgentUnitsOk

`func (o *UsageDetails) GetEnterpriseAgentUnitsOk() ([]EnterpriseAgentUnits, bool)`

GetEnterpriseAgentUnitsOk returns a tuple with the EnterpriseAgentUnits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseAgentUnits

`func (o *UsageDetails) SetEnterpriseAgentUnits(v []EnterpriseAgentUnits)`

SetEnterpriseAgentUnits sets EnterpriseAgentUnits field to given value.

### HasEnterpriseAgentUnits

`func (o *UsageDetails) HasEnterpriseAgentUnits() bool`

HasEnterpriseAgentUnits returns a boolean if a field has been set.


### GetTests

`func (o *UsageDetails) GetTests() []TestUsage`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *UsageDetails) GetTestsOk() ([]TestUsage, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *UsageDetails) SetTests(v []TestUsage)`

SetTests sets Tests field to given value.

### HasTests

`func (o *UsageDetails) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetEndpointAgents

`func (o *UsageDetails) GetEndpointAgents() []EndpointAgentsUsage`

GetEndpointAgents returns the EndpointAgents field if non-nil, zero value otherwise.

### GetEndpointAgentsOk

`func (o *UsageDetails) GetEndpointAgentsOk() ([]EndpointAgentsUsage, bool)`

GetEndpointAgentsOk returns a tuple with the EndpointAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgents

`func (o *UsageDetails) SetEndpointAgents(v []EndpointAgentsUsage)`

SetEndpointAgents sets EndpointAgents field to given value.

### HasEndpointAgents

`func (o *UsageDetails) HasEndpointAgents() bool`

HasEndpointAgents returns a boolean if a field has been set.


### GetEndpointAgentsEssentials

`func (o *UsageDetails) GetEndpointAgentsEssentials() []EndpointAgentsEssentials`

GetEndpointAgentsEssentials returns the EndpointAgentsEssentials field if non-nil, zero value otherwise.

### GetEndpointAgentsEssentialsOk

`func (o *UsageDetails) GetEndpointAgentsEssentialsOk() ([]EndpointAgentsEssentials, bool)`

GetEndpointAgentsEssentialsOk returns a tuple with the EndpointAgentsEssentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEssentials

`func (o *UsageDetails) SetEndpointAgentsEssentials(v []EndpointAgentsEssentials)`

SetEndpointAgentsEssentials sets EndpointAgentsEssentials field to given value.

### HasEndpointAgentsEssentials

`func (o *UsageDetails) HasEndpointAgentsEssentials() bool`

HasEndpointAgentsEssentials returns a boolean if a field has been set.


### GetEndpointAgentsEmbedded

`func (o *UsageDetails) GetEndpointAgentsEmbedded() []EndpointAgentsEmbedded`

GetEndpointAgentsEmbedded returns the EndpointAgentsEmbedded field if non-nil, zero value otherwise.

### GetEndpointAgentsEmbeddedOk

`func (o *UsageDetails) GetEndpointAgentsEmbeddedOk() ([]EndpointAgentsEmbedded, bool)`

GetEndpointAgentsEmbeddedOk returns a tuple with the EndpointAgentsEmbedded field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndpointAgentsEmbedded

`func (o *UsageDetails) SetEndpointAgentsEmbedded(v []EndpointAgentsEmbedded)`

SetEndpointAgentsEmbedded sets EndpointAgentsEmbedded field to given value.

### HasEndpointAgentsEmbedded

`func (o *UsageDetails) HasEndpointAgentsEmbedded() bool`

HasEndpointAgentsEmbedded returns a boolean if a field has been set.


### GetEnterpriseAgents

`func (o *UsageDetails) GetEnterpriseAgents() []EnterpriseAgents`

GetEnterpriseAgents returns the EnterpriseAgents field if non-nil, zero value otherwise.

### GetEnterpriseAgentsOk

`func (o *UsageDetails) GetEnterpriseAgentsOk() ([]EnterpriseAgents, bool)`

GetEnterpriseAgentsOk returns a tuple with the EnterpriseAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnterpriseAgents

`func (o *UsageDetails) SetEnterpriseAgents(v []EnterpriseAgents)`

SetEnterpriseAgents sets EnterpriseAgents field to given value.

### HasEnterpriseAgents

`func (o *UsageDetails) HasEnterpriseAgents() bool`

HasEnterpriseAgents returns a boolean if a field has been set.


### GetAllocations

`func (o *UsageDetails) GetAllocations() UnitAllocationSummary`

GetAllocations returns the Allocations field if non-nil, zero value otherwise.

### GetAllocationsOk

`func (o *UsageDetails) GetAllocationsOk() (*UnitAllocationSummary, bool)`

GetAllocationsOk returns a tuple with the Allocations field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllocations

`func (o *UsageDetails) SetAllocations(v UnitAllocationSummary)`

SetAllocations sets Allocations field to given value.

### HasAllocations

`func (o *UsageDetails) HasAllocations() bool`

HasAllocations returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


