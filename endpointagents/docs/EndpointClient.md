# EndpointClient

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UserProfile** | Pointer to [**EndpointUserProfile**](EndpointUserProfile.md) |  | [optional] 
**BrowserExtensions** | Pointer to [**[]EndpointBrowserExtension**](EndpointBrowserExtension.md) |  | [optional] 

## Methods

### NewEndpointClient

`func NewEndpointClient() *EndpointClient`

NewEndpointClient instantiates a new EndpointClient object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointClientWithDefaults

`func NewEndpointClientWithDefaults() *EndpointClient`

NewEndpointClientWithDefaults instantiates a new EndpointClient object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUserProfile

`func (o *EndpointClient) GetUserProfile() EndpointUserProfile`

GetUserProfile returns the UserProfile field if non-nil, zero value otherwise.

### GetUserProfileOk

`func (o *EndpointClient) GetUserProfileOk() (*EndpointUserProfile, bool)`

GetUserProfileOk returns a tuple with the UserProfile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserProfile

`func (o *EndpointClient) SetUserProfile(v EndpointUserProfile)`

SetUserProfile sets UserProfile field to given value.

### HasUserProfile

`func (o *EndpointClient) HasUserProfile() bool`

HasUserProfile returns a boolean if a field has been set.


### GetBrowserExtensions

`func (o *EndpointClient) GetBrowserExtensions() []EndpointBrowserExtension`

GetBrowserExtensions returns the BrowserExtensions field if non-nil, zero value otherwise.

### GetBrowserExtensionsOk

`func (o *EndpointClient) GetBrowserExtensionsOk() ([]EndpointBrowserExtension, bool)`

GetBrowserExtensionsOk returns a tuple with the BrowserExtensions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowserExtensions

`func (o *EndpointClient) SetBrowserExtensions(v []EndpointBrowserExtension)`

SetBrowserExtensions sets BrowserExtensions field to given value.

### HasBrowserExtensions

`func (o *EndpointClient) HasBrowserExtensions() bool`

HasBrowserExtensions returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


