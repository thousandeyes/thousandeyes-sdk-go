# DashboardScheduleAfterEndCondition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndConditionType** | **string** | Identifies a schedule that ends after a number of occurrences. | 
**Value** | **int64** | Number of schedule occurrences after which the recurrence ends. | 

## Methods

### NewDashboardScheduleAfterEndCondition

`func NewDashboardScheduleAfterEndCondition(endConditionType string, value int64) *DashboardScheduleAfterEndCondition`

NewDashboardScheduleAfterEndCondition instantiates a new DashboardScheduleAfterEndCondition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleAfterEndConditionWithDefaults

`func NewDashboardScheduleAfterEndConditionWithDefaults() *DashboardScheduleAfterEndCondition`

NewDashboardScheduleAfterEndConditionWithDefaults instantiates a new DashboardScheduleAfterEndCondition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndConditionType

`func (o *DashboardScheduleAfterEndCondition) GetEndConditionType() string`

GetEndConditionType returns the EndConditionType field if non-nil, zero value otherwise.

### GetEndConditionTypeOk

`func (o *DashboardScheduleAfterEndCondition) GetEndConditionTypeOk() (*string, bool)`

GetEndConditionTypeOk returns a tuple with the EndConditionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndConditionType

`func (o *DashboardScheduleAfterEndCondition) SetEndConditionType(v string)`

SetEndConditionType sets EndConditionType field to given value.


### GetValue

`func (o *DashboardScheduleAfterEndCondition) GetValue() int64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *DashboardScheduleAfterEndCondition) GetValueOk() (*int64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *DashboardScheduleAfterEndCondition) SetValue(v int64)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


