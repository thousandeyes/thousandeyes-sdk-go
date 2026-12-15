# OpenTelemetryConnector

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | The unique ID of the resource. | [optional] [readonly]
**LastModifiedDate** | Pointer to **int64** | The date when the resource was last modified (Unix timestamp in milliseconds). | [optional] [readonly]
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] [readonly]
**Type** | [**OpenTelemetryConnectorType**](OpenTelemetryConnectorType.md) |  |
**Name** | **string** |  |
**Target** | **string** | The HTTPS ingestion URL. HTTP uses the complete URL without appending a path. gRPC requires a host and optional port, with no path. |
**Transport** | [**OpenTelemetryTransport**](OpenTelemetryTransport.md) |  |
**Authentication** | Pointer to [**OpenTelemetryConnectorAuthentication**](OpenTelemetryConnectorAuthentication.md) |  | [optional]
**Headers** | Pointer to [**[]Header**](Header.md) | Custom headers. Repeated names use separate entries; currently only the last value per case-insensitive name is sent. | [optional]

## Methods

### NewOpenTelemetryConnector

`func NewOpenTelemetryConnector(type_ OpenTelemetryConnectorType, name string, target string, transport OpenTelemetryTransport) *OpenTelemetryConnector`

NewOpenTelemetryConnector instantiates a new OpenTelemetryConnector object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOpenTelemetryConnectorWithDefaults

`func NewOpenTelemetryConnectorWithDefaults() *OpenTelemetryConnector`

NewOpenTelemetryConnectorWithDefaults instantiates a new OpenTelemetryConnector object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *OpenTelemetryConnector) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *OpenTelemetryConnector) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *OpenTelemetryConnector) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *OpenTelemetryConnector) HasId() bool`

HasId returns a boolean if a field has been set.


### GetLastModifiedDate

`func (o *OpenTelemetryConnector) GetLastModifiedDate() int64`

GetLastModifiedDate returns the LastModifiedDate field if non-nil, zero value otherwise.

### GetLastModifiedDateOk

`func (o *OpenTelemetryConnector) GetLastModifiedDateOk() (*int64, bool)`

GetLastModifiedDateOk returns a tuple with the LastModifiedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastModifiedDate

`func (o *OpenTelemetryConnector) SetLastModifiedDate(v int64)`

SetLastModifiedDate sets LastModifiedDate field to given value.

### HasLastModifiedDate

`func (o *OpenTelemetryConnector) HasLastModifiedDate() bool`

HasLastModifiedDate returns a boolean if a field has been set.


### GetLinks

`func (o *OpenTelemetryConnector) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *OpenTelemetryConnector) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *OpenTelemetryConnector) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *OpenTelemetryConnector) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetType

`func (o *OpenTelemetryConnector) GetType() OpenTelemetryConnectorType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *OpenTelemetryConnector) GetTypeOk() (*OpenTelemetryConnectorType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *OpenTelemetryConnector) SetType(v OpenTelemetryConnectorType)`

SetType sets Type field to given value.


### GetName

`func (o *OpenTelemetryConnector) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OpenTelemetryConnector) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OpenTelemetryConnector) SetName(v string)`

SetName sets Name field to given value.


### GetTarget

`func (o *OpenTelemetryConnector) GetTarget() string`

GetTarget returns the Target field if non-nil, zero value otherwise.

### GetTargetOk

`func (o *OpenTelemetryConnector) GetTargetOk() (*string, bool)`

GetTargetOk returns a tuple with the Target field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTarget

`func (o *OpenTelemetryConnector) SetTarget(v string)`

SetTarget sets Target field to given value.


### GetTransport

`func (o *OpenTelemetryConnector) GetTransport() OpenTelemetryTransport`

GetTransport returns the Transport field if non-nil, zero value otherwise.

### GetTransportOk

`func (o *OpenTelemetryConnector) GetTransportOk() (*OpenTelemetryTransport, bool)`

GetTransportOk returns a tuple with the Transport field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransport

`func (o *OpenTelemetryConnector) SetTransport(v OpenTelemetryTransport)`

SetTransport sets Transport field to given value.


### GetAuthentication

`func (o *OpenTelemetryConnector) GetAuthentication() OpenTelemetryConnectorAuthentication`

GetAuthentication returns the Authentication field if non-nil, zero value otherwise.

### GetAuthenticationOk

`func (o *OpenTelemetryConnector) GetAuthenticationOk() (*OpenTelemetryConnectorAuthentication, bool)`

GetAuthenticationOk returns a tuple with the Authentication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthentication

`func (o *OpenTelemetryConnector) SetAuthentication(v OpenTelemetryConnectorAuthentication)`

SetAuthentication sets Authentication field to given value.

### HasAuthentication

`func (o *OpenTelemetryConnector) HasAuthentication() bool`

HasAuthentication returns a boolean if a field has been set.


### GetHeaders

`func (o *OpenTelemetryConnector) GetHeaders() []Header`

GetHeaders returns the Headers field if non-nil, zero value otherwise.

### GetHeadersOk

`func (o *OpenTelemetryConnector) GetHeadersOk() ([]Header, bool)`

GetHeadersOk returns a tuple with the Headers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeaders

`func (o *OpenTelemetryConnector) SetHeaders(v []Header)`

SetHeaders sets Headers field to given value.

### HasHeaders

`func (o *OpenTelemetryConnector) HasHeaders() bool`

HasHeaders returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)
