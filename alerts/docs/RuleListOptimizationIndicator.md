# RuleListOptimizationIndicator

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**HasOptimization** | Pointer to **bool** | Indicates whether the authorized optimization lookup found an active optimization for this rule. &#x60;true&#x60; means the lookup completed and an active optimization exists. &#x60;false&#x60; means the lookup completed and no active optimization exists. If this field is omitted, optimization enrichment could not be completed and the absence must not be interpreted as &#x60;false&#x60;. This field is not nullable; its three states are &#x60;true&#x60;, &#x60;false&#x60;, or absent. | [optional] [readonly] 

## Methods

### NewRuleListOptimizationIndicator

`func NewRuleListOptimizationIndicator() *RuleListOptimizationIndicator`

NewRuleListOptimizationIndicator instantiates a new RuleListOptimizationIndicator object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRuleListOptimizationIndicatorWithDefaults

`func NewRuleListOptimizationIndicatorWithDefaults() *RuleListOptimizationIndicator`

NewRuleListOptimizationIndicatorWithDefaults instantiates a new RuleListOptimizationIndicator object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHasOptimization

`func (o *RuleListOptimizationIndicator) GetHasOptimization() bool`

GetHasOptimization returns the HasOptimization field if non-nil, zero value otherwise.

### GetHasOptimizationOk

`func (o *RuleListOptimizationIndicator) GetHasOptimizationOk() (*bool, bool)`

GetHasOptimizationOk returns a tuple with the HasOptimization field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHasOptimization

`func (o *RuleListOptimizationIndicator) SetHasOptimization(v bool)`

SetHasOptimization sets HasOptimization field to given value.

### HasHasOptimization

`func (o *RuleListOptimizationIndicator) HasHasOptimization() bool`

HasHasOptimization returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


