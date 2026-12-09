# TestDnsServer

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServerId** | Pointer to **string** | Unique identifier of the DNS server. | [optional] 
**ServerName** | Pointer to **string** | Fully qualified domain name (FQDN) of DNS server. | [optional] 

## Methods

### NewTestDnsServer

`func NewTestDnsServer() *TestDnsServer`

NewTestDnsServer instantiates a new TestDnsServer object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestDnsServerWithDefaults

`func NewTestDnsServerWithDefaults() *TestDnsServer`

NewTestDnsServerWithDefaults instantiates a new TestDnsServer object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServerId

`func (o *TestDnsServer) GetServerId() string`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *TestDnsServer) GetServerIdOk() (*string, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *TestDnsServer) SetServerId(v string)`

SetServerId sets ServerId field to given value.

### HasServerId

`func (o *TestDnsServer) HasServerId() bool`

HasServerId returns a boolean if a field has been set.


### GetServerName

`func (o *TestDnsServer) GetServerName() string`

GetServerName returns the ServerName field if non-nil, zero value otherwise.

### GetServerNameOk

`func (o *TestDnsServer) GetServerNameOk() (*string, bool)`

GetServerNameOk returns a tuple with the ServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerName

`func (o *TestDnsServer) SetServerName(v string)`

SetServerName sets ServerName field to given value.

### HasServerName

`func (o *TestDnsServer) HasServerName() bool`

HasServerName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


