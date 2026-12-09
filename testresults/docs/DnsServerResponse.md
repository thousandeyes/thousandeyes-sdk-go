# DnsServerResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **int32** | DNS message ID. | [optional] [readonly] 
**Qr** | Pointer to [**DnsQr**](DnsQr.md) |  | [optional] 
**Opcode** | Pointer to [**DnsOpcode**](DnsOpcode.md) |  | [optional] 
**AuthoritativeAnswer** | Pointer to **bool** | DNS header AA flag. | [optional] [readonly] 
**Truncation** | Pointer to **bool** | DNS header TC flag. | [optional] [readonly] 
**RecursionDesired** | Pointer to **bool** | DNS header RD flag. | [optional] [readonly] 
**RecursionAvailable** | Pointer to **bool** | DNS header RA flag. | [optional] [readonly] 
**Zero** | Pointer to **bool** | DNS header Z flag. Reserved and expected to be false. | [optional] [readonly] 
**AuthenticData** | Pointer to **bool** | DNS header AD flag. | [optional] [readonly] 
**CheckingDisabled** | Pointer to **bool** | DNS header CD flag. | [optional] [readonly] 
**ResponseCode** | Pointer to [**DnsResponseCode**](DnsResponseCode.md) |  | [optional] 
**Question** | Pointer to [**[]DnsResourceRecord**](DnsResourceRecord.md) | Records in the DNS question section. | [optional] 
**Answer** | Pointer to [**[]DnsResourceRecord**](DnsResourceRecord.md) | Records in the DNS answer section. | [optional] 
**DnsResolver** | Pointer to **string** | DNS resolver that returned this response. | [optional] [readonly] 
**Timing** | Pointer to [**DnsTiming**](DnsTiming.md) |  | [optional] 
**Protocol** | Pointer to [**DnsMeasurementProtocol**](DnsMeasurementProtocol.md) |  | [optional] 

## Methods

### NewDnsServerResponse

`func NewDnsServerResponse() *DnsServerResponse`

NewDnsServerResponse instantiates a new DnsServerResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsServerResponseWithDefaults

`func NewDnsServerResponseWithDefaults() *DnsServerResponse`

NewDnsServerResponseWithDefaults instantiates a new DnsServerResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *DnsServerResponse) GetId() int32`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *DnsServerResponse) GetIdOk() (*int32, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *DnsServerResponse) SetId(v int32)`

SetId sets Id field to given value.

### HasId

`func (o *DnsServerResponse) HasId() bool`

HasId returns a boolean if a field has been set.


### GetQr

`func (o *DnsServerResponse) GetQr() DnsQr`

GetQr returns the Qr field if non-nil, zero value otherwise.

### GetQrOk

`func (o *DnsServerResponse) GetQrOk() (*DnsQr, bool)`

GetQrOk returns a tuple with the Qr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQr

`func (o *DnsServerResponse) SetQr(v DnsQr)`

SetQr sets Qr field to given value.

### HasQr

`func (o *DnsServerResponse) HasQr() bool`

HasQr returns a boolean if a field has been set.


### GetOpcode

`func (o *DnsServerResponse) GetOpcode() DnsOpcode`

GetOpcode returns the Opcode field if non-nil, zero value otherwise.

### GetOpcodeOk

`func (o *DnsServerResponse) GetOpcodeOk() (*DnsOpcode, bool)`

GetOpcodeOk returns a tuple with the Opcode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOpcode

`func (o *DnsServerResponse) SetOpcode(v DnsOpcode)`

SetOpcode sets Opcode field to given value.

### HasOpcode

`func (o *DnsServerResponse) HasOpcode() bool`

HasOpcode returns a boolean if a field has been set.


### GetAuthoritativeAnswer

`func (o *DnsServerResponse) GetAuthoritativeAnswer() bool`

GetAuthoritativeAnswer returns the AuthoritativeAnswer field if non-nil, zero value otherwise.

