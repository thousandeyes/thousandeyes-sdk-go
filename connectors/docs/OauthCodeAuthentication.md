# OauthCodeAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Token** | Pointer to **string** |  | [optional] 
**RefreshToken** | Pointer to **string** |  | [optional] 
**OauthClientId** | **string** |  | 
**OauthAuthUrl** | **string** |  | 
**OauthTokenUrl** | **string** |  | 
**OauthClientSecret** | **string** |  | 
**Code** | **string** |  | 
**RedirectUri** | **string** |  | 
**Type** | [**AuthenticationType**](AuthenticationType.md) |  | 

## Methods

### NewOauthCodeAuthentication

`func NewOauthCodeAuthentication(oauthClientId string, oauthAuthUrl string, oauthTokenUrl string, oauthClientSecret string, code string, redirectUri string, type_ AuthenticationType) *OauthCodeAuthentication`

NewOauthCodeAuthentication instantiates a new OauthCodeAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOauthCodeAuthenticationWithDefaults

`func NewOauthCodeAuthenticationWithDefaults() *OauthCodeAuthentication`

NewOauthCodeAuthenticationWithDefaults instantiates a new OauthCodeAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToken

`func (o *OauthCodeAuthentication) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *OauthCodeAuthentication) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *OauthCodeAuthentication) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *OauthCodeAuthentication) HasToken() bool`

HasToken returns a boolean if a field has been set.


### GetRefreshToken

`func (o *OauthCodeAuthentication) GetRefreshToken() string`

GetRefreshToken returns the RefreshToken field if non-nil, zero value otherwise.

### GetRefreshTokenOk

`func (o *OauthCodeAuthentication) GetRefreshTokenOk() (*string, bool)`

GetRefreshTokenOk returns a tuple with the RefreshToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefreshToken

`func (o *OauthCodeAuthentication) SetRefreshToken(v string)`

SetRefreshToken sets RefreshToken field to given value.

### HasRefreshToken

`func (o *OauthCodeAuthentication) HasRefreshToken() bool`

HasRefreshToken returns a boolean if a field has been set.


### GetOauthClientId

`func (o *OauthCodeAuthentication) GetOauthClientId() string`

GetOauthClientId returns the OauthClientId field if non-nil, zero value otherwise.

### GetOauthClientIdOk

`func (o *OauthCodeAuthentication) GetOauthClientIdOk() (*string, bool)`

GetOauthClientIdOk returns a tuple with the OauthClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientId

`func (o *OauthCodeAuthentication) SetOauthClientId(v string)`

SetOauthClientId sets OauthClientId field to given value.


### GetOauthAuthUrl

`func (o *OauthCodeAuthentication) GetOauthAuthUrl() string`

GetOauthAuthUrl returns the OauthAuthUrl field if non-nil, zero value otherwise.

### GetOauthAuthUrlOk

`func (o *OauthCodeAuthentication) GetOauthAuthUrlOk() (*string, bool)`

GetOauthAuthUrlOk returns a tuple with the OauthAuthUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthAuthUrl

`func (o *OauthCodeAuthentication) SetOauthAuthUrl(v string)`

SetOauthAuthUrl sets OauthAuthUrl field to given value.


### GetOauthTokenUrl

`func (o *OauthCodeAuthentication) GetOauthTokenUrl() string`

GetOauthTokenUrl returns the OauthTokenUrl field if non-nil, zero value otherwise.

### GetOauthTokenUrlOk

`func (o *OauthCodeAuthentication) GetOauthTokenUrlOk() (*string, bool)`

GetOauthTokenUrlOk returns a tuple with the OauthTokenUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthTokenUrl

`func (o *OauthCodeAuthentication) SetOauthTokenUrl(v string)`

SetOauthTokenUrl sets OauthTokenUrl field to given value.


### GetOauthClientSecret

`func (o *OauthCodeAuthentication) GetOauthClientSecret() string`

GetOauthClientSecret returns the OauthClientSecret field if non-nil, zero value otherwise.

### GetOauthClientSecretOk

`func (o *OauthCodeAuthentication) GetOauthClientSecretOk() (*string, bool)`

GetOauthClientSecretOk returns a tuple with the OauthClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOauthClientSecret

`func (o *OauthCodeAuthentication) SetOauthClientSecret(v string)`

SetOauthClientSecret sets OauthClientSecret field to given value.


### GetCode

`func (o *OauthCodeAuthentication) GetCode() string`

GetCode returns the Code field if non-nil, zero value otherwise.

### GetCodeOk

`func (o *OauthCodeAuthentication) GetCodeOk() (*string, bool)`

GetCodeOk returns a tuple with the Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCode

`func (o *OauthCodeAuthentication) SetCode(v string)`

SetCode sets Code field to given value.


### GetRedirectUri

`func (o *OauthCodeAuthentication) GetRedirectUri() string`

GetRedirectUri returns the RedirectUri field if non-nil, zero value otherwise.

### GetRedirectUriOk

`func (o *OauthCodeAuthentication) GetRedirectUriOk() (*string, bool)`

GetRedirectUriOk returns a tuple with the RedirectUri field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRedirectUri

`func (o *OauthCodeAuthentication) SetRedirectUri(v string)`

SetRedirectUri sets RedirectUri field to given value.


### GetType

`func (o *OauthCodeAuthentication) GetType() AuthenticationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OauthCodeAuthentication) GetTypeOk() (*AuthenticationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OauthCodeAuthentication) SetType(v AuthenticationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


