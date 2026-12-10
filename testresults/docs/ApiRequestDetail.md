# ApiRequestDetail

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ApiCallTime** | Pointer to **float32** | Total time specific to the API call. | [optional] 
**AssertErrorCount** | Pointer to **int32** | Count of assertion errors. | [optional] 
**BlockedTime** | Pointer to **float32** | Time to establish a socket connection for this request. | [optional] 
**ConnectTime** | Pointer to **float32** | Time to establish a TCP connection. | [optional] 
**Completion** | Pointer to **float32** | 100 if the request responded with no assertion errors, otherwise 0. | [optional] 
**DnsTime** | Pointer to **float32** | Time for the agent to perform a DNS resolution of the hostname in the URL. | [optional] 
**Name** | Pointer to **string** | Name of the API step. | [optional] 
**ProcessingTime** | Pointer to **float32** | Time for the agent to process the API step, including the waitTimeMs delay specified in the post request options. | [optional] 
**ReceiveTime** | Pointer to **float32** | Time to receive the response from the server. | [optional] 
**ResponseTime** | Pointer to **float32** | Time for server to send the response. | [optional] 
**SendTime** | Pointer to **float32** | Time to send the request. | [optional] 
**StepNumber** | Pointer to **int32** | Index of the API step within requests, starting at 1. | [optional] 
**StepTime** | Pointer to **float32** | Total time for an API step, including API call time and processing time. | [optional] 
**StepType** | Pointer to [**ApiRequestStepType**](ApiRequestStepType.md) |  | [optional] 
**Url** | Pointer to **string** | URL of request | [optional] 
**WaitTime** | Pointer to **float32** | Total time between when the agent completes sending the HTTP request to the web server and when the agent receives the first byte of the response from the web server. | [optional] 
**Assertions** | Pointer to [**[]ApiRequestDetailAssertion**](ApiRequestDetailAssertion.md) |  | [optional] 

## Methods

### NewApiRequestDetail

`func NewApiRequestDetail() *ApiRequestDetail`

NewApiRequestDetail instantiates a new ApiRequestDetail object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiRequestDetailWithDefaults

`func NewApiRequestDetailWithDefaults() *ApiRequestDetail`

NewApiRequestDetailWithDefaults instantiates a new ApiRequestDetail object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetApiCallTime

`func (o *ApiRequestDetail) GetApiCallTime() float32`

GetApiCallTime returns the ApiCallTime field if non-nil, zero value otherwise.

### GetApiCallTimeOk

`func (o *ApiRequestDetail) GetApiCallTimeOk() (*float32, bool)`

GetApiCallTimeOk returns a tuple with the ApiCallTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApiCallTime

`func (o *ApiRequestDetail) SetApiCallTime(v float32)`

SetApiCallTime sets ApiCallTime field to given value.

### HasApiCallTime

`func (o *ApiRequestDetail) HasApiCallTime() bool`

HasApiCallTime returns a boolean if a field has been set.


### GetAssertErrorCount

`func (o *ApiRequestDetail) GetAssertErrorCount() int32`

GetAssertErrorCount returns the AssertErrorCount field if non-nil, zero value otherwise.

### GetAssertErrorCountOk

`func (o *ApiRequestDetail) GetAssertErrorCountOk() (*int32, bool)`

GetAssertErrorCountOk returns a tuple with the AssertErrorCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssertErrorCount

`func (o *ApiRequestDetail) SetAssertErrorCount(v int32)`

SetAssertErrorCount sets AssertErrorCount field to given value.

### HasAssertErrorCount

`func (o *ApiRequestDetail) HasAssertErrorCount() bool`

HasAssertErrorCount returns a boolean if a field has been set.


### GetBlockedTime

`func (o *ApiRequestDetail) GetBlockedTime() float32`

GetBlockedTime returns the BlockedTime field if non-nil, zero value otherwise.

### GetBlockedTimeOk

`func (o *ApiRequestDetail) GetBlockedTimeOk() (*float32, bool)`

