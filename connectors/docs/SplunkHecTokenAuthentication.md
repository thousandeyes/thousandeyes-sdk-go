# SplunkHecTokenAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Type** | **string** |  |
**Token** | **string** | The HEC token. Returned as *****. Use ***** to retain the current token when updating. |

## Methods

### NewSplunkHecTokenAuthentication

`func NewSplunkHecTokenAuthentication(type_ string, token string) *SplunkHecTokenAuthentication`

NewSplunkHecTokenAuthentication instantiates a new SplunkHecTokenAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplunkHecTokenAuthenticationWithDefaults

`func NewSplunkHecTokenAuthenticationWithDefaults() *SplunkHecTokenAuthentication`

NewSplunkHecTokenAuthenticationWithDefaults instantiates a new SplunkHecTokenAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetType

`func (o *SplunkHecTokenAuthentication) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SplunkHecTokenAuthentication) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SplunkHecTokenAuthentication) SetType(v string)`

SetType sets Type field to given value.


### GetToken

`func (o *SplunkHecTokenAuthentication) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *SplunkHecTokenAuthentication) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *SplunkHecTokenAuthentication) SetToken(v string)`

SetToken sets Token field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
