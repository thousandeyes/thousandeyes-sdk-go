# BgpUpdate

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Prefix** | **string** | IP prefix in CIDR notation. | 
**OriginAs** | **NullableInt64** | Origin autonomous system (AS) number. Null when the update has no origin AS, including withdrawals. | 
**AsPath** | **[]int64** | AS path for the update. Empty when the update does not carry a path, including withdrawals. | 
**Communities** | **[]string** | BGP communities attached to the update. Empty when the update does not carry communities, including withdrawals. | 
**RpkiStatus** | [**BgpRpkiStatus**](BgpRpkiStatus.md) | RPKI validation status for the update, using the validation states defined in RFC 6811, Section 2. Returns NotAvailable when the update has no RPKI state, including withdrawals. | 
**UpdateType** | [**BgpUpdateType**](BgpUpdateType.md) | Type of BGP update. | 
**MonitorId** | Pointer to **string** | BGP monitor ID that observed the update. Returned by default and omitted when &#x60;expand&#x3D;monitor&#x60; is requested. | [optional] 
**Monitor** | Pointer to [**BgpMonitor**](BgpMonitor.md) | BGP monitor that observed the update. Returned when &#x60;expand&#x3D;monitor&#x60; is requested and replaces &#x60;monitorId&#x60;. | [optional] 
**Timestamp** | **time.Time** | Date and time when the update was observed. | 

## Methods

### NewBgpUpdate

`func NewBgpUpdate(prefix string, originAs utils.NullableInt64, asPath []int64, communities []string, rpkiStatus BgpRpkiStatus, updateType BgpUpdateType, timestamp time.Time) *BgpUpdate`

NewBgpUpdate instantiates a new BgpUpdate object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewBgpUpdateWithDefaults

`func NewBgpUpdateWithDefaults() *BgpUpdate`

NewBgpUpdateWithDefaults instantiates a new BgpUpdate object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPrefix

`func (o *BgpUpdate) GetPrefix() string`

GetPrefix returns the Prefix field if non-nil, zero value otherwise.

### GetPrefixOk

`func (o *BgpUpdate) GetPrefixOk() (*string, bool)`

GetPrefixOk returns a tuple with the Prefix field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPrefix

`func (o *BgpUpdate) SetPrefix(v string)`

SetPrefix sets Prefix field to given value.


### GetOriginAs

`func (o *BgpUpdate) GetOriginAs() int64`

GetOriginAs returns the OriginAs field if non-nil, zero value otherwise.

### GetOriginAsOk

`func (o *BgpUpdate) GetOriginAsOk() (*int64, bool)`

GetOriginAsOk returns a tuple with the OriginAs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOriginAs

`func (o *BgpUpdate) SetOriginAs(v int64)`

SetOriginAs sets OriginAs field to given value.


### GetAsPath

`func (o *BgpUpdate) GetAsPath() []int64`

GetAsPath returns the AsPath field if non-nil, zero value otherwise.

### GetAsPathOk

`func (o *BgpUpdate) GetAsPathOk() ([]int64, bool)`

GetAsPathOk returns a tuple with the AsPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAsPath

`func (o *BgpUpdate) SetAsPath(v []int64)`

SetAsPath sets AsPath field to given value.


### GetCommunities

`func (o *BgpUpdate) GetCommunities() []string`

GetCommunities returns the Communities field if non-nil, zero value otherwise.

### GetCommunitiesOk

`func (o *BgpUpdate) GetCommunitiesOk() ([]string, bool)`

GetCommunitiesOk returns a tuple with the Communities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommunities

`func (o *BgpUpdate) SetCommunities(v []string)`

SetCommunities sets Communities field to given value.


### GetRpkiStatus

`func (o *BgpUpdate) GetRpkiStatus() BgpRpkiStatus`

GetRpkiStatus returns the RpkiStatus field if non-nil, zero value otherwise.

### GetRpkiStatusOk

`func (o *BgpUpdate) GetRpkiStatusOk() (*BgpRpkiStatus, bool)`

GetRpkiStatusOk returns a tuple with the RpkiStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRpkiStatus

`func (o *BgpUpdate) SetRpkiStatus(v BgpRpkiStatus)`

SetRpkiStatus sets RpkiStatus field to given value.


### GetUpdateType

`func (o *BgpUpdate) GetUpdateType() BgpUpdateType`

GetUpdateType returns the UpdateType field if non-nil, zero value otherwise.

### GetUpdateTypeOk

`func (o *BgpUpdate) GetUpdateTypeOk() (*BgpUpdateType, bool)`

GetUpdateTypeOk returns a tuple with the UpdateType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdateType

`func (o *BgpUpdate) SetUpdateType(v BgpUpdateType)`

SetUpdateType sets UpdateType field to given value.


### GetMonitorId

`func (o *BgpUpdate) GetMonitorId() string`

GetMonitorId returns the MonitorId field if non-nil, zero value otherwise.

### GetMonitorIdOk

`func (o *BgpUpdate) GetMonitorIdOk() (*string, bool)`

GetMonitorIdOk returns a tuple with the MonitorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitorId

`func (o *BgpUpdate) SetMonitorId(v string)`

SetMonitorId sets MonitorId field to given value.

### HasMonitorId

`func (o *BgpUpdate) HasMonitorId() bool`

HasMonitorId returns a boolean if a field has been set.


### GetMonitor

`func (o *BgpUpdate) GetMonitor() BgpMonitor`

GetMonitor returns the Monitor field if non-nil, zero value otherwise.

### GetMonitorOk

`func (o *BgpUpdate) GetMonitorOk() (*BgpMonitor, bool)`

GetMonitorOk returns a tuple with the Monitor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitor

`func (o *BgpUpdate) SetMonitor(v BgpMonitor)`

SetMonitor sets Monitor field to given value.

### HasMonitor

`func (o *BgpUpdate) HasMonitor() bool`

HasMonitor returns a boolean if a field has been set.


### GetTimestamp

`func (o *BgpUpdate) GetTimestamp() time.Time`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *BgpUpdate) GetTimestampOk() (*time.Time, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *BgpUpdate) SetTimestamp(v time.Time)`

SetTimestamp sets Timestamp field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


