# DnsServerTestResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**StartTime** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**EndTime** | Pointer to **int32** | Epoch time (seconds) indicating the end time of the round | [optional] [readonly] 
**Agent** | Pointer to [**TestResultAgent**](TestResultAgent.md) |  | [optional] 
**ServerId** | Pointer to **string** | Internal ID of DNS server being tested | [optional] [readonly] 
**Server** | Pointer to **string** | Canonical name of server being tested | [optional] [readonly] 
**ResolutionTime** | Pointer to **int32** | How long it took to run the query against the serverow long it took to run the query against the server | [optional] [readonly] 
**ErrorDetails** | Pointer to **string** | Error details, if an error were encountered | [optional] [readonly] 
**Mappings** | Pointer to **string** | Final mappings returned from the request | [optional] [readonly] 

## Methods

### NewDnsServerTestResult

`func NewDnsServerTestResult() *DnsServerTestResult`

NewDnsServerTestResult instantiates a new DnsServerTestResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsServerTestResultWithDefaults

`func NewDnsServerTestResultWithDefaults() *DnsServerTestResult`

NewDnsServerTestResultWithDefaults instantiates a new DnsServerTestResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *DnsServerTestResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *DnsServerTestResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *DnsServerTestResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *DnsServerTestResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *DnsServerTestResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *DnsServerTestResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *DnsServerTestResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *DnsServerTestResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *DnsServerTestResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DnsServerTestResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DnsServerTestResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DnsServerTestResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetStartTime

`func (o *DnsServerTestResult) GetStartTime() int32`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *DnsServerTestResult) GetStartTimeOk() (*int32, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *DnsServerTestResult) SetStartTime(v int32)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *DnsServerTestResult) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetEndTime

`func (o *DnsServerTestResult) GetEndTime() int32`

GetEndTime returns the EndTime field if non-nil, zero value otherwise.

### GetEndTimeOk

`func (o *DnsServerTestResult) GetEndTimeOk() (*int32, bool)`

GetEndTimeOk returns a tuple with the EndTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndTime

`func (o *DnsServerTestResult) SetEndTime(v int32)`

SetEndTime sets EndTime field to given value.

### HasEndTime

`func (o *DnsServerTestResult) HasEndTime() bool`

HasEndTime returns a boolean if a field has been set.


### GetAgent

`func (o *DnsServerTestResult) GetAgent() TestResultAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *DnsServerTestResult) GetAgentOk() (*TestResultAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *DnsServerTestResult) SetAgent(v TestResultAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *DnsServerTestResult) HasAgent() bool`

HasAgent returns a boolean if a field has been set.


### GetServerId

`func (o *DnsServerTestResult) GetServerId() string`

GetServerId returns the ServerId field if non-nil, zero value otherwise.

### GetServerIdOk

`func (o *DnsServerTestResult) GetServerIdOk() (*string, bool)`

GetServerIdOk returns a tuple with the ServerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServerId

`func (o *DnsServerTestResult) SetServerId(v string)`

SetServerId sets ServerId field to given value.

### HasServerId

`func (o *DnsServerTestResult) HasServerId() bool`

HasServerId returns a boolean if a field has been set.


### GetServer

`func (o *DnsServerTestResult) GetServer() string`

GetServer returns the Server field if non-nil, zero value otherwise.

### GetServerOk

`func (o *DnsServerTestResult) GetServerOk() (*string, bool)`

GetServerOk returns a tuple with the Server field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetServer

`func (o *DnsServerTestResult) SetServer(v string)`

SetServer sets Server field to given value.

### HasServer

`func (o *DnsServerTestResult) HasServer() bool`

HasServer returns a boolean if a field has been set.


### GetResolutionTime

`func (o *DnsServerTestResult) GetResolutionTime() int32`

GetResolutionTime returns the ResolutionTime field if non-nil, zero value otherwise.

### GetResolutionTimeOk

`func (o *DnsServerTestResult) GetResolutionTimeOk() (*int32, bool)`

GetResolutionTimeOk returns a tuple with the ResolutionTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResolutionTime

`func (o *DnsServerTestResult) SetResolutionTime(v int32)`

SetResolutionTime sets ResolutionTime field to given value.

### HasResolutionTime

`func (o *DnsServerTestResult) HasResolutionTime() bool`

HasResolutionTime returns a boolean if a field has been set.


### GetErrorDetails

`func (o *DnsServerTestResult) GetErrorDetails() string`

GetErrorDetails returns the ErrorDetails field if non-nil, zero value otherwise.

### GetErrorDetailsOk

`func (o *DnsServerTestResult) GetErrorDetailsOk() (*string, bool)`

GetErrorDetailsOk returns a tuple with the ErrorDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorDetails

`func (o *DnsServerTestResult) SetErrorDetails(v string)`

SetErrorDetails sets ErrorDetails field to given value.

### HasErrorDetails

`func (o *DnsServerTestResult) HasErrorDetails() bool`

HasErrorDetails returns a boolean if a field has been set.


### GetMappings

`func (o *DnsServerTestResult) GetMappings() string`

GetMappings returns the Mappings field if non-nil, zero value otherwise.

### GetMappingsOk

`func (o *DnsServerTestResult) GetMappingsOk() (*string, bool)`

GetMappingsOk returns a tuple with the Mappings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMappings

`func (o *DnsServerTestResult) SetMappings(v string)`

SetMappings sets Mappings field to given value.

### HasMappings

`func (o *DnsServerTestResult) HasMappings() bool`

HasMappings returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


