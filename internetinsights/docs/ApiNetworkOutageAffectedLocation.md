# ApiNetworkOutageAffectedLocation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Location** | Pointer to **string** | The affected location. | [optional] 
**AffectedInterfaces** | Pointer to **[]string** | The affected interfaces in this location. | [optional] 

## Methods

### NewApiNetworkOutageAffectedLocation

`func NewApiNetworkOutageAffectedLocation() *ApiNetworkOutageAffectedLocation`

NewApiNetworkOutageAffectedLocation instantiates a new ApiNetworkOutageAffectedLocation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiNetworkOutageAffectedLocationWithDefaults

`func NewApiNetworkOutageAffectedLocationWithDefaults() *ApiNetworkOutageAffectedLocation`

NewApiNetworkOutageAffectedLocationWithDefaults instantiates a new ApiNetworkOutageAffectedLocation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *ApiNetworkOutageAffectedLocation) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ApiNetworkOutageAffectedLocation) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ApiNetworkOutageAffectedLocation) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ApiNetworkOutageAffectedLocation) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetAffectedInterfaces

`func (o *ApiNetworkOutageAffectedLocation) GetAffectedInterfaces() []string`

GetAffectedInterfaces returns the AffectedInterfaces field if non-nil, zero value otherwise.

### GetAffectedInterfacesOk

`func (o *ApiNetworkOutageAffectedLocation) GetAffectedInterfacesOk() ([]string, bool)`

GetAffectedInterfacesOk returns a tuple with the AffectedInterfaces field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedInterfaces

`func (o *ApiNetworkOutageAffectedLocation) SetAffectedInterfaces(v []string)`

SetAffectedInterfaces sets AffectedInterfaces field to given value.

### HasAffectedInterfaces

`func (o *ApiNetworkOutageAffectedLocation) HasAffectedInterfaces() bool`

HasAffectedInterfaces returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