### GetAuthoritativeAnswerOk

`func (o *DnsServerResponse) GetAuthoritativeAnswerOk() (*bool, bool)`

GetAuthoritativeAnswerOk returns a tuple with the AuthoritativeAnswer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthoritativeAnswer

`func (o *DnsServerResponse) SetAuthoritativeAnswer(v bool)`

SetAuthoritativeAnswer sets AuthoritativeAnswer field to given value.

### HasAuthoritativeAnswer

`func (o *DnsServerResponse) HasAuthoritativeAnswer() bool`

HasAuthoritativeAnswer returns a boolean if a field has been set.


### GetTruncation

`func (o *DnsServerResponse) GetTruncation() bool`

GetTruncation returns the Truncation field if non-nil, zero value otherwise.

### GetTruncationOk

`func (o *DnsServerResponse) GetTruncationOk() (*bool, bool)`

GetTruncationOk returns a tuple with the Truncation field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTruncation

`func (o *DnsServerResponse) SetTruncation(v bool)`

SetTruncation sets Truncation field to given value.

### HasTruncation

`func (o *DnsServerResponse) HasTruncation() bool`

HasTruncation returns a boolean if a field has been set.


### GetRecursionDesired

`func (o *DnsServerResponse) GetRecursionDesired() bool`

GetRecursionDesired returns the RecursionDesired field if non-nil, zero value otherwise.

### GetRecursionDesiredOk

`func (o *DnsServerResponse) GetRecursionDesiredOk() (*bool, bool)`

GetRecursionDesiredOk returns a tuple with the RecursionDesired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecursionDesired

`func (o *DnsServerResponse) SetRecursionDesired(v bool)`

SetRecursionDesired sets RecursionDesired field to given value.

### HasRecursionDesired

`func (o *DnsServerResponse) HasRecursionDesired() bool`

HasRecursionDesired returns a boolean if a field has been set.


### GetRecursionAvailable

`func (o *DnsServerResponse) GetRecursionAvailable() bool`

GetRecursionAvailable returns the RecursionAvailable field if non-nil, zero value otherwise.

### GetRecursionAvailableOk

`func (o *DnsServerResponse) GetRecursionAvailableOk() (*bool, bool)`

GetRecursionAvailableOk returns a tuple with the RecursionAvailable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecursionAvailable

`func (o *DnsServerResponse) SetRecursionAvailable(v bool)`

SetRecursionAvailable sets RecursionAvailable field to given value.

### HasRecursionAvailable

`func (o *DnsServerResponse) HasRecursionAvailable() bool`

HasRecursionAvailable returns a boolean if a field has been set.


### GetZero

`func (o *DnsServerResponse) GetZero() bool`

GetZero returns the Zero field if non-nil, zero value otherwise.

### GetZeroOk

`func (o *DnsServerResponse) GetZeroOk() (*bool, bool)`

GetZeroOk returns a tuple with the Zero field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetZero

`func (o *DnsServerResponse) SetZero(v bool)`

SetZero sets Zero field to given value.

### HasZero

`func (o *DnsServerResponse) HasZero() bool`

HasZero returns a boolean if a field has been set.


### GetAuthenticData

`func (o *DnsServerResponse) GetAuthenticData() bool`

GetAuthenticData returns the AuthenticData field if non-nil, zero value otherwise.

### GetAuthenticDataOk

`func (o *DnsServerResponse) GetAuthenticDataOk() (*bool, bool)`

GetAuthenticDataOk returns a tuple with the AuthenticData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthenticData

`func (o *DnsServerResponse) SetAuthenticData(v bool)`

SetAuthenticData sets AuthenticData field to given value.

### HasAuthenticData

`func (o *DnsServerResponse) HasAuthenticData() bool`

HasAuthenticData returns a boolean if a field has been set.


### GetCheckingDisabled

`func (o *DnsServerResponse) GetCheckingDisabled() bool`

GetCheckingDisabled returns the CheckingDisabled field if non-nil, zero value otherwise.

