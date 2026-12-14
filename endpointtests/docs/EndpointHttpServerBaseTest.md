# EndpointHttpServerBaseTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AuthType** | Pointer to [**EndpointTestAuthType**](EndpointTestAuthType.md) |  | [optional] [default to "none"]
**HasPathTraceInSession** | Pointer to **bool** | Enables \&quot;in session\&quot; path trace. When enabled, this option initiates a TCP session with the target server and sends path trace packets within the established TCP session. | [optional] 
**HttpTimeLimit** | Pointer to **int32** | Maximum amount of time in milliseconds the agents wait before a request times out. | [optional] [default to 5000]
**Protocol** | Pointer to [**EndpointTestProtocol**](EndpointTestProtocol.md) |  | [optional] [default to "icmp"]
**Username** | Pointer to **string** | Username for Basic/NTLM authentication. | [optional] 
**SslVersionId** | Pointer to [**TestSslVersionId**](TestSslVersionId.md) |  | [optional] [default to "0"]
**TcpProbeMode** | Pointer to [**TestProbeModeResponse**](TestProbeModeResponse.md) |  | [optional] [default to "auto"]
**VerifyCertificate** | Pointer to **bool** | Flag indicating if a certificate should be verified. | [optional] [default to true]
**Url** | Pointer to **string** | The test target URL. | [optional] 

## Methods

### NewEndpointHttpServerBaseTest

`func NewEndpointHttpServerBaseTest() *EndpointHttpServerBaseTest`

NewEndpointHttpServerBaseTest instantiates a new EndpointHttpServerBaseTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEndpointHttpServerBaseTestWithDefaults

`func NewEndpointHttpServerBaseTestWithDefaults() *EndpointHttpServerBaseTest`

NewEndpointHttpServerBaseTestWithDefaults instantiates a new EndpointHttpServerBaseTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAuthType

`func (o *EndpointHttpServerBaseTest) GetAuthType() EndpointTestAuthType`

GetAuthType returns the AuthType field if non-nil, zero value otherwise.

### GetAuthTypeOk

`func (o *EndpointHttpServerBaseTest) GetAuthTypeOk() (*EndpointTestAuthType, bool)`

GetAuthTypeOk returns a tuple with the AuthType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthType

`func (o *EndpointHttpServerBaseTest) SetAuthType(v EndpointTestAuthType)`

SetAuthType sets AuthType field to given value.

### HasAuthType

`func (o *EndpointHttpServerBaseTest) HasAuthType() bool`

HasAuthType returns a boolean if a field has been set.


### GetHasPathTraceInSession

`func (o *EndpointHttpServerBaseTest) GetHasPathTraceInSession() bool`

GetHasPathTraceInSession returns the HasPathTraceInSession field if non-nil, zero value otherwise.

### GetHasPathTraceInSessionOk

`func (o *EndpointHttpServerBaseTest) GetHasPathTraceInSessionOk() (*bool, bool)`

GetHasPathTraceInSessionOk returns a tuple with the HasPathTraceInSession field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasPathTraceInSession

`func (o *EndpointHttpServerBaseTest) SetHasPathTraceInSession(v bool)`

SetHasPathTraceInSession sets HasPathTraceInSession field to given value.

### HasHasPathTraceInSession

`func (o *EndpointHttpServerBaseTest) HasHasPathTraceInSession() bool`

HasHasPathTraceInSession returns a boolean if a field has been set.


### GetHttpTimeLimit

`func (o *EndpointHttpServerBaseTest) GetHttpTimeLimit() int32`

GetHttpTimeLimit returns the HttpTimeLimit field if non-nil, zero value otherwise.

### GetHttpTimeLimitOk

`func (o *EndpointHttpServerBaseTest) GetHttpTimeLimitOk() (*int32, bool)`

GetHttpTimeLimitOk returns a tuple with the HttpTimeLimit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpTimeLimit

