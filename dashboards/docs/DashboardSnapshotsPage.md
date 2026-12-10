# DashboardSnapshotsPage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Pages** | Pointer to **map[string]interface{}** |  | [optional] 
**DashboardSnapshots** | Pointer to [**[]ApiDashboardSnapshot**](ApiDashboardSnapshot.md) |  | [optional] 
**Links** | Pointer to [**PaginationLinks**](PaginationLinks.md) |  | [optional] 

## Methods

### NewDashboardSnapshotsPage

`func NewDashboardSnapshotsPage() *DashboardSnapshotsPage`

NewDashboardSnapshotsPage instantiates a new DashboardSnapshotsPage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardSnapshotsPageWithDefaults

`func NewDashboardSnapshotsPageWithDefaults() *DashboardSnapshotsPage`

NewDashboardSnapshotsPageWithDefaults instantiates a new DashboardSnapshotsPage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPages

`func (o *DashboardSnapshotsPage) GetPages() map[string]interface{}`

GetPages returns the Pages field if non-nil, zero value otherwise.

### GetPagesOk

`func (o *DashboardSnapshotsPage) GetPagesOk() (map[string]interface{}, bool)`

GetPagesOk returns a tuple with the Pages field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPages

`func (o *DashboardSnapshotsPage) SetPages(v map[string]interface{})`

SetPages sets Pages field to given value.

### HasPages

`func (o *DashboardSnapshotsPage) HasPages() bool`

HasPages returns a boolean if a field has been set.


### GetDashboardSnapshots

`func (o *DashboardSnapshotsPage) GetDashboardSnapshots() []ApiDashboardSnapshot`

GetDashboardSnapshots returns the DashboardSnapshots field if non-nil, zero value otherwise.

### GetDashboardSnapshotsOk

`func (o *DashboardSnapshotsPage) GetDashboardSnapshotsOk() ([]ApiDashboardSnapshot, bool)`

GetDashboardSnapshotsOk returns a tuple with the DashboardSnapshots field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDashboardSnapshots

`func (o *DashboardSnapshotsPage) SetDashboardSnapshots(v []ApiDashboardSnapshot)`

SetDashboardSnapshots sets DashboardSnapshots field to given value.

### HasDashboardSnapshots

`func (o *DashboardSnapshotsPage) HasDashboardSnapshots() bool`

HasDashboardSnapshots returns a boolean if a field has been set.


### GetLinks

`func (o *DashboardSnapshotsPage) GetLinks() PaginationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *DashboardSnapshotsPage) GetLinksOk() (*PaginationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *DashboardSnapshotsPage) SetLinks(v PaginationLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *DashboardSnapshotsPage) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


