# Events

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Aid** | Pointer to **string** | A unique identifier associated with your account group. You can retrieve your &#x60;AccountGroupId&#x60; from the &#x60;/account-groups&#x60; endpoint. | [optional] 
**StartDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;startDate&#x60; parameter,  the client will also receive the &#x60;startDate&#x60; field indicating the UTC start date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**EndDate** | Pointer to **time.Time** | (Optional) When passing &#x60;window&#x60; or &#x60;endDate&#x60; parameter,  the client will also receive the &#x60;endDate&#x60; field indicating the UTC end date of the data&#39;s time range being retrieved  (ISO date-time format). | [optional] [readonly] 
**Events** | Pointer to [**[]Event**](Event.md) |  | [optional] 
**Links** | Pointer to [**PaginationNextAndSelfLinks**](PaginationNextAndSelfLinks.md) |  | [optional] 

## Methods

### NewEvents

`func NewEvents() *Events`

NewEvents instantiates a new Events object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventsWithDefaults

`func NewEventsWithDefaults() *Events`

NewEventsWithDefaults instantiates a new Events object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAid

`func (o *Events) GetAid() string`

GetAid returns the Aid field if non-nil, zero value otherwise.

### GetAidOk

`func (o *Events) GetAidOk() (*string, bool)`

GetAidOk returns a tuple with the Aid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAid

`func (o *Events) SetAid(v string)`

SetAid sets Aid field to given value.

### HasAid

`func (o *Events) HasAid() bool`

HasAid returns a boolean if a field has been set.


### GetStartDate

`func (o *Events) GetStartDate() time.Time`

GetStartDate returns the StartDate field if non-nil, zero value otherwise.

### GetStartDateOk

`func (o *Events) GetStartDateOk() (*time.Time, bool)`

GetStartDateOk returns a tuple with the StartDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartDate

`func (o *Events) SetStartDate(v time.Time)`

SetStartDate sets StartDate field to given value.

### HasStartDate

`func (o *Events) HasStartDate() bool`

HasStartDate returns a boolean if a field has been set.


### GetEndDate

`func (o *Events) GetEndDate() time.Time`

GetEndDate returns the EndDate field if non-nil, zero value otherwise.

### GetEndDateOk

`func (o *Events) GetEndDateOk() (*time.Time, bool)`

GetEndDateOk returns a tuple with the EndDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndDate

`func (o *Events) SetEndDate(v time.Time)`

SetEndDate sets EndDate field to given value.

### HasEndDate

`func (o *Events) HasEndDate() bool`

HasEndDate returns a boolean if a field has been set.


### GetEvents

`func (o *Events) GetEvents() []Event`

GetEvents returns the Events field if non-nil, zero value otherwise.

### GetEventsOk

`func (o *Events) GetEventsOk() ([]Event, bool)`

GetEventsOk returns a tuple with the Events field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEvents

`func (o *Events) SetEvents(v []Event)`

SetEvents sets Events field to given value.

### HasEvents

`func (o *Events) HasEvents() bool`

HasEvents returns a boolean if a field has been set.


### GetLinks

`func (o *Events) GetLinks() PaginationNextAndSelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Events) GetLinksOk() (*PaginationNextAndSelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Events) SetLinks(v PaginationNextAndSelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Events) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


