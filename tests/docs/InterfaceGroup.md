# InterfaceGroup

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | Account Group Id | [optional] [readonly] 
**GroupId** | Pointer to **string** | Group ID | [optional] [readonly] 
**GroupName** | Pointer to **string** | Name of the path visualization interface group | [optional] 
**IpAddresses** | Pointer to **[]string** | Array of IP addresses associated with the interface group | [optional] 
**RdnsRegexes** | Pointer to **[]string** | Array of RDNS Regexes associated with the interface group | [optional] [readonly] 

## Methods

### NewInterfaceGroup

`func NewInterfaceGroup() *InterfaceGroup`

NewInterfaceGroup instantiates a new InterfaceGroup object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewInterfaceGroupWithDefaults

`func NewInterfaceGroupWithDefaults() *InterfaceGroup`

NewInterfaceGroupWithDefaults instantiates a new InterfaceGroup object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *InterfaceGroup) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *InterfaceGroup) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *InterfaceGroup) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *InterfaceGroup) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetGroupId

`func (o *InterfaceGroup) GetGroupId() string`

GetGroupId returns the GroupId field if non-nil, zero value otherwise.

### GetGroupIdOk

`func (o *InterfaceGroup) GetGroupIdOk() (*string, bool)`

GetGroupIdOk returns a tuple with the GroupId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupId

`func (o *InterfaceGroup) SetGroupId(v string)`

SetGroupId sets GroupId field to given value.

### HasGroupId

`func (o *InterfaceGroup) HasGroupId() bool`

HasGroupId returns a boolean if a field has been set.


### GetGroupName

`func (o *InterfaceGroup) GetGroupName() string`

GetGroupName returns the GroupName field if non-nil, zero value otherwise.

### GetGroupNameOk

`func (o *InterfaceGroup) GetGroupNameOk() (*string, bool)`

GetGroupNameOk returns a tuple with the GroupName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroupName

`func (o *InterfaceGroup) SetGroupName(v string)`

SetGroupName sets GroupName field to given value.

### HasGroupName

`func (o *InterfaceGroup) HasGroupName() bool`

HasGroupName returns a boolean if a field has been set.


### GetIpAddresses

`func (o *InterfaceGroup) GetIpAddresses() []string`

GetIpAddresses returns the IpAddresses field if non-nil, zero value otherwise.

### GetIpAddressesOk

`func (o *InterfaceGroup) GetIpAddressesOk() ([]string, bool)`

GetIpAddressesOk returns a tuple with the IpAddresses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddresses

`func (o *InterfaceGroup) SetIpAddresses(v []string)`

SetIpAddresses sets IpAddresses field to given value.

### HasIpAddresses

`func (o *InterfaceGroup) HasIpAddresses() bool`

HasIpAddresses returns a boolean if a field has been set.


### GetRdnsRegexes

`func (o *InterfaceGroup) GetRdnsRegexes() []string`

GetRdnsRegexes returns the RdnsRegexes field if non-nil, zero value otherwise.

### GetRdnsRegexesOk

`func (o *InterfaceGroup) GetRdnsRegexesOk() ([]string, bool)`

GetRdnsRegexesOk returns a tuple with the RdnsRegexes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRdnsRegexes

`func (o *InterfaceGroup) SetRdnsRegexes(v []string)`

SetRdnsRegexes sets RdnsRegexes field to given value.

### HasRdnsRegexes

`func (o *InterfaceGroup) HasRdnsRegexes() bool`

HasRdnsRegexes returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


