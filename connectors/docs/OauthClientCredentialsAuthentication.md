# OauthClientCredentialsAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Token** | Pointer to **string** |  | [optional] 
**OauthClientId** | **string** |  | 
**OauthTokenUrl** | **string** |  | 
**OauthClientSecret** | **string** |  | 
**Scope** | Pointer to **string** |  | [optional] 
**Type** | [**AuthenticationType**](AuthenticationType.md) |  | 

## Methods

### NewOauthClientCredentialsAuthentication

`func NewOauthClientCredentialsAuthentication(oauthClientId string, oauthTokenUrl string, oauthClientSecret string, type_ AuthenticationType) *OauthClientCredentialsAuthentication`

NewOauthClientCredentialsAuthentication instantiates a new OauthClientCredentialsAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOauthClientCredentialsAuthenticationWithDefaults

`func NewOauthClientCredentialsAuthenticationWithDefaults() *OauthClientCredentialsAuthentication`

NewOauthClientCredentialsAuthenticationWithDefaults instantiates a new OauthClientCredentialsAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToken

`func (o *OauthClientCredentialsAuthentication) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *OauthClientCredentialsAuthentication) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *OauthClientCredentialsAuthentication) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *OauthClientCredentialsAuthentication) HasToken() bool`

HasToken returns a boolean if a field has been set.


### GetOauthClientId

`func (o *OauthClientCredentialsAuthentication) GetOauthClientId() string`

GetOauthClientId returns the OauthClientId field if non-nil, zero value otherwise.

### GetOauthClientIdOk

`func (o *OauthClientCredentialsAuthentication) GetOauthClientIdOk() (*string, bool)`

GetOauthClientIdOk returns a tuple with the OauthClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientId

`func (o *OauthClientCredentialsAuthentication) SetOauthClientId(v string)`

SetOauthClientId sets OauthClientId field to given value.


### GetOauthTokenUrl

`func (o *OauthClientCredentialsAuthentication) GetOauthTokenUrl() string`

GetOauthTokenUrl returns the OauthTokenUrl field if non-nil, zero value otherwise.

### GetOauthTokenUrlOk

`func (o *OauthClientCredentialsAuthentication) GetOauthTokenUrlOk() (*string, bool)`

GetOauthTokenUrlOk returns a tuple with the OauthTokenUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthTokenUrl

`func (o *OauthClientCredentialsAuthentication) SetOauthTokenUrl(v string)`

SetOauthTokenUrl sets OauthTokenUrl field to given value.


### GetOauthClientSecret

`func (o *OauthClientCredentialsAuthentication) GetOauthClientSecret() string`

GetOauthClientSecret returns the OauthClientSecret field if non-nil, zero value otherwise.

### GetOauthClientSecretOk

`func (o *OauthClientCredentialsAuthentication) GetOauthClientSecretOk() (*string, bool)`

GetOauthClientSecretOk returns a tuple with the OauthClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientSecret

`func (o *OauthClientCredentialsAuthentication) SetOauthClientSecret(v string)`

SetOauthClientSecret sets OauthClientSecret field to given value.


### GetScope

`func (o *OauthClientCredentialsAuthentication) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *OauthClientCredentialsAuthentication) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *OauthClientCredentialsAuthentication) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *OauthClientCredentialsAuthentication) HasScope() bool`

HasScope returns a boolean if a field has been set.


### GetType

`func (o *OauthClientCredentialsAuthentication) GetType() AuthenticationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OauthClientCredentialsAuthentication) GetTypeOk() (*AuthenticationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OauthClientCredentialsAuthentication) SetType(v AuthenticationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