`func (o *EndpointHttpServerBaseTest) SetHttpTimeLimit(v int32)`

SetHttpTimeLimit sets HttpTimeLimit field to given value.

### HasHttpTimeLimit

`func (o *EndpointHttpServerBaseTest) HasHttpTimeLimit() bool`

HasHttpTimeLimit returns a boolean if a field has been set.


### GetProtocol

`func (o *EndpointHttpServerBaseTest) GetProtocol() EndpointTestProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *EndpointHttpServerBaseTest) GetProtocolOk() (*EndpointTestProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *EndpointHttpServerBaseTest) SetProtocol(v EndpointTestProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *EndpointHttpServerBaseTest) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.


### GetUsername

`func (o *EndpointHttpServerBaseTest) GetUsername() string`

GetUsername returns the Username field if non-nil, zero value otherwise.

### GetUsernameOk

`func (o *EndpointHttpServerBaseTest) GetUsernameOk() (*string, bool)`

GetUsernameOk returns a tuple with the Username field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUsername

`func (o *EndpointHttpServerBaseTest) SetUsername(v string)`

SetUsername sets Username field to given value.

### HasUsername

`func (o *EndpointHttpServerBaseTest) HasUsername() bool`

HasUsername returns a boolean if a field has been set.


### GetSslVersionId

`func (o *EndpointHttpServerBaseTest) GetSslVersionId() TestSslVersionId`

GetSslVersionId returns the SslVersionId field if non-nil, zero value otherwise.

### GetSslVersionIdOk

`func (o *EndpointHttpServerBaseTest) GetSslVersionIdOk() (*TestSslVersionId, bool)`

GetSslVersionIdOk returns a tuple with the SslVersionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSslVersionId

`func (o *EndpointHttpServerBaseTest) SetSslVersionId(v TestSslVersionId)`

SetSslVersionId sets SslVersionId field to given value.

### HasSslVersionId

`func (o *EndpointHttpServerBaseTest) HasSslVersionId() bool`

HasSslVersionId returns a boolean if a field has been set.


### GetTcpProbeMode

`func (o *EndpointHttpServerBaseTest) GetTcpProbeMode() TestProbeModeResponse`

GetTcpProbeMode returns the TcpProbeMode field if non-nil, zero value otherwise.

### GetTcpProbeModeOk

`func (o *EndpointHttpServerBaseTest) GetTcpProbeModeOk() (*TestProbeModeResponse, bool)`

GetTcpProbeModeOk returns a tuple with the TcpProbeMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTcpProbeMode

`func (o *EndpointHttpServerBaseTest) SetTcpProbeMode(v TestProbeModeResponse)`

SetTcpProbeMode sets TcpProbeMode field to given value.

### HasTcpProbeMode

`func (o *EndpointHttpServerBaseTest) HasTcpProbeMode() bool`

HasTcpProbeMode returns a boolean if a field has been set.


### GetVerifyCertificate

`func (o *EndpointHttpServerBaseTest) GetVerifyCertificate() bool`

GetVerifyCertificate returns the VerifyCertificate field if non-nil, zero value otherwise.

### GetVerifyCertificateOk

`func (o *EndpointHttpServerBaseTest) GetVerifyCertificateOk() (*bool, bool)`

GetVerifyCertificateOk returns a tuple with the VerifyCertificate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyCertificate

`func (o *EndpointHttpServerBaseTest) SetVerifyCertificate(v bool)`

SetVerifyCertificate sets VerifyCertificate field to given value.

### HasVerifyCertificate

`func (o *EndpointHttpServerBaseTest) HasVerifyCertificate() bool`

HasVerifyCertificate returns a boolean if a field has been set.


### GetUrl

`func (o *EndpointHttpServerBaseTest) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *EndpointHttpServerBaseTest) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *EndpointHttpServerBaseTest) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *EndpointHttpServerBaseTest) HasUrl() bool`

HasUrl returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


