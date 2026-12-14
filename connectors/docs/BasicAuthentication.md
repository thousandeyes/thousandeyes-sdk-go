# BasicAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | **string** |  | 
**Password** | **string** |  | 
**Type** | [**AuthenticationType**](AuthenticationType.md) |  | 

## Methods

### NewBasicAuthentication

`func NewBasicAuthentication(username string, password string, type_ AuthenticationType) *BasicAuthentication`

NewBasicAuthentication instantiates a new BasicAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBasicAuthenticationWithDefaults

`func NewBasicAuthenticationWithDefaults() *BasicAuthentication`

NewBasicAuthenticationWithDefaults instantiates a new BasicAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *BasicAuthentication) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *BasicAuthentication) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *BasicAuthentication) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetPassword

`func (o *BasicAuthentication) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *BasicAuthentication) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *BasicAuthentication) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetType

`func (o *BasicAuthentication) GetType() AuthenticationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BasicAuthentication) GetTypeOk() (*AuthenticationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BasicAuthentication) SetType(v AuthenticationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


