# AlertRuleOptimization

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | Unique optimization ID. | [readonly] 
**Title** | **string** | Short, human-readable title for the optimization. | [readonly] 
**Rationale** | **string** | Explanation of why the alert rule is a candidate for optimization. | [readonly] 
**Type** | [**OptimizationType**](OptimizationType.md) |  | 
**Status** | [**OptimizationStatus**](OptimizationStatus.md) |  | 
**Confidence** | [**OptimizationConfidence**](OptimizationConfidence.md) |  | 
**CreatedDate** | **time.Time** | UTC date and time when the optimization was created, in RFC 3339 format. | [readonly] 
**UpdatedDate** | **time.Time** | UTC date and time when the optimization was last updated, in RFC 3339 format. | [readonly] 
**Links** | [**AlertRuleOptimizationLinks**](AlertRuleOptimizationLinks.md) |  | 

## Methods

### NewAlertRuleOptimization

`func NewAlertRuleOptimization(id string, title string, rationale string, type_ OptimizationType, status OptimizationStatus, confidence OptimizationConfidence, createdDate time.Time, updatedDate time.Time, links AlertRuleOptimizationLinks) *AlertRuleOptimization`

NewAlertRuleOptimization instantiates a new AlertRuleOptimization object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAlertRuleOptimizationWithDefaults

`func NewAlertRuleOptimizationWithDefaults() *AlertRuleOptimization`

NewAlertRuleOptimizationWithDefaults instantiates a new AlertRuleOptimization object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AlertRuleOptimization) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AlertRuleOptimization) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AlertRuleOptimization) SetId(v string)`

SetId sets Id field to given value.


### GetTitle

`func (o *AlertRuleOptimization) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *AlertRuleOptimization) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *AlertRuleOptimization) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetRationale

`func (o *AlertRuleOptimization) GetRationale() string`

GetRationale returns the Rationale field if non-nil, zero value otherwise.

### GetRationaleOk

`func (o *AlertRuleOptimization) GetRationaleOk() (*string, bool)`

GetRationaleOk returns a tuple with the Rationale field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRationale

`func (o *AlertRuleOptimization) SetRationale(v string)`

SetRationale sets Rationale field to given value.


### GetType

`func (o *AlertRuleOptimization) GetType() OptimizationType`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *AlertRuleOptimization) GetTypeOk() (*OptimizationType, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *AlertRuleOptimization) SetType(v OptimizationType)`

SetType sets Type field to given value.


### GetStatus

`func (o *AlertRuleOptimization) GetStatus() OptimizationStatus`

GetStatus returns the Status field if non-nil, zero value otherwise.

### GetStatusOk

`func (o *AlertRuleOptimization) GetStatusOk() (*OptimizationStatus, bool)`

GetStatusOk returns a tuple with the Status field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatus

`func (o *AlertRuleOptimization) SetStatus(v OptimizationStatus)`

SetStatus sets Status field to given value.


### GetConfidence

`func (o *AlertRuleOptimization) GetConfidence() OptimizationConfidence`

GetConfidence returns the Confidence field if non-nil, zero value otherwise.

### GetConfidenceOk

`func (o *AlertRuleOptimization) GetConfidenceOk() (*OptimizationConfidence, bool)`

GetConfidenceOk returns a tuple with the Confidence field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfidence

`func (o *AlertRuleOptimization) SetConfidence(v OptimizationConfidence)`

SetConfidence sets Confidence field to given value.


### GetCreatedDate

`func (o *AlertRuleOptimization) GetCreatedDate() time.Time`

GetCreatedDate returns the CreatedDate field if non-nil, zero value otherwise.

### GetCreatedDateOk

`func (o *AlertRuleOptimization) GetCreatedDateOk() (*time.Time, bool)`

GetCreatedDateOk returns a tuple with the CreatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedDate

`func (o *AlertRuleOptimization) SetCreatedDate(v time.Time)`

SetCreatedDate sets CreatedDate field to given value.


### GetUpdatedDate

`func (o *AlertRuleOptimization) GetUpdatedDate() time.Time`

GetUpdatedDate returns the UpdatedDate field if non-nil, zero value otherwise.

### GetUpdatedDateOk

`func (o *AlertRuleOptimization) GetUpdatedDateOk() (*time.Time, bool)`

GetUpdatedDateOk returns a tuple with the UpdatedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUpdatedDate

`func (o *AlertRuleOptimization) SetUpdatedDate(v time.Time)`

SetUpdatedDate sets UpdatedDate field to given value.


### GetLinks

`func (o *AlertRuleOptimization) GetLinks() AlertRuleOptimizationLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AlertRuleOptimization) GetLinksOk() (*AlertRuleOptimizationLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AlertRuleOptimization) SetLinks(v AlertRuleOptimizationLinks)`

SetLinks sets Links field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


