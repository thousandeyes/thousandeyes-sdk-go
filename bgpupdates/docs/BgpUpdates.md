# BgpUpdates

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Updates** | Pointer to [**[]BgpUpdate**](BgpUpdate.md) |  | [optional] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewBgpUpdates

`func NewBgpUpdates() *BgpUpdates`

NewBgpUpdates instantiates a new BgpUpdates object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpUpdatesWithDefaults

`func NewBgpUpdatesWithDefaults() *BgpUpdates`

NewBgpUpdatesWithDefaults instantiates a new BgpUpdates object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUpdates

`func (o *BgpUpdates) GetUpdates() []BgpUpdate`

GetUpdates returns the Updates field if non-nil, zero value otherwise.

### GetUpdatesOk

`func (o *BgpUpdates) GetUpdatesOk() ([]BgpUpdate, bool)`

GetUpdatesOk returns a tuple with the Updates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdates

`func (o *BgpUpdates) SetUpdates(v []BgpUpdate)`

SetUpdates sets Updates field to given value.

### HasUpdates

`func (o *BgpUpdates) HasUpdates() bool`

HasUpdates returns a boolean if a field has been set.


### GetLinks

`func (o *BgpUpdates) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BgpUpdates) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BgpUpdates) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BgpUpdates) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


