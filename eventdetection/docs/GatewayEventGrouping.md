# GatewayEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IpAddress** | Pointer to **string** | Gateway IP address (for gateway events). | [optional] [readonly] 
**MacAddress** | Pointer to **string** | Gateway MAC address (for gateway events). | [optional] [readonly] 

## Methods

### NewGatewayEventGrouping

`func NewGatewayEventGrouping() *GatewayEventGrouping`

NewGatewayEventGrouping instantiates a new GatewayEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGatewayEventGroupingWithDefaults

`func NewGatewayEventGroupingWithDefaults() *GatewayEventGrouping`

NewGatewayEventGroupingWithDefaults instantiates a new GatewayEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIpAddress

`func (o *GatewayEventGrouping) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *GatewayEventGrouping) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *GatewayEventGrouping) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *GatewayEventGrouping) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.


### GetMacAddress

`func (o *GatewayEventGrouping) GetMacAddress() string`

GetMacAddress returns the MacAddress field if non-nil, zero value otherwise.

### GetMacAddressOk

`func (o *GatewayEventGrouping) GetMacAddressOk() (*string, bool)`

GetMacAddressOk returns a tuple with the MacAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMacAddress

`func (o *GatewayEventGrouping) SetMacAddress(v string)`

SetMacAddress sets MacAddress field to given value.

### HasMacAddress

`func (o *GatewayEventGrouping) HasMacAddress() bool`

HasMacAddress returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


