# BearerTokenAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Token** | **string** |  | 
**Type** | [**AuthenticationType**](AuthenticationType.md) |  | 

## Methods

### NewBearerTokenAuthentication

`func NewBearerTokenAuthentication(token string, type_ AuthenticationType) *BearerTokenAuthentication`

NewBearerTokenAuthentication instantiates a new BearerTokenAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBearerTokenAuthenticationWithDefaults

`func NewBearerTokenAuthenticationWithDefaults() *BearerTokenAuthentication`

NewBearerTokenAuthenticationWithDefaults instantiates a new BearerTokenAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToken

`func (o *BearerTokenAuthentication) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *BearerTokenAuthentication) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *BearerTokenAuthentication) SetToken(v string)`

SetToken sets Token field to given value.


### GetType

`func (o *BearerTokenAuthentication) GetType() AuthenticationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *BearerTokenAuthentication) GetTypeOk() (*AuthenticationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *BearerTokenAuthentication) SetType(v AuthenticationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


