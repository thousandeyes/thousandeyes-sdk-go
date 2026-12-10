# EmulatedDevice

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Category** | [**EmulatedDeviceCategory**](EmulatedDeviceCategory.md) |  | 
**Width** | **int32** | The width of the display of the emulated device. | 
**Height** | **int32** | The height of the display of the emulated device. | 

## Methods

### NewEmulatedDevice

`func NewEmulatedDevice(category EmulatedDeviceCategory, width int32, height int32) *EmulatedDevice`

NewEmulatedDevice instantiates a new EmulatedDevice object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEmulatedDeviceWithDefaults

`func NewEmulatedDeviceWithDefaults() *EmulatedDevice`

NewEmulatedDeviceWithDefaults instantiates a new EmulatedDevice object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCategory

`func (o *EmulatedDevice) GetCategory() EmulatedDeviceCategory`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *EmulatedDevice) GetCategoryOk() (*EmulatedDeviceCategory, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *EmulatedDevice) SetCategory(v EmulatedDeviceCategory)`

SetCategory sets Category field to given value.


### GetWidth

`func (o *EmulatedDevice) GetWidth() int32`

GetWidth returns the Width field if non-nil, zero value otherwise.

### GetWidthOk

`func (o *EmulatedDevice) GetWidthOk() (*int32, bool)`

GetWidthOk returns a tuple with the Width field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWidth

`func (o *EmulatedDevice) SetWidth(v int32)`

SetWidth sets Width field to given value.


### GetHeight

`func (o *EmulatedDevice) GetHeight() int32`

GetHeight returns the Height field if non-nil, zero value otherwise.

### GetHeightOk

`func (o *EmulatedDevice) GetHeightOk() (*int32, bool)`

GetHeightOk returns a tuple with the Height field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeight

`func (o *EmulatedDevice) SetHeight(v int32)`

SetHeight sets Height field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


