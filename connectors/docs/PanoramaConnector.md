# PanoramaConnector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique ID of the Panorama connector. | [optional] [readonly] 
**Type** | **string** | Connector type. | 
**Name** | **string** | Name of the Panorama connector. | 
**Target** | **string** | URL of the Panorama instance. | 
**LastModifiedDate** | Pointer to **int64** | Time when the connector was last modified, in milliseconds since the Unix epoch. | [optional] [readonly] 
**Authentication** | [**PanoramaConnectorAuth**](PanoramaConnectorAuth.md) |  | 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewPanoramaConnector

`func NewPanoramaConnector(type_ string, name string, target string, authentication PanoramaConnectorAuth) *PanoramaConnector`

NewPanoramaConnector instantiates a new PanoramaConnector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPanoramaConnectorWithDefaults

`func NewPanoramaConnectorWithDefaults() *PanoramaConnector`

NewPanoramaConnectorWithDefaults instantiates a new PanoramaConnector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PanoramaConnector) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PanoramaConnector) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PanoramaConnector) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PanoramaConnector) HasId() bool`

HasId returns a boolean if a field has been set.


### GetType

`func (o *PanoramaConnector) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PanoramaConnector) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PanoramaConnector) SetType(v string)`

SetType sets Type field to given value.


### GetName

`func (o *PanoramaConnector) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *PanoramaConnector) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *PanoramaConnector) SetName(v string)`

SetName sets Name field to given value.


### GetTarget

`func (o *PanoramaConnector) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *PanoramaConnector) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *PanoramaConnector) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetLastModifiedDate

`func (o *PanoramaConnector) GetLastModifiedDate() int64`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *PanoramaConnector) GetLastModifiedDateOk() (*int64, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *PanoramaConnector) SetLastModifiedDate(v int64)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *PanoramaConnector) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.


### GetAuthentication

`func (o *PanoramaConnector) GetAuthentication() PanoramaConnectorAuth`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *PanoramaConnector) GetAuthenticationOk() (*PanoramaConnectorAuth, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *PanoramaConnector) SetAuthentication(v PanoramaConnectorAuth)`

SetAuthentication sets Authentication field to given value.


### GetLinks

`func (o *PanoramaConnector) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *PanoramaConnector) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *PanoramaConnector) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *PanoramaConnector) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


