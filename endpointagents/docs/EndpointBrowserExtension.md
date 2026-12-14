# EndpointBrowserExtension

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Browser** | Pointer to [**BrowserType**](BrowserType.md) |  | [optional] 
**Profile** | Pointer to **string** | Name of the browser profile where this extension is stored. | [optional] 
**Version** | Pointer to **string** | Endpoint agent browser extension version. | [optional] 
**Enabled** | Pointer to **bool** | Indicates if the extension is disabled or enabled in the web browser. | [optional] 
**Active** | Pointer to **bool** | Flag indicating if there is communication between the extension and ThousandEyes portal.  | [optional] 
**Error** | Pointer to **string** | Contains any errors encountered while getting extension status. | [optional] 

## Methods

### NewEndpointBrowserExtension

`func NewEndpointBrowserExtension() *EndpointBrowserExtension`

NewEndpointBrowserExtension instantiates a new EndpointBrowserExtension object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointBrowserExtensionWithDefaults

`func NewEndpointBrowserExtensionWithDefaults() *EndpointBrowserExtension`

NewEndpointBrowserExtensionWithDefaults instantiates a new EndpointBrowserExtension object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBrowser

`func (o *EndpointBrowserExtension) GetBrowser() BrowserType`

GetBrowser returns the Browser field if non-nil, zero value otherwise.

### GetBrowserOk

`func (o *EndpointBrowserExtension) GetBrowserOk() (*BrowserType, bool)`

GetBrowserOk returns a tuple with the Browser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrowser

`func (o *EndpointBrowserExtension) SetBrowser(v BrowserType)`

SetBrowser sets Browser field to given value.

### HasBrowser

`func (o *EndpointBrowserExtension) HasBrowser() bool`

HasBrowser returns a boolean if a field has been set.


### GetProfile

`func (o *EndpointBrowserExtension) GetProfile() string`

GetProfile returns the Profile field if non-nil, zero value otherwise.

### GetProfileOk

`func (o *EndpointBrowserExtension) GetProfileOk() (*string, bool)`

GetProfileOk returns a tuple with the Profile field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProfile

`func (o *EndpointBrowserExtension) SetProfile(v string)`

SetProfile sets Profile field to given value.

### HasProfile

`func (o *EndpointBrowserExtension) HasProfile() bool`

HasProfile returns a boolean if a field has been set.


### GetVersion

`func (o *EndpointBrowserExtension) GetVersion() string`

GetVersion returns the Version field if non-nil, zero value otherwise.

### GetVersionOk

`func (o *EndpointBrowserExtension) GetVersionOk() (*string, bool)`

GetVersionOk returns a tuple with the Version field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVersion

`func (o *EndpointBrowserExtension) SetVersion(v string)`

SetVersion sets Version field to given value.

### HasVersion

`func (o *EndpointBrowserExtension) HasVersion() bool`

HasVersion returns a boolean if a field has been set.


### GetEnabled

`func (o *EndpointBrowserExtension) GetEnabled() bool`

GetEnabled returns the Enabled field if non-nil, zero value otherwise.

### GetEnabledOk

`func (o *EndpointBrowserExtension) GetEnabledOk() (*bool, bool)`

GetEnabledOk returns a tuple with the Enabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnabled

`func (o *EndpointBrowserExtension) SetEnabled(v bool)`

SetEnabled sets Enabled field to given value.

### HasEnabled

`func (o *EndpointBrowserExtension) HasEnabled() bool`

HasEnabled returns a boolean if a field has been set.


### GetActive

`func (o *EndpointBrowserExtension) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *EndpointBrowserExtension) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *EndpointBrowserExtension) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *EndpointBrowserExtension) HasActive() bool`

HasActive returns a boolean if a field has been set.


### GetError

`func (o *EndpointBrowserExtension) GetError() string`

GetError returns the Error field if non-nil, zero value otherwise.

### GetErrorOk

`func (o *EndpointBrowserExtension) GetErrorOk() (*string, bool)`

GetErrorOk returns a tuple with the Error field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetError

`func (o *EndpointBrowserExtension) SetError(v string)`

SetError sets Error field to given value.

### HasError

`func (o *EndpointBrowserExtension) HasError() bool`

HasError returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


