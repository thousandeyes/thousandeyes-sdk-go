# SnapshotResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Snapshot ID. | [optional] 
**StartRoundId** | Pointer to **int32** | The start time of the test snapshot, represented in epoch time format (in seconds). | [optional] [readonly] 
**EndRoundId** | Pointer to **int32** | The end time of the test snapshot, represented in epoch time format (in seconds). | [optional] [readonly] 
**RoundId** | Pointer to **int32** | The selected time of the test snapshot, represented in epoch time format (in seconds). | [optional] [readonly] 
**ShareDate** | Pointer to **time.Time** | The date when the test snapshot was created in UTC time, formatted in ISO date-time. | [optional] 
**SourceTestId** | Pointer to **string** | Snapshot test ID. | [optional] 
**TestId** | Pointer to **string** | Snapshot test ID. | [optional] 
**Uid** | Pointer to **string** | User ID. | [optional] 
**DisplayName** | Pointer to **string** | Snapshot title. | [optional] 
**ExtraParams** | Pointer to **string** | Extra parameters. | [optional] 
**Test** | Pointer to [**SnapshotTest**](SnapshotTest.md) |  | [optional] 
**Links** | Pointer to [**SnapshotLinks**](SnapshotLinks.md) |  | [optional] 

## Methods

### NewSnapshotResponse

`func NewSnapshotResponse() *SnapshotResponse`

NewSnapshotResponse instantiates a new SnapshotResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSnapshotResponseWithDefaults

`func NewSnapshotResponseWithDefaults() *SnapshotResponse`

NewSnapshotResponseWithDefaults instantiates a new SnapshotResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SnapshotResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SnapshotResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SnapshotResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SnapshotResponse) HasId() bool`

HasId returns a boolean if a field has been set.


### GetStartRoundId

`func (o *SnapshotResponse) GetStartRoundId() int32`

GetStartRoundId returns the StartRoundId field if non-nil, zero value otherwise.

### GetStartRoundIdOk

`func (o *SnapshotResponse) GetStartRoundIdOk() (*int32, bool)`

GetStartRoundIdOk returns a tuple with the StartRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartRoundId

`func (o *SnapshotResponse) SetStartRoundId(v int32)`

SetStartRoundId sets StartRoundId field to given value.

### HasStartRoundId

`func (o *SnapshotResponse) HasStartRoundId() bool`

HasStartRoundId returns a boolean if a field has been set.


### GetEndRoundId

`func (o *SnapshotResponse) GetEndRoundId() int32`

GetEndRoundId returns the EndRoundId field if non-nil, zero value otherwise.

### GetEndRoundIdOk

`func (o *SnapshotResponse) GetEndRoundIdOk() (*int32, bool)`

GetEndRoundIdOk returns a tuple with the EndRoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndRoundId

`func (o *SnapshotResponse) SetEndRoundId(v int32)`

SetEndRoundId sets EndRoundId field to given value.

### HasEndRoundId

`func (o *SnapshotResponse) HasEndRoundId() bool`

HasEndRoundId returns a boolean if a field has been set.


### GetRoundId

`func (o *SnapshotResponse) GetRoundId() int32`

GetRoundId returns the RoundId field if non-nil, zero value otherwise.

### GetRoundIdOk

`func (o *SnapshotResponse) GetRoundIdOk() (*int32, bool)`

GetRoundIdOk returns a tuple with the RoundId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoundId

`func (o *SnapshotResponse) SetRoundId(v int32)`

SetRoundId sets RoundId field to given value.

### HasRoundId

`func (o *SnapshotResponse) HasRoundId() bool`

HasRoundId returns a boolean if a field has been set.


### GetShareDate

`func (o *SnapshotResponse) GetShareDate() time.Time`

GetShareDate returns the ShareDate field if non-nil, zero value otherwise.

### GetShareDateOk

`func (o *SnapshotResponse) GetShareDateOk() (*time.Time, bool)`

GetShareDateOk returns a tuple with the ShareDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShareDate

`func (o *SnapshotResponse) SetShareDate(v time.Time)`

SetShareDate sets ShareDate field to given value.

### HasShareDate

`func (o *SnapshotResponse) HasShareDate() bool`

HasShareDate returns a boolean if a field has been set.


### GetSourceTestId

`func (o *SnapshotResponse) GetSourceTestId() string`

GetSourceTestId returns the SourceTestId field if non-nil, zero value otherwise.

### GetSourceTestIdOk

`func (o *SnapshotResponse) GetSourceTestIdOk() (*string, bool)`

GetSourceTestIdOk returns a tuple with the SourceTestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSourceTestId

`func (o *SnapshotResponse) SetSourceTestId(v string)`

SetSourceTestId sets SourceTestId field to given value.

### HasSourceTestId

`func (o *SnapshotResponse) HasSourceTestId() bool`

HasSourceTestId returns a boolean if a field has been set.


### GetTestId

`func (o *SnapshotResponse) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *SnapshotResponse) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *SnapshotResponse) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *SnapshotResponse) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetUid

`func (o *SnapshotResponse) GetUid() string`

GetUid returns the Uid field if non-nil, zero value otherwise.

### GetUidOk

`func (o *SnapshotResponse) GetUidOk() (*string, bool)`

GetUidOk returns a tuple with the Uid field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUid

`func (o *SnapshotResponse) SetUid(v string)`

SetUid sets Uid field to given value.

### HasUid

`func (o *SnapshotResponse) HasUid() bool`

HasUid returns a boolean if a field has been set.


### GetDisplayName

`func (o *SnapshotResponse) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *SnapshotResponse) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *SnapshotResponse) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *SnapshotResponse) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.


### GetExtraParams

`func (o *SnapshotResponse) GetExtraParams() string`

GetExtraParams returns the ExtraParams field if non-nil, zero value otherwise.

### GetExtraParamsOk

`func (o *SnapshotResponse) GetExtraParamsOk() (*string, bool)`

GetExtraParamsOk returns a tuple with the ExtraParams field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExtraParams

`func (o *SnapshotResponse) SetExtraParams(v string)`

SetExtraParams sets ExtraParams field to given value.

### HasExtraParams

`func (o *SnapshotResponse) HasExtraParams() bool`

HasExtraParams returns a boolean if a field has been set.


### GetTest

`func (o *SnapshotResponse) GetTest() SnapshotTest`

GetTest returns the Test field if non-nil, zero value otherwise.

### GetTestOk

`func (o *SnapshotResponse) GetTestOk() (*SnapshotTest, bool)`

GetTestOk returns a tuple with the Test field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTest

`func (o *SnapshotResponse) SetTest(v SnapshotTest)`

SetTest sets Test field to given value.

### HasTest

`func (o *SnapshotResponse) HasTest() bool`

HasTest returns a boolean if a field has been set.


### GetLinks

`func (o *SnapshotResponse) GetLinks() SnapshotLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *SnapshotResponse) GetLinksOk() (*SnapshotLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *SnapshotResponse) SetLinks(v SnapshotLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *SnapshotResponse) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


