# GenericConnector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] [readonly] 
**Type** | [**ConnectorType**](ConnectorType.md) |  | 
**Name** | **string** |  | 
**Target** | **string** |  | 
**LastModifiedDate** | Pointer to **int64** | The date when the connector was last modified (Unix timestamp in milliseconds). | [optional] [readonly] 
**Authentication** | Pointer to [**GenericConnectorAuth**](GenericConnectorAuth.md) |  | [optional] 
**Headers** | Pointer to [**[]Header**](Header.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewGenericConnector

`func NewGenericConnector(type_ ConnectorType, name string, target string) *GenericConnector`

NewGenericConnector instantiates a new GenericConnector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGenericConnectorWithDefaults

`func NewGenericConnectorWithDefaults() *GenericConnector`

NewGenericConnectorWithDefaults instantiates a new GenericConnector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *GenericConnector) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *GenericConnector) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *GenericConnector) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *GenericConnector) HasId() bool`

HasId returns a boolean if a field has been set.


### GetType

`func (o *GenericConnector) GetType() ConnectorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *GenericConnector) GetTypeOk() (*ConnectorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *GenericConnector) SetType(v ConnectorType)`

SetType sets Type field to given value.


### GetName

`func (o *GenericConnector) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *GenericConnector) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *GenericConnector) SetName(v string)`

SetName sets Name field to given value.


### GetTarget

`func (o *GenericConnector) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *GenericConnector) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *GenericConnector) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetLastModifiedDate

`func (o *GenericConnector) GetLastModifiedDate() int64`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *GenericConnector) GetLastModifiedDateOk() (*int64, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *GenericConnector) SetLastModifiedDate(v int64)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *GenericConnector) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.


### GetAuthentication

`func (o *GenericConnector) GetAuthentication() GenericConnectorAuth`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *GenericConnector) GetAuthenticationOk() (*GenericConnectorAuth, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *GenericConnector) SetAuthentication(v GenericConnectorAuth)`

SetAuthentication sets Authentication field to given value.

### HasAuthentication

`func (o *GenericConnector) HasAuthentication() bool`

HasAuthentication returns a boolean if a field has been set.


### GetHeaders

`func (o *GenericConnector) GetHeaders() []Header`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *GenericConnector) GetHeadersOk() ([]Header, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *GenericConnector) SetHeaders(v []Header)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *GenericConnector) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.


### GetLinks

`func (o *GenericConnector) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *GenericConnector) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *GenericConnector) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *GenericConnector) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


