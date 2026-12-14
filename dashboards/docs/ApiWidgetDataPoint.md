# ApiWidgetDataPoint

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Timestamp** | Pointer to **int64** | Timestamp of the aggregated data point. | [optional] 
**NumberOfDataPoints** | Pointer to **int64** | Number of test data points aggregated into the widget data point. | [optional] 
**Value** | Pointer to **float64** | Aggregated value. | [optional] 
**Groups** | Pointer to [**[]ApiDataPointGroup**](ApiDataPointGroup.md) |  | [optional] 

## Methods

### NewApiWidgetDataPoint

`func NewApiWidgetDataPoint() *ApiWidgetDataPoint`

NewApiWidgetDataPoint instantiates a new ApiWidgetDataPoint object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiWidgetDataPointWithDefaults

`func NewApiWidgetDataPointWithDefaults() *ApiWidgetDataPoint`

NewApiWidgetDataPointWithDefaults instantiates a new ApiWidgetDataPoint object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTimestamp

`func (o *ApiWidgetDataPoint) GetTimestamp() int64`

GetTimestamp returns the Timestamp field if non-nil, zero value otherwise.

### GetTimestampOk

`func (o *ApiWidgetDataPoint) GetTimestampOk() (*int64, bool)`

GetTimestampOk returns a tuple with the Timestamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTimestamp

`func (o *ApiWidgetDataPoint) SetTimestamp(v int64)`

SetTimestamp sets Timestamp field to given value.

### HasTimestamp

`func (o *ApiWidgetDataPoint) HasTimestamp() bool`

HasTimestamp returns a boolean if a field has been set.


### GetNumberOfDataPoints

`func (o *ApiWidgetDataPoint) GetNumberOfDataPoints() int64`

GetNumberOfDataPoints returns the NumberOfDataPoints field if non-nil, zero value otherwise.

### GetNumberOfDataPointsOk

`func (o *ApiWidgetDataPoint) GetNumberOfDataPointsOk() (*int64, bool)`

GetNumberOfDataPointsOk returns a tuple with the NumberOfDataPoints field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNumberOfDataPoints

`func (o *ApiWidgetDataPoint) SetNumberOfDataPoints(v int64)`

SetNumberOfDataPoints sets NumberOfDataPoints field to given value.

### HasNumberOfDataPoints

`func (o *ApiWidgetDataPoint) HasNumberOfDataPoints() bool`

HasNumberOfDataPoints returns a boolean if a field has been set.


### GetValue

`func (o *ApiWidgetDataPoint) GetValue() float64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *ApiWidgetDataPoint) GetValueOk() (*float64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *ApiWidgetDataPoint) SetValue(v float64)`

SetValue sets Value field to given value.

### HasValue

`func (o *ApiWidgetDataPoint) HasValue() bool`

HasValue returns a boolean if a field has been set.


### GetGroups

`func (o *ApiWidgetDataPoint) GetGroups() []ApiDataPointGroup`

GetGroups returns the Groups field if non-nil, zero value otherwise.

### GetGroupsOk

`func (o *ApiWidgetDataPoint) GetGroupsOk() ([]ApiDataPointGroup, bool)`

GetGroupsOk returns a tuple with the Groups field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGroups

`func (o *ApiWidgetDataPoint) SetGroups(v []ApiDataPointGroup)`

SetGroups sets Groups field to given value.

### HasGroups

`func (o *ApiWidgetDataPoint) HasGroups() bool`

HasGroups returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


