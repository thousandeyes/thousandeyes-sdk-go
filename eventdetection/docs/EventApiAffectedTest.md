# EventApiAffectedTest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestId** | Pointer to **string** | The ID of the affected test. | [optional] [readonly] 
**TestType** | Pointer to [**TestType**](TestType.md) |  | [optional] 
**Name** | Pointer to **string** | The test name as configured in the test settings. | [optional] [readonly] 
**AffectedTargetIds** | Pointer to **[]string** | An array of unique target IDs contributed data points which generated the signal for the event. | [optional] 
**AffectedAgentIds** | Pointer to **[]string** | An array of unique agent IDs that contributed data points which generated the signal for the event. | [optional] 
**Links** | Pointer to [**EventTestLinks**](EventTestLinks.md) |  | [optional] 

## Methods

### NewEventApiAffectedTest

`func NewEventApiAffectedTest() *EventApiAffectedTest`

NewEventApiAffectedTest instantiates a new EventApiAffectedTest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEventApiAffectedTestWithDefaults

`func NewEventApiAffectedTestWithDefaults() *EventApiAffectedTest`

NewEventApiAffectedTestWithDefaults instantiates a new EventApiAffectedTest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestId

`func (o *EventApiAffectedTest) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *EventApiAffectedTest) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *EventApiAffectedTest) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *EventApiAffectedTest) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetTestType

`func (o *EventApiAffectedTest) GetTestType() TestType`

GetTestType returns the TestType field if non-nil, zero value otherwise.

### GetTestTypeOk

`func (o *EventApiAffectedTest) GetTestTypeOk() (*TestType, bool)`

GetTestTypeOk returns a tuple with the TestType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestType

`func (o *EventApiAffectedTest) SetTestType(v TestType)`

SetTestType sets TestType field to given value.

### HasTestType

`func (o *EventApiAffectedTest) HasTestType() bool`

HasTestType returns a boolean if a field has been set.


### GetName

`func (o *EventApiAffectedTest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *EventApiAffectedTest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *EventApiAffectedTest) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *EventApiAffectedTest) HasName() bool`

HasName returns a boolean if a field has been set.


### GetAffectedTargetIds

`func (o *EventApiAffectedTest) GetAffectedTargetIds() []string`

GetAffectedTargetIds returns the AffectedTargetIds field if non-nil, zero value otherwise.

### GetAffectedTargetIdsOk

`func (o *EventApiAffectedTest) GetAffectedTargetIdsOk() ([]string, bool)`

GetAffectedTargetIdsOk returns a tuple with the AffectedTargetIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedTargetIds

`func (o *EventApiAffectedTest) SetAffectedTargetIds(v []string)`

SetAffectedTargetIds sets AffectedTargetIds field to given value.

### HasAffectedTargetIds

`func (o *EventApiAffectedTest) HasAffectedTargetIds() bool`

HasAffectedTargetIds returns a boolean if a field has been set.


### GetAffectedAgentIds

`func (o *EventApiAffectedTest) GetAffectedAgentIds() []string`

GetAffectedAgentIds returns the AffectedAgentIds field if non-nil, zero value otherwise.

### GetAffectedAgentIdsOk

`func (o *EventApiAffectedTest) GetAffectedAgentIdsOk() ([]string, bool)`

GetAffectedAgentIdsOk returns a tuple with the AffectedAgentIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAffectedAgentIds

`func (o *EventApiAffectedTest) SetAffectedAgentIds(v []string)`

SetAffectedAgentIds sets AffectedAgentIds field to given value.

### HasAffectedAgentIds

`func (o *EventApiAffectedTest) HasAffectedAgentIds() bool`

HasAffectedAgentIds returns a boolean if a field has been set.


### GetLinks

`func (o *EventApiAffectedTest) GetLinks() EventTestLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *EventApiAffectedTest) GetLinksOk() (*EventTestLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *EventApiAffectedTest) SetLinks(v EventTestLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *EventApiAffectedTest) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


