# EndpointAsnDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AsNumber** | **int64** | Autonomous system number. | 
**AsName** | Pointer to **string** | Name of autonomous system. | [optional] 

## Methods

### NewEndpointAsnDetails

`func NewEndpointAsnDetails(asNumber int64) *EndpointAsnDetails`

NewEndpointAsnDetails instantiates a new EndpointAsnDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointAsnDetailsWithDefaults

`func NewEndpointAsnDetailsWithDefaults() *EndpointAsnDetails`

NewEndpointAsnDetailsWithDefaults instantiates a new EndpointAsnDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAsNumber

`func (o *EndpointAsnDetails) GetAsNumber() int64`

GetAsNumber returns the AsNumber field if non-nil, zero value otherwise.

### GetAsNumberOk

`func (o *EndpointAsnDetails) GetAsNumberOk() (*int64, bool)`

GetAsNumberOk returns a tuple with the AsNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsNumber

`func (o *EndpointAsnDetails) SetAsNumber(v int64)`

SetAsNumber sets AsNumber field to given value.


### GetAsName

`func (o *EndpointAsnDetails) GetAsName() string`

GetAsName returns the AsName field if non-nil, zero value otherwise.

### GetAsNameOk

`func (o *EndpointAsnDetails) GetAsNameOk() (*string, bool)`

GetAsNameOk returns a tuple with the AsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsName

`func (o *EndpointAsnDetails) SetAsName(v string)`

SetAsName sets AsName field to given value.

### HasAsName

`func (o *EndpointAsnDetails) HasAsName() bool`

HasAsName returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


