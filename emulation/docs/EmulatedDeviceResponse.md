# EmulatedDeviceResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | [**EmulatedDeviceCategory**](EmulatedDeviceCategory.md) |  | 
**Width** | **int32** | The width of the display of the emulated device. | 
**Height** | **int32** | The height of the display of the emulated device. | 
**Name** | Pointer to **string** | The device name | [optional] 
**CodeName** | Pointer to **string** | A code corresponding to the device name. | [optional] 
**Id** | Pointer to **string** | ID of the emulated device. | [optional] 
**AvailableUserAgents** | Pointer to **[]string** | A list of user-agent strings for this emulated device. | [optional] 
**DefaultUserAgentTemplate** | Pointer to **string** | The default user-agent template to use for this device. | [optional] 

## Methods

### NewEmulatedDeviceResponse

`func NewEmulatedDeviceResponse(category EmulatedDeviceCategory, width int32, height int32) *EmulatedDeviceResponse`

NewEmulatedDeviceResponse instantiates a new EmulatedDeviceResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmulatedDeviceResponseWithDefaults

`func NewEmulatedDeviceResponseWithDefaults() *EmulatedDeviceResponse`

NewEmulatedDeviceResponseWithDefaults instantiates a new EmulatedDeviceResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *EmulatedDeviceResponse) GetCategory() EmulatedDeviceCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *EmulatedDeviceResponse) GetCategoryOk() (*EmulatedDeviceCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *EmulatedDeviceResponse) SetCategory(v EmulatedDeviceCategory)`

SetCategory sets Category field to given value.


### GetWidth

`func (o *EmulatedDeviceResponse) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *EmulatedDeviceResponse) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *EmulatedDeviceResponse) SetWidth(v int32)`

SetWidth sets Width field to given value.


### GetHeight

`func (o *EmulatedDeviceResponse) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *EmulatedDeviceResponse) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *EmulatedDeviceResponse) SetHeight(v int32)`

SetHeight sets Height field to given value.


### GetName

`func (o *EmulatedDeviceResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EmulatedDeviceResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EmulatedDeviceResponse) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EmulatedDeviceResponse) HasName() bool`

HasName returns a boolean if a field has been set.


### GetCodeName

`func (o *EmulatedDeviceResponse) GetCodeName() string`

GetCodeName returns the CodeName field if non-nil, zero value otherwise.

### GetCodeNameOk

`func (o *EmulatedDeviceResponse) GetCodeNameOk() (*string, bool)`

GetCodeNameOk returns a tuple with the CodeName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCodeName

`func (o *EmulatedDeviceResponse) SetCodeName(v string)`

SetCodeName sets CodeName field to given value.

### HasCodeName

`func (o *EmulatedDeviceResponse) HasCodeName() bool`

HasCodeName returns a boolean if a field has been set.


### GetId

`func (o *EmulatedDeviceResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *EmulatedDeviceResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *EmulatedDeviceResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *EmulatedDeviceResponse) HasId() bool`

HasId returns a boolean if a field has been set.


### GetAvailableUserAgents

`func (o *EmulatedDeviceResponse) GetAvailableUserAgents() []string`

GetAvailableUserAgents returns the AvailableUserAgents field if non-nil, zero value otherwise.

### GetAvailableUserAgentsOk

`func (o *EmulatedDeviceResponse) GetAvailableUserAgentsOk() ([]string, bool)`

GetAvailableUserAgentsOk returns a tuple with the AvailableUserAgents field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAvailableUserAgents

`func (o *EmulatedDeviceResponse) SetAvailableUserAgents(v []string)`

SetAvailableUserAgents sets AvailableUserAgents field to given value.

### HasAvailableUserAgents

`func (o *EmulatedDeviceResponse) HasAvailableUserAgents() bool`

HasAvailableUserAgents returns a boolean if a field has been set.


### GetDefaultUserAgentTemplate

`func (o *EmulatedDeviceResponse) GetDefaultUserAgentTemplate() string`

GetDefaultUserAgentTemplate returns the DefaultUserAgentTemplate field if non-nil, zero value otherwise.

### GetDefaultUserAgentTemplateOk

`func (o *EmulatedDeviceResponse) GetDefaultUserAgentTemplateOk() (*string, bool)`

GetDefaultUserAgentTemplateOk returns a tuple with the DefaultUserAgentTemplate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDefaultUserAgentTemplate

`func (o *EmulatedDeviceResponse) SetDefaultUserAgentTemplate(v string)`

SetDefaultUserAgentTemplate sets DefaultUserAgentTemplate field to given value.

### HasDefaultUserAgentTemplate

`func (o *EmulatedDeviceResponse) HasDefaultUserAgentTemplate() bool`

HasDefaultUserAgentTemplate returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