GetBlockedTimeOk returns a tuple with the BlockedTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBlockedTime

`func (o *ApiRequestDetail) SetBlockedTime(v float32)`

SetBlockedTime sets BlockedTime field to given value.

### HasBlockedTime

`func (o *ApiRequestDetail) HasBlockedTime() bool`

HasBlockedTime returns a boolean if a field has been set.


### GetConnectTime

`func (o *ApiRequestDetail) GetConnectTime() float32`

GetConnectTime returns the ConnectTime field if non-nil, zero value otherwise.

### GetConnectTimeOk

`func (o *ApiRequestDetail) GetConnectTimeOk() (*float32, bool)`

GetConnectTimeOk returns a tuple with the ConnectTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConnectTime

`func (o *ApiRequestDetail) SetConnectTime(v float32)`

SetConnectTime sets ConnectTime field to given value.

### HasConnectTime

`func (o *ApiRequestDetail) HasConnectTime() bool`

HasConnectTime returns a boolean if a field has been set.


### GetCompletion

`func (o *ApiRequestDetail) GetCompletion() float32`

GetCompletion returns the Completion field if non-nil, zero value otherwise.

### GetCompletionOk

`func (o *ApiRequestDetail) GetCompletionOk() (*float32, bool)`

GetCompletionOk returns a tuple with the Completion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompletion

`func (o *ApiRequestDetail) SetCompletion(v float32)`

SetCompletion sets Completion field to given value.

### HasCompletion

`func (o *ApiRequestDetail) HasCompletion() bool`

HasCompletion returns a boolean if a field has been set.


### GetDnsTime

`func (o *ApiRequestDetail) GetDnsTime() float32`

GetDnsTime returns the DnsTime field if non-nil, zero value otherwise.

### GetDnsTimeOk

`func (o *ApiRequestDetail) GetDnsTimeOk() (*float32, bool)`

GetDnsTimeOk returns a tuple with the DnsTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDnsTime

`func (o *ApiRequestDetail) SetDnsTime(v float32)`

SetDnsTime sets DnsTime field to given value.

### HasDnsTime

`func (o *ApiRequestDetail) HasDnsTime() bool`

HasDnsTime returns a boolean if a field has been set.


### GetName

`func (o *ApiRequestDetail) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *ApiRequestDetail) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *ApiRequestDetail) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *ApiRequestDetail) HasName() bool`

HasName returns a boolean if a field has been set.


### GetProcessingTime

`func (o *ApiRequestDetail) GetProcessingTime() float32`

GetProcessingTime returns the ProcessingTime field if non-nil, zero value otherwise.

### GetProcessingTimeOk

`func (o *ApiRequestDetail) GetProcessingTimeOk() (*float32, bool)`

GetProcessingTimeOk returns a tuple with the ProcessingTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessingTime

`func (o *ApiRequestDetail) SetProcessingTime(v float32)`

SetProcessingTime sets ProcessingTime field to given value.

### HasProcessingTime

`func (o *ApiRequestDetail) HasProcessingTime() bool`

HasProcessingTime returns a boolean if a field has been set.


### GetReceiveTime

`func (o *ApiRequestDetail) GetReceiveTime() float32`

GetReceiveTime returns the ReceiveTime field if non-nil, zero value otherwise.

### GetReceiveTimeOk

`func (o *ApiRequestDetail) GetReceiveTimeOk() (*float32, bool)`

GetReceiveTimeOk returns a tuple with the ReceiveTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReceiveTime

`func (o *ApiRequestDetail) SetReceiveTime(v float32)`

SetReceiveTime sets ReceiveTime field to given value.

### HasReceiveTime

`func (o *ApiRequestDetail) HasReceiveTime() bool`

HasReceiveTime returns a boolean if a field has been set.


### GetResponseTime

