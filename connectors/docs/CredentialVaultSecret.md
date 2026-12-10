# CredentialVaultSecret

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Name** | **string** |  | 
**SecretKey** | **string** |  | 

## Methods

### NewCredentialVaultSecret

`func NewCredentialVaultSecret(name string, secretKey string) *CredentialVaultSecret`

NewCredentialVaultSecret instantiates a new CredentialVaultSecret object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCredentialVaultSecretWithDefaults

`func NewCredentialVaultSecretWithDefaults() *CredentialVaultSecret`

NewCredentialVaultSecretWithDefaults instantiates a new CredentialVaultSecret object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CredentialVaultSecret) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CredentialVaultSecret) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CredentialVaultSecret) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CredentialVaultSecret) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *CredentialVaultSecret) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CredentialVaultSecret) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CredentialVaultSecret) SetName(v string)`

SetName sets Name field to given value.


### GetSecretKey

`func (o *CredentialVaultSecret) GetSecretKey() string`

GetSecretKey returns the SecretKey field if non-nil, zero value otherwise.

### GetSecretKeyOk

`func (o *CredentialVaultSecret) GetSecretKeyOk() (*string, bool)`

GetSecretKeyOk returns a tuple with the SecretKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretKey

`func (o *CredentialVaultSecret) SetSecretKey(v string)`

SetSecretKey sets SecretKey field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


