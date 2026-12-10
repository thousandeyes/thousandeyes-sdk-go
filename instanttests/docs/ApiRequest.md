# ApiRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Assertions** | Pointer to [**[]ApiRequestAssertion**](ApiRequestAssertion.md) | List of assertion objects. | [optional] 
**AuthType** | Pointer to [**ApiRequestAuthType**](ApiRequestAuthType.md) |  | [optional] [default to "none"]
**BearerToken** | Pointer to **string** | The bearer token if &#x60;authType &#x3D; bearer-token&#x60;. | [optional] 
**Body** | Pointer to **string** | POST/PUT request body. Must be in JSON format. | [optional] 
**ClientAuthentication** | Pointer to [**ApiClientAuthentication**](ApiClientAuthentication.md) |  | [optional] 
**ClientId** | Pointer to **string** | The application ID used when &#x60;authType&#x60; is set to \&quot;oauth2\&quot;. | [optional] 
**ClientSecret** | Pointer to **string** | The private client secret used when &#x60;authType&#x60; is set to \&quot;oauth2\&quot;. | [optional] 
**CollectApiResponse** | Pointer to **bool** | Set to &#x60;true&#x60; if API response body should be collected and saved. Set to &#x60;false&#x60; if API response body should not be saved. | [optional] [default to true]
**Headers** | Pointer to [**[]ApiRequestHeader**](ApiRequestHeader.md) | Array of API Request Header objects. | [optional] 
**Method** | Pointer to [**ApiRequestMethod**](ApiRequestMethod.md) |  | [optional] 
**Name** | **string** | API step name, must be unique. | 
**Password** | Pointer to **string** | The password if &#x60;authType &#x3D; basic&#x60;. | [optional] 
**Scope** | Pointer to **string** | Application-specific scope values for the access token when &#x60;authType&#x60; is \&quot;oauth2\&quot;. | [optional] 
**TokenUrl** | Pointer to **string** | The endpoint used to request the access token when &#x60;authType&#x60; is \&quot;oauth2\&quot;. | [optional] 
**Url** | **string** | Request url. Supports variables in the format &#x60;{{variableName}}&#x60;. | 
**Username** | Pointer to **string** | The username if &#x60;authType &#x3D; basic&#x60;. | [optional] 
**Variables** | Pointer to [**[]ApiRequestVariable**](ApiRequestVariable.md) | Array of API post request variable objects. | [optional] 
**VerifyCertificate** | Pointer to **bool** | Ignore or acknowledge certificate errors. Set to false to ignore certificate errors. | [optional] [default to false]
**WaitTimeMs** | Pointer to **int32** | Post request delay before executing the next API requests, in milliseconds. | [optional] 

## Methods

### NewApiRequest

`func NewApiRequest(name string, url string) *ApiRequest`

NewApiRequest instantiates a new ApiRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiRequestWithDefaults

`func NewApiRequestWithDefaults() *ApiRequest`

NewApiRequestWithDefaults instantiates a new ApiRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAssertions

`func (o *ApiRequest) GetAssertions() []ApiRequestAssertion`

GetAssertions returns the Assertions field if non-nil, zero value otherwise.

### GetAssertionsOk

`func (o *ApiRequest) GetAssertionsOk() ([]ApiRequestAssertion, bool)`

GetAssertionsOk returns a tuple with the Assertions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssertions

`func (o *ApiRequest) SetAssertions(v []ApiRequestAssertion)`

SetAssertions sets Assertions field to given value.

### HasAssertions

`func (o *ApiRequest) HasAssertions() bool`

HasAssertions returns a boolean if a field has been set.


### GetAuthType

