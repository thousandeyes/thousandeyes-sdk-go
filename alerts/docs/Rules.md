# Rules

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AlertRules** | Pointer to [**[]RuleListItem**](RuleListItem.md) |  | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewRules

`func NewRules() *Rules`

NewRules instantiates a new Rules object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewRulesWithDefaults

`func NewRulesWithDefaults() *Rules`

NewRulesWithDefaults instantiates a new Rules object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlertRules

`func (o *Rules) GetAlertRules() []RuleListItem`

GetAlertRules returns the AlertRules field if non-nil, zero value otherwise.

### GetAlertRulesOk

`func (o *Rules) GetAlertRulesOk() ([]RuleListItem, bool)`

GetAlertRulesOk returns a tuple with the AlertRules field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertRules

`func (o *Rules) SetAlertRules(v []RuleListItem)`

SetAlertRules sets AlertRules field to given value.

### HasAlertRules

`func (o *Rules) HasAlertRules() bool`

HasAlertRules returns a boolean if a field has been set.


### GetLinks

`func (o *Rules) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *Rules) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *Rules) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *Rules) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


