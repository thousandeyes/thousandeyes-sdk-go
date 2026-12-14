# NameServerEventGrouping

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ServerName** | Pointer to **string** | Name server hostname (for name-server events). | [optional] [readonly] 

## Methods

### NewNameServerEventGrouping

`func NewNameServerEventGrouping() *NameServerEventGrouping`

NewNameServerEventGrouping instantiates a new NameServerEventGrouping object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewNameServerEventGroupingWithDefaults

`func NewNameServerEventGroupingWithDefaults() *NameServerEventGrouping`

NewNameServerEventGroupingWithDefaults instantiates a new NameServerEventGrouping object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetServerName

`func (o *NameServerEventGrouping) GetServerName() string`

GetServerName returns the ServerName field if non-nil, zero value otherwise.

### GetServerNameOk

`func (o *NameServerEventGrouping) GetServerNameOk() (*string, bool)`

GetServerNameOk returns a tuple with the ServerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerName

`func (o *NameServerEventGrouping) SetServerName(v string)`

SetServerName sets ServerName field to given value.

### HasServerName

`func (o *NameServerEventGrouping) HasServerName() bool`

HasServerName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