`func (o *ApiRequest) GetAuthType() ApiRequestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *ApiRequest) GetAuthTypeOk() (*ApiRequestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *ApiRequest) SetAuthType(v ApiRequestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *ApiRequest) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetBearerToken

`func (o *ApiRequest) GetBearerToken() string`

GetBearerToken returns the BearerToken field if non-nil, zero value otherwise.

### GetBearerTokenOk

`func (o *ApiRequest) GetBearerTokenOk() (*string, bool)`

GetBearerTokenOk returns a tuple with the BearerToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBearerToken

`func (o *ApiRequest) SetBearerToken(v string)`

SetBearerToken sets BearerToken field to given value.

### HasBearerToken

`func (o *ApiRequest) HasBearerToken() bool`

HasBearerToken returns a boolean if a field has been set.


### GetBody

`func (o *ApiRequest) GetBody() string`

GetBody returns the Body field if non-nil, zero value otherwise.

### GetBodyOk

`func (o *ApiRequest) GetBodyOk() (*string, bool)`

GetBodyOk returns a tuple with the Body field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBody

`func (o *ApiRequest) SetBody(v string)`

SetBody sets Body field to given value.

### HasBody

`func (o *ApiRequest) HasBody() bool`

HasBody returns a boolean if a field has been set.


### GetClientAuthentication

`func (o *ApiRequest) GetClientAuthentication() ApiClientAuthentication`

GetClientAuthentication returns the ClientAuthentication field if non-nil, zero value otherwise.

### GetClientAuthenticationOk

`func (o *ApiRequest) GetClientAuthenticationOk() (*ApiClientAuthentication, bool)`

GetClientAuthenticationOk returns a tuple with the ClientAuthentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientAuthentication

`func (o *ApiRequest) SetClientAuthentication(v ApiClientAuthentication)`

SetClientAuthentication sets ClientAuthentication field to given value.

### HasClientAuthentication

`func (o *ApiRequest) HasClientAuthentication() bool`

HasClientAuthentication returns a boolean if a field has been set.


### GetClientId

`func (o *ApiRequest) GetClientId() string`

GetClientId returns the ClientId field if non-nil, zero value otherwise.

### GetClientIdOk

`func (o *ApiRequest) GetClientIdOk() (*string, bool)`

GetClientIdOk returns a tuple with the ClientId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientId

`func (o *ApiRequest) SetClientId(v string)`

SetClientId sets ClientId field to given value.

### HasClientId

`func (o *ApiRequest) HasClientId() bool`

HasClientId returns a boolean if a field has been set.


### GetClientSecret

`func (o *ApiRequest) GetClientSecret() string`

GetClientSecret returns the ClientSecret field if non-nil, zero value otherwise.

### GetClientSecretOk

`func (o *ApiRequest) GetClientSecretOk() (*string, bool)`

GetClientSecretOk returns a tuple with the ClientSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetClientSecret

`func (o *ApiRequest) SetClientSecret(v string)`

SetClientSecret sets ClientSecret field to given value.

### HasClientSecret

`func (o *ApiRequest) HasClientSecret() bool`

HasClientSecret returns a boolean if a field has been set.


### GetCollectApiResponse

`func (o *ApiRequest) GetCollectApiResponse() bool`

GetCollectApiResponse returns the CollectApiResponse field if non-nil, zero value otherwise.

### GetCollectApiResponseOk

`func (o *ApiRequest) GetCollectApiResponseOk() (*bool, bool)`

GetCollectApiResponseOk returns a tuple with the CollectApiResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCollectApiResponse

`func (o *ApiRequest) SetCollectApiResponse(v bool)`

SetCollectApiResponse sets CollectApiResponse field to given value.

### HasCollectApiResponse

`func (o *ApiRequest) HasCollectApiResponse() bool`

HasCollectApiResponse returns a boolean if a field has been set.


### GetHeaders

`func (o *ApiRequest) GetHeaders() []ApiRequestHeader`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *ApiRequest) GetHeadersOk() ([]ApiRequestHeader, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *ApiRequest) SetHeaders(v []ApiRequestHeader)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *ApiRequest) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetMethod

`func (o *ApiRequest) GetMethod() ApiRequestMethod`

GetMethod returns the Method field if non-nil, zero value otherwise.

### GetMethodOk

`func (o *ApiRequest) GetMethodOk() (*ApiRequestMethod, bool)`

GetMethodOk returns a tuple with the Method field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMethod

`func (o *ApiRequest) SetMethod(v ApiRequestMethod)`

SetMethod sets Method field to given value.

### HasMethod

`func (o *ApiRequest) HasMethod() bool`

HasMethod returns a boolean if a field has been set.


### GetName

`func (o *ApiRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiRequest) SetName(v string)`

SetName sets Name field to given value.


### GetPassword

`func (o *ApiRequest) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *ApiRequest) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *ApiRequest) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *ApiRequest) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetScope

`func (o *ApiRequest) GetScope() string`

GetScope returns the Scope field if non-nil, zero value otherwise.

### GetScopeOk

`func (o *ApiRequest) GetScopeOk() (*string, bool)`

GetScopeOk returns a tuple with the Scope field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetScope

`func (o *ApiRequest) SetScope(v string)`

SetScope sets Scope field to given value.

### HasScope

`func (o *ApiRequest) HasScope() bool`

HasScope returns a boolean if a field has been set.


### GetTokenUrl

`func (o *ApiRequest) GetTokenUrl() string`

GetTokenUrl returns the TokenUrl field if non-nil, zero value otherwise.

### GetTokenUrlOk

`func (o *ApiRequest) GetTokenUrlOk() (*string, bool)`

GetTokenUrlOk returns a tuple with the TokenUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenUrl

`func (o *ApiRequest) SetTokenUrl(v string)`

SetTokenUrl sets TokenUrl field to given value.

### HasTokenUrl

`func (o *ApiRequest) HasTokenUrl() bool`

HasTokenUrl returns a boolean if a field has been set.


### GetUrl

`func (o *ApiRequest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ApiRequest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ApiRequest) SetUrl(v string)`

SetUrl sets Url field to given value.


### GetUsername

`func (o *ApiRequest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *ApiRequest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *ApiRequest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *ApiRequest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetVariables

`func (o *ApiRequest) GetVariables() []ApiRequestVariable`

GetVariables returns the Variables field if non-nil, zero value otherwise.

### GetVariablesOk

`func (o *ApiRequest) GetVariablesOk() ([]ApiRequestVariable, bool)`

GetVariablesOk returns a tuple with the Variables field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVariables

`func (o *ApiRequest) SetVariables(v []ApiRequestVariable)`

SetVariables sets Variables field to given value.

### HasVariables

`func (o *ApiRequest) HasVariables() bool`

HasVariables returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *ApiRequest) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *ApiRequest) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *ApiRequest) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *ApiRequest) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetWaitTimeMs

`func (o *ApiRequest) GetWaitTimeMs() int32`

GetWaitTimeMs returns the WaitTimeMs field if non-nil, zero value otherwise.

### GetWaitTimeMsOk

`func (o *ApiRequest) GetWaitTimeMsOk() (*int32, bool)`

GetWaitTimeMsOk returns a tuple with the WaitTimeMs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTimeMs

`func (o *ApiRequest) SetWaitTimeMs(v int32)`

SetWaitTimeMs sets WaitTimeMs field to given value.

### HasWaitTimeMs

`func (o *ApiRequest) HasWaitTimeMs() bool`

HasWaitTimeMs returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


