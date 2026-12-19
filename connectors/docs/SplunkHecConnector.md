# SplunkHecConnector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique ID of the resource. | [optional] [readonly]
**LastModifiedDate** | Pointer to **int64** | The date when the resource was last modified (Unix timestamp in milliseconds). | [optional] [readonly]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] [readonly]
**Type** | [**SplunkHecConnectorType**](SplunkHecConnectorType.md) |  |
**Name** | **string** |  |
**Target** | **string** | The HTTPS HEC ingestion URL. |
**Authentication** | [**SplunkHecTokenAuthentication**](SplunkHecTokenAuthentication.md) |  |
**Source** | Pointer to **string** | The event source. Defaults to ThousandEyesOTel. | [optional]
**SourceType** | Pointer to **string** | The event source type. Defaults to ThousandEyesOTel. | [optional]
**Index** | Pointer to **string** | The destination index. | [optional]

## Methods

### NewSplunkHecConnector

`func NewSplunkHecConnector(type_ SplunkHecConnectorType, name string, target string, authentication SplunkHecTokenAuthentication) *SplunkHecConnector`

NewSplunkHecConnector instantiates a new SplunkHecConnector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSplunkHecConnectorWithDefaults

`func NewSplunkHecConnectorWithDefaults() *SplunkHecConnector`

NewSplunkHecConnectorWithDefaults instantiates a new SplunkHecConnector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SplunkHecConnector) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SplunkHecConnector) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SplunkHecConnector) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SplunkHecConnector) HasId() bool`

HasId returns a boolean if a field has been set.


### GetLastModifiedDate

`func (o *SplunkHecConnector) GetLastModifiedDate() int64`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *SplunkHecConnector) GetLastModifiedDateOk() (*int64, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *SplunkHecConnector) SetLastModifiedDate(v int64)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *SplunkHecConnector) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.


### GetLinks

`func (o *SplunkHecConnector) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SplunkHecConnector) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SplunkHecConnector) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SplunkHecConnector) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *SplunkHecConnector) GetType() SplunkHecConnectorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *SplunkHecConnector) GetTypeOk() (*SplunkHecConnectorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *SplunkHecConnector) SetType(v SplunkHecConnectorType)`

SetType sets Type field to given value.


### GetName

`func (o *SplunkHecConnector) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *SplunkHecConnector) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *SplunkHecConnector) SetName(v string)`

SetName sets Name field to given value.


### GetTarget

`func (o *SplunkHecConnector) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *SplunkHecConnector) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *SplunkHecConnector) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetAuthentication

`func (o *SplunkHecConnector) GetAuthentication() SplunkHecTokenAuthentication`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *SplunkHecConnector) GetAuthenticationOk() (*SplunkHecTokenAuthentication, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *SplunkHecConnector) SetAuthentication(v SplunkHecTokenAuthentication)`

SetAuthentication sets Authentication field to given value.


### GetSource

`func (o *SplunkHecConnector) GetSource() string`

GetSource returns the Source field if non-nil, zero value otherwise.

### GetSourceOk

`func (o *SplunkHecConnector) GetSourceOk() (*string, bool)`

GetSourceOk returns a tuple with the Source field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSource

`func (o *SplunkHecConnector) SetSource(v string)`

SetSource sets Source field to given value.

### HasSource

`func (o *SplunkHecConnector) HasSource() bool`

HasSource returns a boolean if a field has been set.


### GetSourceType

`func (o *SplunkHecConnector) GetSourceType() string`

GetSourceType returns the SourceType field if non-nil, zero value otherwise.

### GetSourceTypeOk

`func (o *SplunkHecConnector) GetSourceTypeOk() (*string, bool)`

GetSourceTypeOk returns a tuple with the SourceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceType

`func (o *SplunkHecConnector) SetSourceType(v string)`

SetSourceType sets SourceType field to given value.

### HasSourceType

`func (o *SplunkHecConnector) HasSourceType() bool`

HasSourceType returns a boolean if a field has been set.


### GetIndex

`func (o *SplunkHecConnector) GetIndex() string`

GetIndex returns the Index field if non-nil, zero value otherwise.

### GetIndexOk

`func (o *SplunkHecConnector) GetIndexOk() (*string, bool)`

GetIndexOk returns a tuple with the Index field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIndex

`func (o *SplunkHecConnector) SetIndex(v string)`

SetIndex sets Index field to given value.

### HasIndex

`func (o *SplunkHecConnector) HasIndex() bool`

HasIndex returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
