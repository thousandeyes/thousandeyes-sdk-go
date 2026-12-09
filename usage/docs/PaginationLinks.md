# PaginationLinks

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Previous** | Pointer to [**Link**](Link.md) |  | [optional] 
**Next** | Pointer to [**Link**](Link.md) |  | [optional] 
**Self** | Pointer to [**Link**](Link.md) |  | [optional] 

## Methods

### NewPaginationLinks

`func NewPaginationLinks() *PaginationLinks`

NewPaginationLinks instantiates a new PaginationLinks object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaginationLinksWithDefaults

`func NewPaginationLinksWithDefaults() *PaginationLinks`

NewPaginationLinksWithDefaults instantiates a new PaginationLinks object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrevious

`func (o *PaginationLinks) GetPrevious() Link`

GetPrevious returns the Previous field if non-nil, zero value otherwise.

### GetPreviousOk

`func (o *PaginationLinks) GetPreviousOk() (*Link, bool)`

GetPreviousOk returns a tuple with the Previous field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrevious

`func (o *PaginationLinks) SetPrevious(v Link)`

SetPrevious sets Previous field to given value.

### HasPrevious

`func (o *PaginationLinks) HasPrevious() bool`

HasPrevious returns a boolean if a field has been set.


### GetNext

`func (o *PaginationLinks) GetNext() Link`

GetNext returns the Next field if non-nil, zero value otherwise.

### GetNextOk

`func (o *PaginationLinks) GetNextOk() (*Link, bool)`

GetNextOk returns a tuple with the Next field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNext

`func (o *PaginationLinks) SetNext(v Link)`

SetNext sets Next field to given value.

### HasNext

`func (o *PaginationLinks) HasNext() bool`

HasNext returns a boolean if a field has been set.


### GetSelf

`func (o *PaginationLinks) GetSelf() Link`

GetSelf returns the Self field if non-nil, zero value otherwise.

### GetSelfOk

`func (o *PaginationLinks) GetSelfOk() (*Link, bool)`

GetSelfOk returns a tuple with the Self field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelf

`func (o *PaginationLinks) SetSelf(v Link)`

SetSelf sets Self field to given value.

### HasSelf

`func (o *PaginationLinks) HasSelf() bool`

HasSelf returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


