# TestCustomHeaders

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Root** | Pointer to **map[string]string** | Use these HTTP headers for root server request. | [optional] 
**Domains** | Pointer to **map[string]map[string]string** | Use these HTTP headers for the specified domains. | [optional] 
**All** | Pointer to **map[string]string** | Use these HTTP headers for all domains. | [optional] 

## Methods

### NewTestCustomHeaders

`func NewTestCustomHeaders() *TestCustomHeaders`

NewTestCustomHeaders instantiates a new TestCustomHeaders object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestCustomHeadersWithDefaults

`func NewTestCustomHeadersWithDefaults() *TestCustomHeaders`

NewTestCustomHeadersWithDefaults instantiates a new TestCustomHeaders object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetRoot

`func (o *TestCustomHeaders) GetRoot() map[string]string`

GetRoot returns the Root field if non-nil, zero value otherwise.

### GetRootOk

`func (o *TestCustomHeaders) GetRootOk() (*map[string]string, bool)`

GetRootOk returns a tuple with the Root field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoot

`func (o *TestCustomHeaders) SetRoot(v map[string]string)`

SetRoot sets Root field to given value.

### HasRoot

`func (o *TestCustomHeaders) HasRoot() bool`

HasRoot returns a boolean if a field has been set.


### GetDomains

`func (o *TestCustomHeaders) GetDomains() map[string]map[string]string`

GetDomains returns the Domains field if non-nil, zero value otherwise.

### GetDomainsOk

`func (o *TestCustomHeaders) GetDomainsOk() (*map[string]map[string]string, bool)`

GetDomainsOk returns a tuple with the Domains field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDomains

`func (o *TestCustomHeaders) SetDomains(v map[string]map[string]string)`

SetDomains sets Domains field to given value.

### HasDomains

`func (o *TestCustomHeaders) HasDomains() bool`

HasDomains returns a boolean if a field has been set.


### GetAll

`func (o *TestCustomHeaders) GetAll() map[string]string`

GetAll returns the All field if non-nil, zero value otherwise.

### GetAllOk

`func (o *TestCustomHeaders) GetAllOk() (*map[string]string, bool)`

GetAllOk returns a tuple with the All field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAll

`func (o *TestCustomHeaders) SetAll(v map[string]string)`

SetAll sets All field to given value.

### HasAll

`func (o *TestCustomHeaders) HasAll() bool`

HasAll returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


