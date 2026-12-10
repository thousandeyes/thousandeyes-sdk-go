# DnsTiming

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**StartTimeUs** | Pointer to **string** | Unix epoch timestamp in microseconds when the DNS query started. | [optional] [readonly] 
**TotalTimeUs** | Pointer to **int32** | Total DNS lookup time in microseconds. | [optional] [readonly] 

## Methods

### NewDnsTiming

`func NewDnsTiming() *DnsTiming`

NewDnsTiming instantiates a new DnsTiming object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDnsTimingWithDefaults

`func NewDnsTimingWithDefaults() *DnsTiming`

NewDnsTimingWithDefaults instantiates a new DnsTiming object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetStartTimeUs

`func (o *DnsTiming) GetStartTimeUs() string`

GetStartTimeUs returns the StartTimeUs field if non-nil, zero value otherwise.

### GetStartTimeUsOk

`func (o *DnsTiming) GetStartTimeUsOk() (*string, bool)`

GetStartTimeUsOk returns a tuple with the StartTimeUs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTimeUs

`func (o *DnsTiming) SetStartTimeUs(v string)`

SetStartTimeUs sets StartTimeUs field to given value.

### HasStartTimeUs

`func (o *DnsTiming) HasStartTimeUs() bool`

HasStartTimeUs returns a boolean if a field has been set.


### GetTotalTimeUs

`func (o *DnsTiming) GetTotalTimeUs() int32`

GetTotalTimeUs returns the TotalTimeUs field if non-nil, zero value otherwise.

### GetTotalTimeUsOk

`func (o *DnsTiming) GetTotalTimeUsOk() (*int32, bool)`

GetTotalTimeUsOk returns a tuple with the TotalTimeUs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalTimeUs

`func (o *DnsTiming) SetTotalTimeUs(v int32)`

SetTotalTimeUs sets TotalTimeUs field to given value.

### HasTotalTimeUs

`func (o *DnsTiming) HasTotalTimeUs() bool`

HasTotalTimeUs returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


