# Credentials

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Credentials** | Pointer to [**[]Credential**](Credential.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewCredentials

`func NewCredentials() *Credentials`

NewCredentials instantiates a new Credentials object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCredentialsWithDefaults

`func NewCredentialsWithDefaults() *Credentials`

NewCredentialsWithDefaults instantiates a new Credentials object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCredentials

`func (o *Credentials) GetCredentials() []Credential`

GetCredentials returns the Credentials field if non-nil, zero value otherwise.

### GetCredentialsOk

`func (o *Credentials) GetCredentialsOk() ([]Credential, bool)`

GetCredentialsOk returns a tuple with the Credentials field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentials

`func (o *Credentials) SetCredentials(v []Credential)`

SetCredentials sets Credentials field to given value.

### HasCredentials

`func (o *Credentials) HasCredentials() bool`

HasCredentials returns a boolean if a field has been set.


### GetLinks

`func (o *Credentials) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Credentials) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Credentials) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Credentials) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


