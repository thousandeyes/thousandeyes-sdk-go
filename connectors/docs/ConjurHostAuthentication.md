# ConjurHostAuthentication

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HostId** | **string** |  | 
**ApiKey** | **string** |  | 
**Type** | [**AuthenticationType**](AuthenticationType.md) |  | 

## Methods

### NewConjurHostAuthentication

`func NewConjurHostAuthentication(hostId string, apiKey string, type_ AuthenticationType) *ConjurHostAuthentication`

NewConjurHostAuthentication instantiates a new ConjurHostAuthentication object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConjurHostAuthenticationWithDefaults

`func NewConjurHostAuthenticationWithDefaults() *ConjurHostAuthentication`

NewConjurHostAuthenticationWithDefaults instantiates a new ConjurHostAuthentication object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHostId

`func (o *ConjurHostAuthentication) GetHostId() string`

GetHostId returns the HostId field if non-nil, zero value otherwise.

### GetHostIdOk

`func (o *ConjurHostAuthentication) GetHostIdOk() (*string, bool)`

GetHostIdOk returns a tuple with the HostId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostId

`func (o *ConjurHostAuthentication) SetHostId(v string)`

SetHostId sets HostId field to given value.


### GetApiKey

`func (o *ConjurHostAuthentication) GetApiKey() string`

GetApiKey returns the ApiKey field if non-nil, zero value otherwise.

### GetApiKeyOk

`func (o *ConjurHostAuthentication) GetApiKeyOk() (*string, bool)`

GetApiKeyOk returns a tuple with the ApiKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiKey

`func (o *ConjurHostAuthentication) SetApiKey(v string)`

SetApiKey sets ApiKey field to given value.


### GetType

`func (o *ConjurHostAuthentication) GetType() AuthenticationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConjurHostAuthentication) GetTypeOk() (*AuthenticationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConjurHostAuthentication) SetType(v AuthenticationType)`

SetType sets Type field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


