# UserAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Browser** | Pointer to **string** | The name of the web browser. | [optional] 
**Os** | Pointer to **string** | The operating system for the user-agent HTTP header. | [optional] 
**Value** | Pointer to **string** | The text of the user-agent header. | [optional] 

## Methods

### NewUserAgent

`func NewUserAgent() *UserAgent`

NewUserAgent instantiates a new UserAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUserAgentWithDefaults

`func NewUserAgentWithDefaults() *UserAgent`

NewUserAgentWithDefaults instantiates a new UserAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBrowser

`func (o *UserAgent) GetBrowser() string`

GetBrowser returns the Browser field if non-nil, zero value otherwise.

### GetBrowserOk

`func (o *UserAgent) GetBrowserOk() (*string, bool)`

GetBrowserOk returns a tuple with the Browser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowser

`func (o *UserAgent) SetBrowser(v string)`

SetBrowser sets Browser field to given value.

### HasBrowser

`func (o *UserAgent) HasBrowser() bool`

HasBrowser returns a boolean if a field has been set.


### GetOs

`func (o *UserAgent) GetOs() string`

GetOs returns the Os field if non-nil, zero value otherwise.

### GetOsOk

`func (o *UserAgent) GetOsOk() (*string, bool)`

GetOsOk returns a tuple with the Os field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOs

`func (o *UserAgent) SetOs(v string)`

SetOs sets Os field to given value.

### HasOs

`func (o *UserAgent) HasOs() bool`

HasOs returns a boolean if a field has been set.


### GetValue

`func (o *UserAgent) GetValue() string`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *UserAgent) GetValueOk() (*string, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *UserAgent) SetValue(v string)`

SetValue sets Value field to given value.

### HasValue

`func (o *UserAgent) HasValue() bool`

HasValue returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