`func (o *ApiRequestDetail) GetResponseTime() float32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *ApiRequestDetail) GetResponseTimeOk() (*float32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *ApiRequestDetail) SetResponseTime(v float32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *ApiRequestDetail) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetSendTime

`func (o *ApiRequestDetail) GetSendTime() float32`

GetSendTime returns the SendTime field if non-nil, zero value otherwise.

### GetSendTimeOk

`func (o *ApiRequestDetail) GetSendTimeOk() (*float32, bool)`

GetSendTimeOk returns a tuple with the SendTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSendTime

`func (o *ApiRequestDetail) SetSendTime(v float32)`

SetSendTime sets SendTime field to given value.

### HasSendTime

`func (o *ApiRequestDetail) HasSendTime() bool`

HasSendTime returns a boolean if a field has been set.


### GetStepNumber

`func (o *ApiRequestDetail) GetStepNumber() int32`

GetStepNumber returns the StepNumber field if non-nil, zero value otherwise.

### GetStepNumberOk

`func (o *ApiRequestDetail) GetStepNumberOk() (*int32, bool)`

GetStepNumberOk returns a tuple with the StepNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepNumber

`func (o *ApiRequestDetail) SetStepNumber(v int32)`

SetStepNumber sets StepNumber field to given value.

### HasStepNumber

`func (o *ApiRequestDetail) HasStepNumber() bool`

HasStepNumber returns a boolean if a field has been set.


### GetStepTime

`func (o *ApiRequestDetail) GetStepTime() float32`

GetStepTime returns the StepTime field if non-nil, zero value otherwise.

### GetStepTimeOk

`func (o *ApiRequestDetail) GetStepTimeOk() (*float32, bool)`

GetStepTimeOk returns a tuple with the StepTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepTime

`func (o *ApiRequestDetail) SetStepTime(v float32)`

SetStepTime sets StepTime field to given value.

### HasStepTime

`func (o *ApiRequestDetail) HasStepTime() bool`

HasStepTime returns a boolean if a field has been set.


### GetStepType

`func (o *ApiRequestDetail) GetStepType() ApiRequestStepType`

GetStepType returns the StepType field if non-nil, zero value otherwise.

### GetStepTypeOk

`func (o *ApiRequestDetail) GetStepTypeOk() (*ApiRequestStepType, bool)`

GetStepTypeOk returns a tuple with the StepType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStepType

`func (o *ApiRequestDetail) SetStepType(v ApiRequestStepType)`

SetStepType sets StepType field to given value.

### HasStepType

`func (o *ApiRequestDetail) HasStepType() bool`

HasStepType returns a boolean if a field has been set.


### GetUrl

`func (o *ApiRequestDetail) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *ApiRequestDetail) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *ApiRequestDetail) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *ApiRequestDetail) HasUrl() bool`

HasUrl returns a boolean if a field has been set.


### GetWaitTime

`func (o *ApiRequestDetail) GetWaitTime() float32`

GetWaitTime returns the WaitTime field if non-nil, zero value otherwise.

### GetWaitTimeOk

`func (o *ApiRequestDetail) GetWaitTimeOk() (*float32, bool)`

GetWaitTimeOk returns a tuple with the WaitTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetWaitTime

`func (o *ApiRequestDetail) SetWaitTime(v float32)`

SetWaitTime sets WaitTime field to given value.

### HasWaitTime

`func (o *ApiRequestDetail) HasWaitTime() bool`

HasWaitTime returns a boolean if a field has been set.


### GetAssertions

`func (o *ApiRequestDetail) GetAssertions() []ApiRequestDetailAssertion`

GetAssertions returns the Assertions field if non-nil, zero value otherwise.

### GetAssertionsOk

`func (o *ApiRequestDetail) GetAssertionsOk() ([]ApiRequestDetailAssertion, bool)`

GetAssertionsOk returns a tuple with the Assertions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssertions

`func (o *ApiRequestDetail) SetAssertions(v []ApiRequestDetailAssertion)`

SetAssertions sets Assertions field to given value.

### HasAssertions

`func (o *ApiRequestDetail) HasAssertions() bool`

HasAssertions returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


