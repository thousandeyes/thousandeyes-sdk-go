# Marker

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **string** | Name assigned to marker in transaction script | [optional] [readonly] 
**Duration** | Pointer to **int32** | Total time recorded by marker in milliseconds | [optional] [readonly] 

## Methods

### NewMarker

`func NewMarker() *Marker`

NewMarker instantiates a new Marker object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMarkerWithDefaults

`func NewMarkerWithDefaults() *Marker`

NewMarkerWithDefaults instantiates a new Marker object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *Marker) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *Marker) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *Marker) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *Marker) HasName() bool`

HasName returns a boolean if a field has been set.


### GetDuration

`func (o *Marker) GetDuration() int32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *Marker) GetDurationOk() (*int32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *Marker) SetDuration(v int32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *Marker) HasDuration() bool`

HasDuration returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


