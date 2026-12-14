# RealUserEndpointTestPageResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PageId** | Pointer to **string** | Web page ID. The page ID is unique only within an endpoint real user test. | [optional] [readonly] 
**PageTitle** | Pointer to **string** | Web page title. | [optional] [readonly] 
**PageUrl** | Pointer to **string** | Web page url | [optional] [readonly] 
**LoadDate** | Pointer to **time.Time** | UTC date when page load started (ISO date-time format). | [optional] [readonly] 
**ResponseCode** | Pointer to **int32** | HTTP response code. | [optional] [readonly] 
**PageTimings** | Pointer to [**RealUserEndpointTestPageTimings**](RealUserEndpointTestPageTimings.md) |  | [optional] 
**AgentId** | Pointer to **string** | Unique ID of endpoint agent, from &#x60;/endpoint/agents&#x60; endpoint. | [optional] [readonly] 
**Id** | Pointer to **string** | Endpoint real user test ID. Each endpoint real user test occurrence has a unique ID. | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round. | [optional] [readonly] 
**ResponseTime** | Pointer to **int32** | HTTP server response in milliseconds. | [optional] [readonly] 
**SystemMetrics** | Pointer to [**SystemMetrics**](SystemMetrics.md) |  | [optional] 

## Methods

### NewRealUserEndpointTestPageResult

`func NewRealUserEndpointTestPageResult() *RealUserEndpointTestPageResult`

NewRealUserEndpointTestPageResult instantiates a new RealUserEndpointTestPageResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestPageResultWithDefaults

`func NewRealUserEndpointTestPageResultWithDefaults() *RealUserEndpointTestPageResult`

NewRealUserEndpointTestPageResultWithDefaults instantiates a new RealUserEndpointTestPageResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPageId

`func (o *RealUserEndpointTestPageResult) GetPageId() string`

GetPageId returns the PageId field if non-nil, zero value otherwise.

### GetPageIdOk

`func (o *RealUserEndpointTestPageResult) GetPageIdOk() (*string, bool)`

GetPageIdOk returns a tuple with the PageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageId

`func (o *RealUserEndpointTestPageResult) SetPageId(v string)`

SetPageId sets PageId field to given value.

### HasPageId

`func (o *RealUserEndpointTestPageResult) HasPageId() bool`

HasPageId returns a boolean if a field has been set.


### GetPageTitle

`func (o *RealUserEndpointTestPageResult) GetPageTitle() string`

GetPageTitle returns the PageTitle field if non-nil, zero value otherwise.

### GetPageTitleOk

`func (o *RealUserEndpointTestPageResult) GetPageTitleOk() (*string, bool)`

GetPageTitleOk returns a tuple with the PageTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTitle

`func (o *RealUserEndpointTestPageResult) SetPageTitle(v string)`

SetPageTitle sets PageTitle field to given value.

### HasPageTitle

`func (o *RealUserEndpointTestPageResult) HasPageTitle() bool`

HasPageTitle returns a boolean if a field has been set.


### GetPageUrl

`func (o *RealUserEndpointTestPageResult) GetPageUrl() string`

GetPageUrl returns the PageUrl field if non-nil, zero value otherwise.

### GetPageUrlOk

`func (o *RealUserEndpointTestPageResult) GetPageUrlOk() (*string, bool)`

GetPageUrlOk returns a tuple with the PageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageUrl

`func (o *RealUserEndpointTestPageResult) SetPageUrl(v string)`

SetPageUrl sets PageUrl field to given value.

### HasPageUrl

`func (o *RealUserEndpointTestPageResult) HasPageUrl() bool`

HasPageUrl returns a boolean if a field has been set.


### GetLoadDate

`func (o *RealUserEndpointTestPageResult) GetLoadDate() time.Time`

GetLoadDate returns the LoadDate field if non-nil, zero value otherwise.

### GetLoadDateOk

