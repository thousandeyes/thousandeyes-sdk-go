# Labels

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Labels** | Pointer to [**[]LabelResponse**](LabelResponse.md) |  | [optional] 
**Links** | Pointer to [**PaginationNextAndSelfLink**](PaginationNextAndSelfLink.md) |  | [optional] 

## Methods

### NewLabels

`func NewLabels() *Labels`

NewLabels instantiates a new Labels object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewLabelsWithDefaults

`func NewLabelsWithDefaults() *Labels`

NewLabelsWithDefaults instantiates a new Labels object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetLabels

`func (o *Labels) GetLabels() []LabelResponse`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *Labels) GetLabelsOk() ([]LabelResponse, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *Labels) SetLabels(v []LabelResponse)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *Labels) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetLinks

`func (o *Labels) GetLinks() PaginationNextAndSelfLink`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Labels) GetLinksOk() (*PaginationNextAndSelfLink, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Labels) SetLinks(v PaginationNextAndSelfLink)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Labels) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


