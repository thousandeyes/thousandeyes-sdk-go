# SubscriptionsPolicyRule

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Field** | [**SubscriptionsPolicyRuleField**](SubscriptionsPolicyRuleField.md) |  | 
**Pattern** | **string** | String or regular expression used to match subscription identifiers or names. | 
**Action** | [**SubscriptionsPolicyRuleAction**](SubscriptionsPolicyRuleAction.md) |  | 

## Methods

### NewSubscriptionsPolicyRule

`func NewSubscriptionsPolicyRule(field SubscriptionsPolicyRuleField, pattern string, action SubscriptionsPolicyRuleAction) *SubscriptionsPolicyRule`

NewSubscriptionsPolicyRule instantiates a new SubscriptionsPolicyRule object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSubscriptionsPolicyRuleWithDefaults

`func NewSubscriptionsPolicyRuleWithDefaults() *SubscriptionsPolicyRule`

NewSubscriptionsPolicyRuleWithDefaults instantiates a new SubscriptionsPolicyRule object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetField

`func (o *SubscriptionsPolicyRule) GetField() SubscriptionsPolicyRuleField`

GetField returns the Field field if non-nil, zero value otherwise.

### GetFieldOk

`func (o *SubscriptionsPolicyRule) GetFieldOk() (*SubscriptionsPolicyRuleField, bool)`

GetFieldOk returns a tuple with the Field field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetField

`func (o *SubscriptionsPolicyRule) SetField(v SubscriptionsPolicyRuleField)`

SetField sets Field field to given value.


### GetPattern

`func (o *SubscriptionsPolicyRule) GetPattern() string`

GetPattern returns the Pattern field if non-nil, zero value otherwise.

### GetPatternOk

`func (o *SubscriptionsPolicyRule) GetPatternOk() (*string, bool)`

GetPatternOk returns a tuple with the Pattern field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPattern

`func (o *SubscriptionsPolicyRule) SetPattern(v string)`

SetPattern sets Pattern field to given value.


### GetAction

`func (o *SubscriptionsPolicyRule) GetAction() SubscriptionsPolicyRuleAction`

GetAction returns the Action field if non-nil, zero value otherwise.

### GetActionOk

`func (o *SubscriptionsPolicyRule) GetActionOk() (*SubscriptionsPolicyRuleAction, bool)`

GetActionOk returns a tuple with the Action field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAction

`func (o *SubscriptionsPolicyRule) SetAction(v SubscriptionsPolicyRuleAction)`

SetAction sets Action field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


