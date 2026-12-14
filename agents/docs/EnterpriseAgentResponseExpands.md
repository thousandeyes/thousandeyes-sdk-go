# EnterpriseAgentResponseExpands

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TestIds** | Pointer to **[]int64** | List of test IDs assigned to the agent. | [optional] [readonly] 
**Tests** | Pointer to [**[]SimpleTest**](SimpleTest.md) | List of tests. See &#x60;/tests&#x60; for more information. | [optional] 
**NotificationRules** | Pointer to [**[]NotificationRules**](NotificationRules.md) | List of notification rule objects configured on agent | [optional] 
**Labels** | Pointer to [**[]AgentLabel**](AgentLabel.md) | List of labels. See &#x60;/labels&#x60; for more information. | [optional] [readonly] 
**Tags** | Pointer to [**[]AgentTag**](AgentTag.md) | List of tags. See &#x60;/tags&#x60; for more information. | [optional] [readonly] 

## Methods

### NewEnterpriseAgentResponseExpands

`func NewEnterpriseAgentResponseExpands() *EnterpriseAgentResponseExpands`

NewEnterpriseAgentResponseExpands instantiates a new EnterpriseAgentResponseExpands object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewEnterpriseAgentResponseExpandsWithDefaults

`func NewEnterpriseAgentResponseExpandsWithDefaults() *EnterpriseAgentResponseExpands`

NewEnterpriseAgentResponseExpandsWithDefaults instantiates a new EnterpriseAgentResponseExpands object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTestIds

`func (o *EnterpriseAgentResponseExpands) GetTestIds() []int64`

GetTestIds returns the TestIds field if non-nil, zero value otherwise.

### GetTestIdsOk

`func (o *EnterpriseAgentResponseExpands) GetTestIdsOk() ([]int64, bool)`

GetTestIdsOk returns a tuple with the TestIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestIds

`func (o *EnterpriseAgentResponseExpands) SetTestIds(v []int64)`

SetTestIds sets TestIds field to given value.

### HasTestIds

`func (o *EnterpriseAgentResponseExpands) HasTestIds() bool`

HasTestIds returns a boolean if a field has been set.


### GetTests

`func (o *EnterpriseAgentResponseExpands) GetTests() []SimpleTest`

GetTests returns the Tests field if non-nil, zero value otherwise.

### GetTestsOk

`func (o *EnterpriseAgentResponseExpands) GetTestsOk() ([]SimpleTest, bool)`

GetTestsOk returns a tuple with the Tests field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTests

`func (o *EnterpriseAgentResponseExpands) SetTests(v []SimpleTest)`

SetTests sets Tests field to given value.

### HasTests

`func (o *EnterpriseAgentResponseExpands) HasTests() bool`

HasTests returns a boolean if a field has been set.


### GetNotificationRules

`func (o *EnterpriseAgentResponseExpands) GetNotificationRules() []NotificationRules`

GetNotificationRules returns the NotificationRules field if non-nil, zero value otherwise.

### GetNotificationRulesOk

`func (o *EnterpriseAgentResponseExpands) GetNotificationRulesOk() ([]NotificationRules, bool)`

GetNotificationRulesOk returns a tuple with the NotificationRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationRules

`func (o *EnterpriseAgentResponseExpands) SetNotificationRules(v []NotificationRules)`

SetNotificationRules sets NotificationRules field to given value.

### HasNotificationRules

`func (o *EnterpriseAgentResponseExpands) HasNotificationRules() bool`

HasNotificationRules returns a boolean if a field has been set.


### GetLabels

`func (o *EnterpriseAgentResponseExpands) GetLabels() []AgentLabel`

GetLabels returns the Labels field if non-nil, zero value otherwise.

### GetLabelsOk

`func (o *EnterpriseAgentResponseExpands) GetLabelsOk() ([]AgentLabel, bool)`

GetLabelsOk returns a tuple with the Labels field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLabels

`func (o *EnterpriseAgentResponseExpands) SetLabels(v []AgentLabel)`

SetLabels sets Labels field to given value.

### HasLabels

`func (o *EnterpriseAgentResponseExpands) HasLabels() bool`

HasLabels returns a boolean if a field has been set.


### GetTags

`func (o *EnterpriseAgentResponseExpands) GetTags() []AgentTag`

GetTags returns the Tags field if non-nil, zero value otherwise.

### GetTagsOk

`func (o *EnterpriseAgentResponseExpands) GetTagsOk() ([]AgentTag, bool)`

GetTagsOk returns a tuple with the Tags field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTags

`func (o *EnterpriseAgentResponseExpands) SetTags(v []AgentTag)`

SetTags sets Tags field to given value.

### HasTags

`func (o *EnterpriseAgentResponseExpands) HasTags() bool`

HasTags returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


