# DashboardScheduleDateEndCondition

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**EndConditionType** | **string** | Identifies a schedule that ends on a specified date. | 
**Value** | **int64** | Unix timestamp in seconds when the recurrence ends. | 

## Methods

### NewDashboardScheduleDateEndCondition

`func NewDashboardScheduleDateEndCondition(endConditionType string, value int64) *DashboardScheduleDateEndCondition`

NewDashboardScheduleDateEndCondition instantiates a new DashboardScheduleDateEndCondition object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDashboardScheduleDateEndConditionWithDefaults

`func NewDashboardScheduleDateEndConditionWithDefaults() *DashboardScheduleDateEndCondition`

NewDashboardScheduleDateEndConditionWithDefaults instantiates a new DashboardScheduleDateEndCondition object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEndConditionType

`func (o *DashboardScheduleDateEndCondition) GetEndConditionType() string`

GetEndConditionType returns the EndConditionType field if non-nil, zero value otherwise.

### GetEndConditionTypeOk

`func (o *DashboardScheduleDateEndCondition) GetEndConditionTypeOk() (*string, bool)`

GetEndConditionTypeOk returns a tuple with the EndConditionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEndConditionType

`func (o *DashboardScheduleDateEndCondition) SetEndConditionType(v string)`

SetEndConditionType sets EndConditionType field to given value.


### GetValue

`func (o *DashboardScheduleDateEndCondition) GetValue() int64`

GetValue returns the Value field if non-nil, zero value otherwise.

### GetValueOk

`func (o *DashboardScheduleDateEndCondition) GetValueOk() (*int64, bool)`

GetValueOk returns a tuple with the Value field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetValue

`func (o *DashboardScheduleDateEndCondition) SetValue(v int64)`

SetValue sets Value field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


