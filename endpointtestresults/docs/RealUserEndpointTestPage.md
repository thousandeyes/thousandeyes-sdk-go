# RealUserEndpointTestPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PageId** | Pointer to **string** | Web page ID. The page ID is unique only within an endpoint real user test. | [optional] [readonly] 
**PageTitle** | Pointer to **string** | Web page title. | [optional] [readonly] 
**PageUrl** | Pointer to **string** | Web page url | [optional] [readonly] 
**LoadDate** | Pointer to **time.Time** | UTC date when page load started (ISO date-time format). | [optional] [readonly] 
**ResponseCode** | Pointer to **int32** | HTTP response code. | [optional] [readonly] 
**PageTimings** | Pointer to [**RealUserEndpointTestPageTimings**](RealUserEndpointTestPageTimings.md) |  | [optional] 

## Methods

### NewRealUserEndpointTestPage

`func NewRealUserEndpointTestPage() *RealUserEndpointTestPage`

NewRealUserEndpointTestPage instantiates a new RealUserEndpointTestPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRealUserEndpointTestPageWithDefaults

`func NewRealUserEndpointTestPageWithDefaults() *RealUserEndpointTestPage`

NewRealUserEndpointTestPageWithDefaults instantiates a new RealUserEndpointTestPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPageId

`func (o *RealUserEndpointTestPage) GetPageId() string`

GetPageId returns the PageId field if non-nil, zero value otherwise.

### GetPageIdOk

`func (o *RealUserEndpointTestPage) GetPageIdOk() (*string, bool)`

GetPageIdOk returns a tuple with the PageId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageId

`func (o *RealUserEndpointTestPage) SetPageId(v string)`

SetPageId sets PageId field to given value.

### HasPageId

`func (o *RealUserEndpointTestPage) HasPageId() bool`

HasPageId returns a boolean if a field has been set.


### GetPageTitle

`func (o *RealUserEndpointTestPage) GetPageTitle() string`

GetPageTitle returns the PageTitle field if non-nil, zero value otherwise.

### GetPageTitleOk

`func (o *RealUserEndpointTestPage) GetPageTitleOk() (*string, bool)`

GetPageTitleOk returns a tuple with the PageTitle field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTitle

`func (o *RealUserEndpointTestPage) SetPageTitle(v string)`

SetPageTitle sets PageTitle field to given value.

### HasPageTitle

`func (o *RealUserEndpointTestPage) HasPageTitle() bool`

HasPageTitle returns a boolean if a field has been set.


### GetPageUrl

`func (o *RealUserEndpointTestPage) GetPageUrl() string`

GetPageUrl returns the PageUrl field if non-nil, zero value otherwise.

### GetPageUrlOk

`func (o *RealUserEndpointTestPage) GetPageUrlOk() (*string, bool)`

GetPageUrlOk returns a tuple with the PageUrl field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageUrl

`func (o *RealUserEndpointTestPage) SetPageUrl(v string)`

SetPageUrl sets PageUrl field to given value.

### HasPageUrl

`func (o *RealUserEndpointTestPage) HasPageUrl() bool`

HasPageUrl returns a boolean if a field has been set.


### GetLoadDate

`func (o *RealUserEndpointTestPage) GetLoadDate() time.Time`

GetLoadDate returns the LoadDate field if non-nil, zero value otherwise.

### GetLoadDateOk

`func (o *RealUserEndpointTestPage) GetLoadDateOk() (*time.Time, bool)`

GetLoadDateOk returns a tuple with the LoadDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLoadDate

`func (o *RealUserEndpointTestPage) SetLoadDate(v time.Time)`

SetLoadDate sets LoadDate field to given value.

### HasLoadDate

`func (o *RealUserEndpointTestPage) HasLoadDate() bool`

HasLoadDate returns a boolean if a field has been set.


### GetResponseCode

`func (o *RealUserEndpointTestPage) GetResponseCode() int32`

GetResponseCode returns the ResponseCode field if non-nil, zero value otherwise.

### GetResponseCodeOk

`func (o *RealUserEndpointTestPage) GetResponseCodeOk() (*int32, bool)`

GetResponseCodeOk returns a tuple with the ResponseCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseCode

`func (o *RealUserEndpointTestPage) SetResponseCode(v int32)`

SetResponseCode sets ResponseCode field to given value.

### HasResponseCode

`func (o *RealUserEndpointTestPage) HasResponseCode() bool`

HasResponseCode returns a boolean if a field has been set.


### GetPageTimings

`func (o *RealUserEndpointTestPage) GetPageTimings() RealUserEndpointTestPageTimings`

GetPageTimings returns the PageTimings field if non-nil, zero value otherwise.

### GetPageTimingsOk

`func (o *RealUserEndpointTestPage) GetPageTimingsOk() (*RealUserEndpointTestPageTimings, bool)`

GetPageTimingsOk returns a tuple with the PageTimings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageTimings

`func (o *RealUserEndpointTestPage) SetPageTimings(v RealUserEndpointTestPageTimings)`

SetPageTimings sets PageTimings field to given value.

### HasPageTimings

`func (o *RealUserEndpointTestPage) HasPageTimings() bool`

HasPageTimings returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


