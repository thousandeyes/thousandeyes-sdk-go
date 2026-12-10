# BgpTestRouteInformationResult

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Date** | Pointer to **time.Time** | Data point date UTC (ISO date-time format). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | Epoch time (seconds) indicating the start time of the round | [optional] [readonly] 
**Links** | Pointer to [**TestResultAppLinks**](TestResultAppLinks.md) |  | [optional] 
**Monitor** | Pointer to [**TestResultMonitor**](TestResultMonitor.md) |  | [optional] 
**PrefixId** | Pointer to **string** | Internally tracked prefix ID. | [optional] 
**Prefix** | Pointer to **string** | Prefix being tracked. | [optional] 
**IsActive** | Pointer to **bool** | Represents whether the route is active or inactive. An inactive route was an active route in the previous test round and is now superseded by another active (preferred) route. When requesting data for the test round in which a route change happened, both routes (active and inactive one) are included in the response. | [optional] 
**Hops** | Pointer to [**[]BgpHop**](BgpHop.md) |  | [optional] 

## Methods

### NewBgpTestRouteInformationResult

`func NewBgpTestRouteInformationResult() *BgpTestRouteInformationResult`

NewBgpTestRouteInformationResult instantiates a new BgpTestRouteInformationResult object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpTestRouteInformationResultWithDefaults

`func NewBgpTestRouteInformationResultWithDefaults() *BgpTestRouteInformationResult`

NewBgpTestRouteInformationResultWithDefaults instantiates a new BgpTestRouteInformationResult object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetDate

`func (o *BgpTestRouteInformationResult) GetDate() time.Time`

GetDate returns the Date field if non-nil, zero value otherwise.

### GetDateOk

`func (o *BgpTestRouteInformationResult) GetDateOk() (*time.Time, bool)`

GetDateOk returns a tuple with the Date field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDate

`func (o *BgpTestRouteInformationResult) SetDate(v time.Time)`

SetDate sets Date field to given value.

### HasDate

`func (o *BgpTestRouteInformationResult) HasDate() bool`

HasDate returns a boolean if a field has been set.


### GetRoundId

`func (o *BgpTestRouteInformationResult) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *BgpTestRouteInformationResult) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *BgpTestRouteInformationResult) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *BgpTestRouteInformationResult) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetLinks

`func (o *BgpTestRouteInformationResult) GetLinks() TestResultAppLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *BgpTestRouteInformationResult) GetLinksOk() (*TestResultAppLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *BgpTestRouteInformationResult) SetLinks(v TestResultAppLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *BgpTestRouteInformationResult) HasLinks() bool`

HasLinks returns a boolean if a field has been set.


### GetMonitor

`func (o *BgpTestRouteInformationResult) GetMonitor() TestResultMonitor`

GetMonitor returns the Monitor field if non-nil, zero value otherwise.

### GetMonitorOk

`func (o *BgpTestRouteInformationResult) GetMonitorOk() (*TestResultMonitor, bool)`

GetMonitorOk returns a tuple with the Monitor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitor

`func (o *BgpTestRouteInformationResult) SetMonitor(v TestResultMonitor)`

SetMonitor sets Monitor field to given value.

### HasMonitor

`func (o *BgpTestRouteInformationResult) HasMonitor() bool`

HasMonitor returns a boolean if a field has been set.


### GetPrefixId

`func (o *BgpTestRouteInformationResult) GetPrefixId() string`

GetPrefixId returns the PrefixId field if non-nil, zero value otherwise.

### GetPrefixIdOk

`func (o *BgpTestRouteInformationResult) GetPrefixIdOk() (*string, bool)`

GetPrefixIdOk returns a tuple with the PrefixId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefixId

`func (o *BgpTestRouteInformationResult) SetPrefixId(v string)`

SetPrefixId sets PrefixId field to given value.

### HasPrefixId

`func (o *BgpTestRouteInformationResult) HasPrefixId() bool`

HasPrefixId returns a boolean if a field has been set.


### GetPrefix

`func (o *BgpTestRouteInformationResult) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *BgpTestRouteInformationResult) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *BgpTestRouteInformationResult) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.

### HasPrefix

`func (o *BgpTestRouteInformationResult) HasPrefix() bool`

HasPrefix returns a boolean if a field has been set.


### GetIsActive

`func (o *BgpTestRouteInformationResult) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *BgpTestRouteInformationResult) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *BgpTestRouteInformationResult) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *BgpTestRouteInformationResult) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.


### GetHops

`func (o *BgpTestRouteInformationResult) GetHops() []BgpHop`

GetHops returns the Hops field if non-nil, zero value otherwise.

### GetHopsOk

`func (o *BgpTestRouteInformationResult) GetHopsOk() ([]BgpHop, bool)`

GetHopsOk returns a tuple with the Hops field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHops

`func (o *BgpTestRouteInformationResult) SetHops(v []BgpHop)`

SetHops sets Hops field to given value.

### HasHops

`func (o *BgpTestRouteInformationResult) HasHops() bool`

HasHops returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


