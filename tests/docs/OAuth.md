# OAuth

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestUrl** | Pointer to **string** | Target for the test. | [optional] 
**RequestMethod** | Pointer to [**RequestMethod**](RequestMethod.md) |  | [optional] 
**PostBody** | Pointer to **string** | Enter the OAuth body for the HTTP POST request in this field when using OAuth as the authentication mechanism. No special escaping is required. The value is saved only when &#x60;requestMethod&#x60; is set to &#x60;post&#x60;. | [optional] 
**Headers** | Pointer to **string** | Request headers used for OAuth. | [optional] 
**AuthType** | Pointer to [**OAuthAuthType**](OAuthAuthType.md) |  | [optional] [default to "none"]
**Username** | Pointer to **string** | OAuth username | [optional] 
**Password** | Pointer to **string** | OAuth password | [optional] 

## Methods

### NewOAuth

`func NewOAuth() *OAuth`

NewOAuth instantiates a new OAuth object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOAuthWithDefaults

`func NewOAuthWithDefaults() *OAuth`

NewOAuthWithDefaults instantiates a new OAuth object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestUrl

`func (o *OAuth) GetTestUrl() string`

GetTestUrl returns the TestUrl field if non-nil, zero value otherwise.

### GetTestUrlOk

`func (o *OAuth) GetTestUrlOk() (*string, bool)`

GetTestUrlOk returns a tuple with the TestUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestUrl

`func (o *OAuth) SetTestUrl(v string)`

SetTestUrl sets TestUrl field to given value.

### HasTestUrl

`func (o *OAuth) HasTestUrl() bool`

HasTestUrl returns a boolean if a field has been set.


### GetRequestMethod

`func (o *OAuth) GetRequestMethod() RequestMethod`

GetRequestMethod returns the RequestMethod field if non-nil, zero value otherwise.

### GetRequestMethodOk

`func (o *OAuth) GetRequestMethodOk() (*RequestMethod, bool)`

GetRequestMethodOk returns a tuple with the RequestMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRequestMethod

`func (o *OAuth) SetRequestMethod(v RequestMethod)`

SetRequestMethod sets RequestMethod field to given value.

### HasRequestMethod

`func (o *OAuth) HasRequestMethod() bool`

HasRequestMethod returns a boolean if a field has been set.


### GetPostBody

`func (o *OAuth) GetPostBody() string`

GetPostBody returns the PostBody field if non-nil, zero value otherwise.

### GetPostBodyOk

`func (o *OAuth) GetPostBodyOk() (*string, bool)`

GetPostBodyOk returns a tuple with the PostBody field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPostBody

`func (o *OAuth) SetPostBody(v string)`

SetPostBody sets PostBody field to given value.

### HasPostBody

`func (o *OAuth) HasPostBody() bool`

HasPostBody returns a boolean if a field has been set.


### GetHeaders

`func (o *OAuth) GetHeaders() string`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *OAuth) GetHeadersOk() (*string, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *OAuth) SetHeaders(v string)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *OAuth) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetAuthType

`func (o *OAuth) GetAuthType() OAuthAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *OAuth) GetAuthTypeOk() (*OAuthAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *OAuth) SetAuthType(v OAuthAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *OAuth) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetUsername

`func (o *OAuth) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *OAuth) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *OAuth) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *OAuth) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetPassword

`func (o *OAuth) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *OAuth) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *OAuth) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *OAuth) HasPassword() bool`

HasPassword returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


