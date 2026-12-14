# AsnDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AsName** | Pointer to **string** | Name of the provider. | [optional] [readonly] 
**AsNumber** | Pointer to **int32** | Unique number assigned to an organization (also referred to as service provider). | [optional] [readonly] 

## Methods

### NewAsnDetails

`func NewAsnDetails() *AsnDetails`

NewAsnDetails instantiates a new AsnDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAsnDetailsWithDefaults

`func NewAsnDetailsWithDefaults() *AsnDetails`

NewAsnDetailsWithDefaults instantiates a new AsnDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAsName

`func (o *AsnDetails) GetAsName() string`

GetAsName returns the AsName field if non-nil, zero value otherwise.

### GetAsNameOk

`func (o *AsnDetails) GetAsNameOk() (*string, bool)`

GetAsNameOk returns a tuple with the AsName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsName

`func (o *AsnDetails) SetAsName(v string)`

SetAsName sets AsName field to given value.

### HasAsName

`func (o *AsnDetails) HasAsName() bool`

HasAsName returns a boolean if a field has been set.


### GetAsNumber

`func (o *AsnDetails) GetAsNumber() int32`

GetAsNumber returns the AsNumber field if non-nil, zero value otherwise.

### GetAsNumberOk

`func (o *AsnDetails) GetAsNumberOk() (*int32, bool)`

GetAsNumberOk returns a tuple with the AsNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsNumber

`func (o *AsnDetails) SetAsNumber(v int32)`

SetAsNumber sets AsNumber field to given value.

### HasAsNumber

`func (o *AsnDetails) HasAsNumber() bool`

HasAsNumber returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