### GetCheckingDisabledOk

`func (o *DnsServerResponse) GetCheckingDisabledOk() (*bool, bool)`

GetCheckingDisabledOk returns a tuple with the CheckingDisabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckingDisabled

`func (o *DnsServerResponse) SetCheckingDisabled(v bool)`

SetCheckingDisabled sets CheckingDisabled field to given value.

### HasCheckingDisabled

`func (o *DnsServerResponse) HasCheckingDisabled() bool`

HasCheckingDisabled returns a boolean if a field has been set.


### GetResponseCode

`func (o *DnsServerResponse) GetResponseCode() DnsResponseCode`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *DnsServerResponse) GetResponseCodeOk() (*DnsResponseCode, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *DnsServerResponse) SetResponseCode(v DnsResponseCode)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *DnsServerResponse) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetQuestion

`func (o *DnsServerResponse) GetQuestion() []DnsResourceRecord`

GetQuestion returns the Question field if non-nil, zero value otherwise.

### GetQuestionOk

`func (o *DnsServerResponse) GetQuestionOk() ([]DnsResourceRecord, bool)`

GetQuestionOk returns a tuple with the Question field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuestion

`func (o *DnsServerResponse) SetQuestion(v []DnsResourceRecord)`

SetQuestion sets Question field to given value.

### HasQuestion

`func (o *DnsServerResponse) HasQuestion() bool`

HasQuestion returns a boolean if a field has been set.


### GetAnswer

`func (o *DnsServerResponse) GetAnswer() []DnsResourceRecord`

GetAnswer returns the Answer field if non-nil, zero value otherwise.

### GetAnswerOk

`func (o *DnsServerResponse) GetAnswerOk() ([]DnsResourceRecord, bool)`

GetAnswerOk returns a tuple with the Answer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAnswer

`func (o *DnsServerResponse) SetAnswer(v []DnsResourceRecord)`

SetAnswer sets Answer field to given value.

### HasAnswer

`func (o *DnsServerResponse) HasAnswer() bool`

HasAnswer returns a boolean if a field has been set.


### GetDnsResolver

`func (o *DnsServerResponse) GetDnsResolver() string`

GetDnsResolver returns the DnsResolver field if non-nil, zero value otherwise.

### GetDnsResolverOk

`func (o *DnsServerResponse) GetDnsResolverOk() (*string, bool)`

GetDnsResolverOk returns a tuple with the DnsResolver field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsResolver

`func (o *DnsServerResponse) SetDnsResolver(v string)`

SetDnsResolver sets DnsResolver field to given value.

### HasDnsResolver

`func (o *DnsServerResponse) HasDnsResolver() bool`

HasDnsResolver returns a boolean if a field has been set.


### GetTiming

`func (o *DnsServerResponse) GetTiming() DnsTiming`

GetTiming returns the Timing field if non-nil, zero value otherwise.

### GetTimingOk

`func (o *DnsServerResponse) GetTimingOk() (*DnsTiming, bool)`

GetTimingOk returns a tuple with the Timing field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTiming

`func (o *DnsServerResponse) SetTiming(v DnsTiming)`

SetTiming sets Timing field to given value.

### HasTiming

`func (o *DnsServerResponse) HasTiming() bool`

HasTiming returns a boolean if a field has been set.


### GetProtocol

`func (o *DnsServerResponse) GetProtocol() DnsMeasurementProtocol`

GetProtocol returns the Protocol field if non-nil, zero value otherwise.

### GetProtocolOk

`func (o *DnsServerResponse) GetProtocolOk() (*DnsMeasurementProtocol, bool)`

GetProtocolOk returns a tuple with the Protocol field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProtocol

`func (o *DnsServerResponse) SetProtocol(v DnsMeasurementProtocol)`

SetProtocol sets Protocol field to given value.

### HasProtocol

`func (o *DnsServerResponse) HasProtocol() bool`

HasProtocol returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


