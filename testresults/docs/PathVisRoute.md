# PathVisRoute

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PathId** | Pointer to **string** | Unique ID of path trace | [optional] [readonly] 
**Hops** | Pointer to [**[]PathVisHop**](PathVisHop.md) | Array of hop objects indicating each step in the traceroute | [optional] 

## Methods

### NewPathVisRoute

`func NewPathVisRoute() *PathVisRoute`

NewPathVisRoute instantiates a new PathVisRoute object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPathVisRouteWithDefaults

`func NewPathVisRouteWithDefaults() *PathVisRoute`

NewPathVisRouteWithDefaults instantiates a new PathVisRoute object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPathId

`func (o *PathVisRoute) GetPathId() string`

GetPathId returns the PathId field if non-nil, zero value otherwise.

### GetPathIdOk

`func (o *PathVisRoute) GetPathIdOk() (*string, bool)`

GetPathIdOk returns a tuple with the PathId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPathId

`func (o *PathVisRoute) SetPathId(v string)`

SetPathId sets PathId field to given value.

### HasPathId

`func (o *PathVisRoute) HasPathId() bool`

HasPathId returns a boolean if a field has been set.


### GetHops

`func (o *PathVisRoute) GetHops() []PathVisHop`

GetHops returns the Hops field if non-nil, zero value otherwise.

### GetHopsOk

`func (o *PathVisRoute) GetHopsOk() ([]PathVisHop, bool)`

GetHopsOk returns a tuple with the Hops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHops

`func (o *PathVisRoute) SetHops(v []PathVisHop)`

SetHops sets Hops field to given value.

### HasHops

`func (o *PathVisRoute) HasHops() bool`

HasHops returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


