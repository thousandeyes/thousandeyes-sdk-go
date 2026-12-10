# Page

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PageNum** | Pointer to **int32** | Page index | [optional] [readonly] 
**PageName** | Pointer to **string** | Meta title value for page visited | [optional] [readonly] 
**ComponentCount** | Pointer to **int32** | Number of components on target page | [optional] [readonly] 
**ErrorCount** | Pointer to **int32** | Number of errors encountered during page load | [optional] [readonly] 
**Duration** | Pointer to **float32** | Time spent on page in milliseconds | [optional] [readonly] 

## Methods

### NewPage

`func NewPage() *Page`

NewPage instantiates a new Page object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageWithDefaults

`func NewPageWithDefaults() *Page`

NewPageWithDefaults instantiates a new Page object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPageNum

`func (o *Page) GetPageNum() int32`

GetPageNum returns the PageNum field if non-nil, zero value otherwise.

### GetPageNumOk

`func (o *Page) GetPageNumOk() (*int32, bool)`

GetPageNumOk returns a tuple with the PageNum field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageNum

`func (o *Page) SetPageNum(v int32)`

SetPageNum sets PageNum field to given value.

### HasPageNum

`func (o *Page) HasPageNum() bool`

HasPageNum returns a boolean if a field has been set.


### GetPageName

`func (o *Page) GetPageName() string`

GetPageName returns the PageName field if non-nil, zero value otherwise.

### GetPageNameOk

`func (o *Page) GetPageNameOk() (*string, bool)`

GetPageNameOk returns a tuple with the PageName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPageName

`func (o *Page) SetPageName(v string)`

SetPageName sets PageName field to given value.

### HasPageName

`func (o *Page) HasPageName() bool`

HasPageName returns a boolean if a field has been set.


### GetComponentCount

`func (o *Page) GetComponentCount() int32`

GetComponentCount returns the ComponentCount field if non-nil, zero value otherwise.

### GetComponentCountOk

`func (o *Page) GetComponentCountOk() (*int32, bool)`

GetComponentCountOk returns a tuple with the ComponentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetComponentCount

`func (o *Page) SetComponentCount(v int32)`

SetComponentCount sets ComponentCount field to given value.

### HasComponentCount

`func (o *Page) HasComponentCount() bool`

HasComponentCount returns a boolean if a field has been set.


### GetErrorCount

`func (o *Page) GetErrorCount() int32`

GetErrorCount returns the ErrorCount field if non-nil, zero value otherwise.

### GetErrorCountOk

`func (o *Page) GetErrorCountOk() (*int32, bool)`

GetErrorCountOk returns a tuple with the ErrorCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetErrorCount

`func (o *Page) SetErrorCount(v int32)`

SetErrorCount sets ErrorCount field to given value.

### HasErrorCount

`func (o *Page) HasErrorCount() bool`

HasErrorCount returns a boolean if a field has been set.


### GetDuration

`func (o *Page) GetDuration() float32`

GetDuration returns the Duration field if non-nil, zero value otherwise.

### GetDurationOk

`func (o *Page) GetDurationOk() (*float32, bool)`

GetDurationOk returns a tuple with the Duration field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDuration

`func (o *Page) SetDuration(v float32)`

SetDuration sets Duration field to given value.

### HasDuration

`func (o *Page) HasDuration() bool`

HasDuration returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


