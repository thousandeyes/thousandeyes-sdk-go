# ConjurConnector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Type** | [**ConnectorType**](ConnectorType.md) |  | 
**Name** | **string** |  | 
**Target** | **string** |  | 
**LastModifiedDate** | Pointer to **int64** | The date when the connector was last modified (Unix timestamp in milliseconds). | [optional] [readonly] 
**Account** | **string** |  | 
**Authentication** | [**ConjurHostAuthentication**](ConjurHostAuthentication.md) |  | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewConjurConnector

`func NewConjurConnector(type_ ConnectorType, name string, target string, account string, authentication ConjurHostAuthentication) *ConjurConnector`

NewConjurConnector instantiates a new ConjurConnector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewConjurConnectorWithDefaults

`func NewConjurConnectorWithDefaults() *ConjurConnector`

NewConjurConnectorWithDefaults instantiates a new ConjurConnector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ConjurConnector) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ConjurConnector) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ConjurConnector) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ConjurConnector) HasId() bool`

HasId returns a boolean if a field has been set.


### GetType

`func (o *ConjurConnector) GetType() ConnectorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *ConjurConnector) GetTypeOk() (*ConnectorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *ConjurConnector) SetType(v ConnectorType)`

SetType sets Type field to given value.


### GetName

`func (o *ConjurConnector) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ConjurConnector) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ConjurConnector) SetName(v string)`

SetName sets Name field to given value.


### GetTarget

`func (o *ConjurConnector) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *ConjurConnector) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *ConjurConnector) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetLastModifiedDate

`func (o *ConjurConnector) GetLastModifiedDate() int64`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *ConjurConnector) GetLastModifiedDateOk() (*int64, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *ConjurConnector) SetLastModifiedDate(v int64)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *ConjurConnector) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.


### GetAccount

`func (o *ConjurConnector) GetAccount() string`

GetAccount returns the Account field if non-nil, zero value otherwise.

### GetAccountOk

`func (o *ConjurConnector) GetAccountOk() (*string, bool)`

GetAccountOk returns a tuple with the Account field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccount

`func (o *ConjurConnector) SetAccount(v string)`

SetAccount sets Account field to given value.


### GetAuthentication

`func (o *ConjurConnector) GetAuthentication() ConjurHostAuthentication`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *ConjurConnector) GetAuthenticationOk() (*ConjurHostAuthentication, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *ConjurConnector) SetAuthentication(v ConjurHostAuthentication)`

SetAuthentication sets Authentication field to given value.


### GetLinks

`func (o *ConjurConnector) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *ConjurConnector) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *ConjurConnector) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *ConjurConnector) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