`func (o *RealUserEndpointTestPageResult) GetLoadDateOk() (*time.Time, bool)`

GetLoadDateOk returns a tuple with the LoadDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoadDate

`func (o *RealUserEndpointTestPageResult) SetLoadDate(v time.Time)`

SetLoadDate sets LoadDate field to given value.

### HasLoadDate

`func (o *RealUserEndpointTestPageResult) HasLoadDate() bool`

HasLoadDate returns a boolean if a field has been set.


### GetResponseCode

`func (o *RealUserEndpointTestPageResult) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *RealUserEndpointTestPageResult) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *RealUserEndpointTestPageResult) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *RealUserEndpointTestPageResult) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetPageTimings

`func (o *RealUserEndpointTestPageResult) GetPageTimings() RealUserEndpointTestPageTimings`

GetPageTimings returns the PageTimings field if non-nil, zero value otherwise.

### GetPageTimingsOk

`func (o *RealUserEndpointTestPageResult) GetPageTimingsOk() (*RealUserEndpointTestPageTimings, bool)`

GetPageTimingsOk returns a tuple with the PageTimings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTimings

`func (o *RealUserEndpointTestPageResult) SetPageTimings(v RealUserEndpointTestPageTimings)`

SetPageTimings sets PageTimings field to given value.

### HasPageTimings

`func (o *RealUserEndpointTestPageResult) HasPageTimings() bool`

HasPageTimings returns a boolean if a field has been set.


### GetAgentId

`func (o *RealUserEndpointTestPageResult) GetAgentId() string`

GetAgentId returns the AgentId field if non-nil, zero value otherwise.

### GetAgentIdOk

`func (o *RealUserEndpointTestPageResult) GetAgentIdOk() (*string, bool)`

GetAgentIdOk returns a tuple with the AgentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgentId

`func (o *RealUserEndpointTestPageResult) SetAgentId(v string)`

SetAgentId sets AgentId field to given value.

### HasAgentId

`func (o *RealUserEndpointTestPageResult) HasAgentId() bool`

HasAgentId returns a boolean if a field has been set.


### GetId

`func (o *RealUserEndpointTestPageResult) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *RealUserEndpointTestPageResult) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *RealUserEndpointTestPageResult) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *RealUserEndpointTestPageResult) HasId() bool`

HasId returns a boolean if a field has been set.


### GetRoundId

`func (o *RealUserEndpointTestPageResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *RealUserEndpointTestPageResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *RealUserEndpointTestPageResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *RealUserEndpointTestPageResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetResponseTime

`func (o *RealUserEndpointTestPageResult) GetResponseTime() int32`

GetResponseTime returns the ResponseTime field if non-nil, zero value otherwise.

### GetResponseTimeOk

`func (o *RealUserEndpointTestPageResult) GetResponseTimeOk() (*int32, bool)`

GetResponseTimeOk returns a tuple with the ResponseTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseTime

`func (o *RealUserEndpointTestPageResult) SetResponseTime(v int32)`

SetResponseTime sets ResponseTime field to given value.

### HasResponseTime

`func (o *RealUserEndpointTestPageResult) HasResponseTime() bool`

HasResponseTime returns a boolean if a field has been set.


### GetSystemMetrics

`func (o *RealUserEndpointTestPageResult) GetSystemMetrics() SystemMetrics`

GetSystemMetrics returns the SystemMetrics field if non-nil, zero value otherwise.

### GetSystemMetricsOk

`func (o *RealUserEndpointTestPageResult) GetSystemMetricsOk() (*SystemMetrics, bool)`

GetSystemMetricsOk returns a tuple with the SystemMetrics field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSystemMetrics

`func (o *RealUserEndpointTestPageResult) SetSystemMetrics(v SystemMetrics)`

SetSystemMetrics sets SystemMetrics field to given value.

### HasSystemMetrics

`func (o *RealUserEndpointTestPageResult) HasSystemMetrics() bool`

HasSystemMetrics returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


