# PanoramaKeyGenAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Username** | **string** | Username used to generate the Panorama API key. | 
**Password** | **string** | Password used to generate the Panorama API key. | 
**KeyTtl** | **int64** | Time to live for the generated Panorama API key, in minutes. | 
**Type** | **string** |  | 

## Methods

### NewPanoramaKeyGenAuthentication

`func NewPanoramaKeyGenAuthentication(username string, password string, keyTtl int64, type_ string) *PanoramaKeyGenAuthentication`

NewPanoramaKeyGenAuthentication instantiates a new PanoramaKeyGenAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPanoramaKeyGenAuthenticationWithDefaults

`func NewPanoramaKeyGenAuthenticationWithDefaults() *PanoramaKeyGenAuthentication`

NewPanoramaKeyGenAuthenticationWithDefaults instantiates a new PanoramaKeyGenAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUsername

`func (o *PanoramaKeyGenAuthentication) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *PanoramaKeyGenAuthentication) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *PanoramaKeyGenAuthentication) SetUsername(v string)`

SetUsername sets Username field to given value.


### GetPassword

`func (o *PanoramaKeyGenAuthentication) GetPassword() string`

GetPassword returns the Password field if non-nil, zero value otherwise.

### GetPasswordOk

`func (o *PanoramaKeyGenAuthentication) GetPasswordOk() (*string, bool)`

GetPasswordOk returns a tuple with the Password field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPassword

`func (o *PanoramaKeyGenAuthentication) SetPassword(v string)`

SetPassword sets Password field to given value.


### GetKeyTtl

`func (o *PanoramaKeyGenAuthentication) GetKeyTtl() int64`

GetKeyTtl returns the KeyTtl field if non-nil, zero value otherwise.

### GetKeyTtlOk

`func (o *PanoramaKeyGenAuthentication) GetKeyTtlOk() (*int64, bool)`

GetKeyTtlOk returns a tuple with the KeyTtl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetKeyTtl

`func (o *PanoramaKeyGenAuthentication) SetKeyTtl(v int64)`

SetKeyTtl sets KeyTtl field to given value.


### GetType

`func (o *PanoramaKeyGenAuthentication) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PanoramaKeyGenAuthentication) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PanoramaKeyGenAuthentication) SetType(v string)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


