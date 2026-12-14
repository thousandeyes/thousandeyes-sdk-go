# ProviderLocation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Location** | Pointer to **string** | The location covered by the Provider. | [optional] 
**InterfacesCount** | Pointer to **int32** | The number of interfaces covered by the Provider at this location. | [optional] 

## Methods

### NewProviderLocation

`func NewProviderLocation() *ProviderLocation`

NewProviderLocation instantiates a new ProviderLocation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewProviderLocationWithDefaults

`func NewProviderLocationWithDefaults() *ProviderLocation`

NewProviderLocationWithDefaults instantiates a new ProviderLocation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *ProviderLocation) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ProviderLocation) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ProviderLocation) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ProviderLocation) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetInterfacesCount

`func (o *ProviderLocation) GetInterfacesCount() int32`

GetInterfacesCount returns the InterfacesCount field if non-nil, zero value otherwise.

### GetInterfacesCountOk

`func (o *ProviderLocation) GetInterfacesCountOk() (*int32, bool)`

GetInterfacesCountOk returns a tuple with the InterfacesCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterfacesCount

`func (o *ProviderLocation) SetInterfacesCount(v int32)`

SetInterfacesCount sets InterfacesCount field to given value.

### HasInterfacesCount

`func (o *ProviderLocation) HasInterfacesCount() bool`

HasInterfacesCount returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


