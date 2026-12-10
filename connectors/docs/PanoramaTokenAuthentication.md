# PanoramaTokenAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Token** | **string** | Panorama API key used for authentication. | 
**Type** | **string** | Authentication type. | 

## Methods

### NewPanoramaTokenAuthentication

`func NewPanoramaTokenAuthentication(token string, type_ string) *PanoramaTokenAuthentication`

NewPanoramaTokenAuthentication instantiates a new PanoramaTokenAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPanoramaTokenAuthenticationWithDefaults

`func NewPanoramaTokenAuthenticationWithDefaults() *PanoramaTokenAuthentication`

NewPanoramaTokenAuthenticationWithDefaults instantiates a new PanoramaTokenAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToken

`func (o *PanoramaTokenAuthentication) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *PanoramaTokenAuthentication) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *PanoramaTokenAuthentication) SetToken(v string)`

SetToken sets Token field to given value.


### GetType

`func (o *PanoramaTokenAuthentication) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PanoramaTokenAuthentication) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PanoramaTokenAuthentication) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


