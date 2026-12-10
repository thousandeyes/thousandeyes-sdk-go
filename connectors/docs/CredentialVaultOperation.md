# CredentialVaultOperation

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Name** | **string** |  | 
**Secrets** | [**[]CredentialVaultSecret**](CredentialVaultSecret.md) |  | 
**Type** | Pointer to [**OperationType**](OperationType.md) |  | [optional] 
**Status** | Pointer to [**OperationStatus**](OperationStatus.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewCredentialVaultOperation

`func NewCredentialVaultOperation(name string, secrets []CredentialVaultSecret) *CredentialVaultOperation`

NewCredentialVaultOperation instantiates a new CredentialVaultOperation object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCredentialVaultOperationWithDefaults

`func NewCredentialVaultOperationWithDefaults() *CredentialVaultOperation`

NewCredentialVaultOperationWithDefaults instantiates a new CredentialVaultOperation object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *CredentialVaultOperation) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *CredentialVaultOperation) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *CredentialVaultOperation) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *CredentialVaultOperation) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *CredentialVaultOperation) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *CredentialVaultOperation) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *CredentialVaultOperation) SetName(v string)`

SetName sets Name field to given value.


### GetSecrets

`func (o *CredentialVaultOperation) GetSecrets() []CredentialVaultSecret`

GetSecrets returns the Secrets field if non-nil, zero value otherwise.

### GetSecretsOk

`func (o *CredentialVaultOperation) GetSecretsOk() ([]CredentialVaultSecret, bool)`

GetSecretsOk returns a tuple with the Secrets field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecrets

`func (o *CredentialVaultOperation) SetSecrets(v []CredentialVaultSecret)`

SetSecrets sets Secrets field to given value.


### GetType

`func (o *CredentialVaultOperation) GetType() OperationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *CredentialVaultOperation) GetTypeOk() (*OperationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *CredentialVaultOperation) SetType(v OperationType)`

SetType sets Type field to given value.

### HasType

`func (o *CredentialVaultOperation) HasType() bool`

HasType returns a boolean if a field has been set.


### GetStatus

`func (o *CredentialVaultOperation) GetStatus() OperationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *CredentialVaultOperation) GetStatusOk() (*OperationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *CredentialVaultOperation) SetStatus(v OperationStatus)`

SetStatus sets Status field to given value.

### HasStatus

`func (o *CredentialVaultOperation) HasStatus() bool`

HasStatus returns a boolean if a field has been set.


### GetLinks

`func (o *CredentialVaultOperation) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *CredentialVaultOperation) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *CredentialVaultOperation) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *CredentialVaultOperation) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


