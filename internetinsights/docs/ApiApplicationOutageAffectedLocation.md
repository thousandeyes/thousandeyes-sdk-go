# ApiApplicationOutageAffectedLocation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Location** | Pointer to **string** | The affected location. | [optional] 
**AffectedServers** | Pointer to [**[]ApiApplicationOutageAffectedServer**](ApiApplicationOutageAffectedServer.md) | The number of affected servers in this location. | [optional] 

## Methods

### NewApiApplicationOutageAffectedLocation

`func NewApiApplicationOutageAffectedLocation() *ApiApplicationOutageAffectedLocation`

NewApiApplicationOutageAffectedLocation instantiates a new ApiApplicationOutageAffectedLocation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiApplicationOutageAffectedLocationWithDefaults

`func NewApiApplicationOutageAffectedLocationWithDefaults() *ApiApplicationOutageAffectedLocation`

NewApiApplicationOutageAffectedLocationWithDefaults instantiates a new ApiApplicationOutageAffectedLocation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLocation

`func (o *ApiApplicationOutageAffectedLocation) GetLocation() string`

GetLocation returns the Location field if non-nil, zero value otherwise.

### GetLocationOk

`func (o *ApiApplicationOutageAffectedLocation) GetLocationOk() (*string, bool)`

GetLocationOk returns a tuple with the Location field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLocation

`func (o *ApiApplicationOutageAffectedLocation) SetLocation(v string)`

SetLocation sets Location field to given value.

### HasLocation

`func (o *ApiApplicationOutageAffectedLocation) HasLocation() bool`

HasLocation returns a boolean if a field has been set.


### GetAffectedServers

`func (o *ApiApplicationOutageAffectedLocation) GetAffectedServers() []ApiApplicationOutageAffectedServer`

GetAffectedServers returns the AffectedServers field if non-nil, zero value otherwise.

### GetAffectedServersOk

`func (o *ApiApplicationOutageAffectedLocation) GetAffectedServersOk() ([]ApiApplicationOutageAffectedServer, bool)`

GetAffectedServersOk returns a tuple with the AffectedServers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedServers

`func (o *ApiApplicationOutageAffectedLocation) SetAffectedServers(v []ApiApplicationOutageAffectedServer)`

SetAffectedServers sets AffectedServers field to given value.

### HasAffectedServers

`func (o *ApiApplicationOutageAffectedLocation) HasAffectedServers() bool`

HasAffectedServers returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


