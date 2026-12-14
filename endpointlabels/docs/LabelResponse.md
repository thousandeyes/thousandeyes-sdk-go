# LabelResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Label identifier. | [optional] [readonly] 
**Name** | Pointer to **string** | The label name. | [optional] 
**Color** | Pointer to **string** | UI color | [optional] 
**MatchType** | Pointer to [**MatchType**](MatchType.md) |  | [optional] 
**Filters** | Pointer to [**[]Filter**](Filter.md) | The filters combined using the matchType to determine the label&#39;s match. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewLabelResponse

`func NewLabelResponse() *LabelResponse`

NewLabelResponse instantiates a new LabelResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLabelResponseWithDefaults

`func NewLabelResponseWithDefaults() *LabelResponse`

NewLabelResponseWithDefaults instantiates a new LabelResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *LabelResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *LabelResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *LabelResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *LabelResponse) HasId() bool`

HasId returns a boolean if a field has been set.


### GetName

`func (o *LabelResponse) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *LabelResponse) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *LabelResponse) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *LabelResponse) HasName() bool`

HasName returns a boolean if a field has been set.


### GetColor

`func (o *LabelResponse) GetColor() string`

GetColor returns the Color field if non-nil, zero value otherwise.

### GetColorOk

`func (o *LabelResponse) GetColorOk() (*string, bool)`

GetColorOk returns a tuple with the Color field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetColor

`func (o *LabelResponse) SetColor(v string)`

SetColor sets Color field to given value.

### HasColor

`func (o *LabelResponse) HasColor() bool`

HasColor returns a boolean if a field has been set.


### GetMatchType

`func (o *LabelResponse) GetMatchType() MatchType`

GetMatchType returns the MatchType field if non-nil, zero value otherwise.

### GetMatchTypeOk

`func (o *LabelResponse) GetMatchTypeOk() (*MatchType, bool)`

GetMatchTypeOk returns a tuple with the MatchType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMatchType

`func (o *LabelResponse) SetMatchType(v MatchType)`

SetMatchType sets MatchType field to given value.

### HasMatchType

`func (o *LabelResponse) HasMatchType() bool`

HasMatchType returns a boolean if a field has been set.


### GetFilters

`func (o *LabelResponse) GetFilters() []Filter`

GetFilters returns the Filters field if non-nil, zero value otherwise.

### GetFiltersOk

`func (o *LabelResponse) GetFiltersOk() ([]Filter, bool)`

GetFiltersOk returns a tuple with the Filters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFilters

`func (o *LabelResponse) SetFilters(v []Filter)`

SetFilters sets Filters field to given value.

### HasFilters

`func (o *LabelResponse) HasFilters() bool`

HasFilters returns a boolean if a field has been set.


### GetLinks

`func (o *LabelResponse) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *LabelResponse) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *LabelResponse) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *LabelResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


