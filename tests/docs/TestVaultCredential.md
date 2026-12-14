# TestVaultCredential

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SecretId** | Pointer to **string** | UUID of the configured secret. | [optional] 
**Target** | Pointer to [**TestVaultCredentialTarget**](TestVaultCredentialTarget.md) |  | [optional] 

## Methods

### NewTestVaultCredential

`func NewTestVaultCredential() *TestVaultCredential`

NewTestVaultCredential instantiates a new TestVaultCredential object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestVaultCredentialWithDefaults

`func NewTestVaultCredentialWithDefaults() *TestVaultCredential`

NewTestVaultCredentialWithDefaults instantiates a new TestVaultCredential object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSecretId

`func (o *TestVaultCredential) GetSecretId() string`

GetSecretId returns the SecretId field if non-nil, zero value otherwise.

### GetSecretIdOk

`func (o *TestVaultCredential) GetSecretIdOk() (*string, bool)`

GetSecretIdOk returns a tuple with the SecretId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretId

`func (o *TestVaultCredential) SetSecretId(v string)`

SetSecretId sets SecretId field to given value.

### HasSecretId

`func (o *TestVaultCredential) HasSecretId() bool`

HasSecretId returns a boolean if a field has been set.


### GetTarget

`func (o *TestVaultCredential) GetTarget() TestVaultCredentialTarget`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *TestVaultCredential) GetTargetOk() (*TestVaultCredentialTarget, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *TestVaultCredential) SetTarget(v TestVaultCredentialTarget)`

SetTarget sets Target field to given value.

### HasTarget

`func (o *TestVaultCredential) HasTarget() bool`

HasTarget returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


