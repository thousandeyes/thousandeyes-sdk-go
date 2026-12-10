# TestSipCredentials

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthUser** | Pointer to **string** | Username for authentication with SIP server. | [optional] 
**Password** | Pointer to **string** | Password for Basic/NTLM authentication. | [optional] 
**Port** | **int32** | Target port. | [default to 49153]
**Protocol** | Pointer to [**SipTestProtocol**](SipTestProtocol.md) |  | [optional] [default to "tcp"]
**SipRegistrar** | Pointer to **string** | SIP server to be tested, specified by domain name or IP address. | [optional] 
**User** | Pointer to **string** | Username for SIP registration, should be unique within a ThousandEyes account group. | [optional] 

## Methods

### NewTestSipCredentials

`func NewTestSipCredentials(port int32) *TestSipCredentials`

NewTestSipCredentials instantiates a new TestSipCredentials object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTestSipCredentialsWithDefaults

`func NewTestSipCredentialsWithDefaults() *TestSipCredentials`

NewTestSipCredentialsWithDefaults instantiates a new TestSipCredentials object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthUser

`func (o *TestSipCredentials) GetAuthUser() string`

GetAuthUser returns the AuthUser field if non-nil, zero value otherwise.

### GetAuthUserOk

`func (o *TestSipCredentials) GetAuthUserOk() (*string, bool)`

GetAuthUserOk returns a tuple with the AuthUser field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthUser

`func (o *TestSipCredentials) SetAuthUser(v string)`

SetAuthUser sets AuthUser field to given value.

### HasAuthUser

`func (o *TestSipCredentials) HasAuthUser() bool`

HasAuthUser returns a boolean if a field has been set.


### GetPassword

`func (o *TestSipCredentials) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *TestSipCredentials) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *TestSipCredentials) SetPassword(v string)`

SetPassword sets Password field to given value.

### HasPassword

`func (o *TestSipCredentials) HasPassword() bool`

HasPassword returns a boolean if a field has been set.


### GetPort

`func (o *TestSipCredentials) GetPort() int32`

GetPort returns the Port field if non-nil, zero value otherwise.

### GetPortOk

`func (o *TestSipCredentials) GetPortOk() (*int32, bool)`

GetPortOk returns a tuple with the Port field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPort

`func (o *TestSipCredentials) SetPort(v int32)`

SetPort sets Port field to given value.


### GetProtocol

`func (o *TestSipCredentials) GetProtocol() SipTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *TestSipCredentials) GetProtocolOk() (*SipTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *TestSipCredentials) SetProtocol(v SipTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *TestSipCredentials) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetSipRegistrar

`func (o *TestSipCredentials) GetSipRegistrar() string`

GetSipRegistrar returns the SipRegistrar field if non-nil, zero value otherwise.

### GetSipRegistrarOk

`func (o *TestSipCredentials) GetSipRegistrarOk() (*string, bool)`

GetSipRegistrarOk returns a tuple with the SipRegistrar field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSipRegistrar

`func (o *TestSipCredentials) SetSipRegistrar(v string)`

SetSipRegistrar sets SipRegistrar field to given value.

### HasSipRegistrar

`func (o *TestSipCredentials) HasSipRegistrar() bool`

HasSipRegistrar returns a boolean if a field has been set.


### GetUser

`func (o *TestSipCredentials) GetUser() string`

GetUser returns the User field if non-nil, zero value otherwise.

### GetUserOk

`func (o *TestSipCredentials) GetUserOk() (*string, bool)`

GetUserOk returns a tuple with the User field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUser

`func (o *TestSipCredentials) SetUser(v string)`

SetUser sets User field to given value.

### HasUser

`func (o *TestSipCredentials) HasUser() bool`

HasUser returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


