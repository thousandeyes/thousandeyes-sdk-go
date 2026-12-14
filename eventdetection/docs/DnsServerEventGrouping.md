# DnsServerEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IpAddress** | Pointer to **string** | DNS server IP address (for dns-server events). | [optional] [readonly] 

## Methods

### NewDnsServerEventGrouping

`func NewDnsServerEventGrouping() *DnsServerEventGrouping`

NewDnsServerEventGrouping instantiates a new DnsServerEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsServerEventGroupingWithDefaults

`func NewDnsServerEventGroupingWithDefaults() *DnsServerEventGrouping`

NewDnsServerEventGroupingWithDefaults instantiates a new DnsServerEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddress

`func (o *DnsServerEventGrouping) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *DnsServerEventGrouping) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *DnsServerEventGrouping) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *DnsServerEventGrouping) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


