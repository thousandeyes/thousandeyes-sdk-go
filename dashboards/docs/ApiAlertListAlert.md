# ApiAlertListAlert

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AlertId** | Pointer to **string** | Identifier of the alert. | [optional] 
**TestId** | Pointer to **string** | Identifier of the test. | [optional] 
**RuleId** | Pointer to **string** | Identifier of the rule. | [optional] 
**AlertSource** | Pointer to **string** | Name of the agent, monitor or device producing the alert. | [optional] 
**AlertRule** | Pointer to **string** | Name of the alert rule that this alert belongs to. | [optional] 
**AlertType** | Pointer to [**AlertListAlertType**](AlertListAlertType.md) |  | [optional] 
**StartTime** | Pointer to **time.Time** | UTC date when the alert was first active. | [optional] 
**DurationInSeconds** | Pointer to **int64** | Number of seconds the alert was active. If it’s still active, this number will increase every second. | [optional] 
**Active** | Pointer to **bool** | Set to &#x60;true&#x60; if alert is active, &#x60;false&#x60; otherwise. | [optional] 

## Methods

### NewApiAlertListAlert

`func NewApiAlertListAlert() *ApiAlertListAlert`

NewApiAlertListAlert instantiates a new ApiAlertListAlert object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewApiAlertListAlertWithDefaults

`func NewApiAlertListAlertWithDefaults() *ApiAlertListAlert`

NewApiAlertListAlertWithDefaults instantiates a new ApiAlertListAlert object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAlertId

`func (o *ApiAlertListAlert) GetAlertId() string`

GetAlertId returns the AlertId field if non-nil, zero value otherwise.

### GetAlertIdOk

`func (o *ApiAlertListAlert) GetAlertIdOk() (*string, bool)`

GetAlertIdOk returns a tuple with the AlertId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertId

`func (o *ApiAlertListAlert) SetAlertId(v string)`

SetAlertId sets AlertId field to given value.

### HasAlertId

`func (o *ApiAlertListAlert) HasAlertId() bool`

HasAlertId returns a boolean if a field has been set.


### GetTestId

`func (o *ApiAlertListAlert) GetTestId() string`

GetTestId returns the TestId field if non-nil, zero value otherwise.

### GetTestIdOk

`func (o *ApiAlertListAlert) GetTestIdOk() (*string, bool)`

GetTestIdOk returns a tuple with the TestId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTestId

`func (o *ApiAlertListAlert) SetTestId(v string)`

SetTestId sets TestId field to given value.

### HasTestId

`func (o *ApiAlertListAlert) HasTestId() bool`

HasTestId returns a boolean if a field has been set.


### GetRuleId

`func (o *ApiAlertListAlert) GetRuleId() string`

GetRuleId returns the RuleId field if non-nil, zero value otherwise.

### GetRuleIdOk

`func (o *ApiAlertListAlert) GetRuleIdOk() (*string, bool)`

GetRuleIdOk returns a tuple with the RuleId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRuleId

`func (o *ApiAlertListAlert) SetRuleId(v string)`

SetRuleId sets RuleId field to given value.

### HasRuleId

`func (o *ApiAlertListAlert) HasRuleId() bool`

HasRuleId returns a boolean if a field has been set.


### GetAlertSource

`func (o *ApiAlertListAlert) GetAlertSource() string`

GetAlertSource returns the AlertSource field if non-nil, zero value otherwise.

### GetAlertSourceOk

`func (o *ApiAlertListAlert) GetAlertSourceOk() (*string, bool)`

GetAlertSourceOk returns a tuple with the AlertSource field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertSource

`func (o *ApiAlertListAlert) SetAlertSource(v string)`

SetAlertSource sets AlertSource field to given value.

### HasAlertSource

`func (o *ApiAlertListAlert) HasAlertSource() bool`

HasAlertSource returns a boolean if a field has been set.


### GetAlertRule

`func (o *ApiAlertListAlert) GetAlertRule() string`

GetAlertRule returns the AlertRule field if non-nil, zero value otherwise.

### GetAlertRuleOk

`func (o *ApiAlertListAlert) GetAlertRuleOk() (*string, bool)`

GetAlertRuleOk returns a tuple with the AlertRule field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertRule

`func (o *ApiAlertListAlert) SetAlertRule(v string)`

SetAlertRule sets AlertRule field to given value.

### HasAlertRule

`func (o *ApiAlertListAlert) HasAlertRule() bool`

HasAlertRule returns a boolean if a field has been set.


### GetAlertType

`func (o *ApiAlertListAlert) GetAlertType() AlertListAlertType`

GetAlertType returns the AlertType field if non-nil, zero value otherwise.

### GetAlertTypeOk

`func (o *ApiAlertListAlert) GetAlertTypeOk() (*AlertListAlertType, bool)`

GetAlertTypeOk returns a tuple with the AlertType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAlertType

`func (o *ApiAlertListAlert) SetAlertType(v AlertListAlertType)`

SetAlertType sets AlertType field to given value.

### HasAlertType

`func (o *ApiAlertListAlert) HasAlertType() bool`

HasAlertType returns a boolean if a field has been set.


### GetStartTime

`func (o *ApiAlertListAlert) GetStartTime() time.Time`

GetStartTime returns the StartTime field if non-nil, zero value otherwise.

### GetStartTimeOk

`func (o *ApiAlertListAlert) GetStartTimeOk() (*time.Time, bool)`

GetStartTimeOk returns a tuple with the StartTime field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStartTime

`func (o *ApiAlertListAlert) SetStartTime(v time.Time)`

SetStartTime sets StartTime field to given value.

### HasStartTime

`func (o *ApiAlertListAlert) HasStartTime() bool`

HasStartTime returns a boolean if a field has been set.


### GetDurationInSeconds

`func (o *ApiAlertListAlert) GetDurationInSeconds() int64`

GetDurationInSeconds returns the DurationInSeconds field if non-nil, zero value otherwise.

### GetDurationInSecondsOk

`func (o *ApiAlertListAlert) GetDurationInSecondsOk() (*int64, bool)`

GetDurationInSecondsOk returns a tuple with the DurationInSeconds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDurationInSeconds

`func (o *ApiAlertListAlert) SetDurationInSeconds(v int64)`

SetDurationInSeconds sets DurationInSeconds field to given value.

### HasDurationInSeconds

`func (o *ApiAlertListAlert) HasDurationInSeconds() bool`

HasDurationInSeconds returns a boolean if a field has been set.


### GetActive

`func (o *ApiAlertListAlert) GetActive() bool`

GetActive returns the Active field if non-nil, zero value otherwise.

### GetActiveOk

`func (o *ApiAlertListAlert) GetActiveOk() (*bool, bool)`

GetActiveOk returns a tuple with the Active field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActive

`func (o *ApiAlertListAlert) SetActive(v bool)`

SetActive sets Active field to given value.

### HasActive

`func (o *ApiAlertListAlert) HasActive() bool`

HasActive returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


