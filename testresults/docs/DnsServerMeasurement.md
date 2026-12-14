# DnsServerMeasurement

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UsedDnsResponse** | Pointer to [**DnsServerResponse**](DnsServerResponse.md) |  | [optional] 
**UnusedDnsResponses** | Pointer to [**[]DnsServerResponse**](DnsServerResponse.md) | Additional DNS responses received while resolving the target. | [optional] 
**UsedHostsFile** | Pointer to **bool** | Indicates whether the hosts file (for example, &#x60;/etc/hosts&#x60;) was used to resolve the target. | [optional] [readonly] 
**ResolvedIp** | Pointer to **string** | IP address resolved for the target, from DNS or the hosts file. | [optional] [readonly] 

## Methods

### NewDnsServerMeasurement

`func NewDnsServerMeasurement() *DnsServerMeasurement`

NewDnsServerMeasurement instantiates a new DnsServerMeasurement object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsServerMeasurementWithDefaults

`func NewDnsServerMeasurementWithDefaults() *DnsServerMeasurement`

NewDnsServerMeasurementWithDefaults instantiates a new DnsServerMeasurement object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsedDnsResponse

`func (o *DnsServerMeasurement) GetUsedDnsResponse() DnsServerResponse`

GetUsedDnsResponse returns the UsedDnsResponse field if non-nil, zero value otherwise.

### GetUsedDnsResponseOk

`func (o *DnsServerMeasurement) GetUsedDnsResponseOk() (*DnsServerResponse, bool)`

GetUsedDnsResponseOk returns a tuple with the UsedDnsResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedDnsResponse

`func (o *DnsServerMeasurement) SetUsedDnsResponse(v DnsServerResponse)`

SetUsedDnsResponse sets UsedDnsResponse field to given value.

### HasUsedDnsResponse

`func (o *DnsServerMeasurement) HasUsedDnsResponse() bool`

HasUsedDnsResponse returns a boolean if a field has been set.


### GetUnusedDnsResponses

`func (o *DnsServerMeasurement) GetUnusedDnsResponses() []DnsServerResponse`

GetUnusedDnsResponses returns the UnusedDnsResponses field if non-nil, zero value otherwise.

### GetUnusedDnsResponsesOk

`func (o *DnsServerMeasurement) GetUnusedDnsResponsesOk() ([]DnsServerResponse, bool)`

GetUnusedDnsResponsesOk returns a tuple with the UnusedDnsResponses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnusedDnsResponses

`func (o *DnsServerMeasurement) SetUnusedDnsResponses(v []DnsServerResponse)`

SetUnusedDnsResponses sets UnusedDnsResponses field to given value.

### HasUnusedDnsResponses

`func (o *DnsServerMeasurement) HasUnusedDnsResponses() bool`

HasUnusedDnsResponses returns a boolean if a field has been set.


### GetUsedHostsFile

`func (o *DnsServerMeasurement) GetUsedHostsFile() bool`

GetUsedHostsFile returns the UsedHostsFile field if non-nil, zero value otherwise.

### GetUsedHostsFileOk

`func (o *DnsServerMeasurement) GetUsedHostsFileOk() (*bool, bool)`

GetUsedHostsFileOk returns a tuple with the UsedHostsFile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsedHostsFile

`func (o *DnsServerMeasurement) SetUsedHostsFile(v bool)`

SetUsedHostsFile sets UsedHostsFile field to given value.

### HasUsedHostsFile

`func (o *DnsServerMeasurement) HasUsedHostsFile() bool`

HasUsedHostsFile returns a boolean if a field has been set.


### GetResolvedIp

`func (o *DnsServerMeasurement) GetResolvedIp() string`

GetResolvedIp returns the ResolvedIp field if non-nil, zero value otherwise.

### GetResolvedIpOk

`func (o *DnsServerMeasurement) GetResolvedIpOk() (*string, bool)`

GetResolvedIpOk returns a tuple with the ResolvedIp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolvedIp

`func (o *DnsServerMeasurement) SetResolvedIp(v string)`

SetResolvedIp sets ResolvedIp field to given value.

### HasResolvedIp

`func (o *DnsServerMeasurement) HasResolvedIp() bool`

HasResolvedIp returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


