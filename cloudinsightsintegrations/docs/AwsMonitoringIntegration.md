# AwsMonitoringIntegration

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | **string** | The unique ID for the AWS inventory or flow logs monitoring integration. | 
**Name** | **string** | The name of the AWS inventory or flow logs monitoring integration. | 
**RoleArn** | **string** | The ARN of the AWS role to be monitored. | 
**ExternalId** | **string** | The external ID associated with the account group. | 
**MonitoringType** | **string** | The type of monitoring integration. | 
**SnsTopicsArns** | Pointer to **[]string** | The array of SNS topic ARNs. Relevant only for flow logs monitoring integrations. | [optional] 
**Links** | Pointer to [**SelfLinks**](SelfLinks.md) |  | [optional] 

## Methods

### NewAwsMonitoringIntegration

`func NewAwsMonitoringIntegration(id string, name string, roleArn string, externalId string, monitoringType string) *AwsMonitoringIntegration`

NewAwsMonitoringIntegration instantiates a new AwsMonitoringIntegration object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsMonitoringIntegrationWithDefaults

`func NewAwsMonitoringIntegrationWithDefaults() *AwsMonitoringIntegration`

NewAwsMonitoringIntegrationWithDefaults instantiates a new AwsMonitoringIntegration object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *AwsMonitoringIntegration) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *AwsMonitoringIntegration) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *AwsMonitoringIntegration) SetId(v string)`

SetId sets Id field to given value.


### GetName

`func (o *AwsMonitoringIntegration) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AwsMonitoringIntegration) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AwsMonitoringIntegration) SetName(v string)`

SetName sets Name field to given value.


### GetRoleArn

`func (o *AwsMonitoringIntegration) GetRoleArn() string`

GetRoleArn returns the RoleArn field if non-nil, zero value otherwise.

### GetRoleArnOk

`func (o *AwsMonitoringIntegration) GetRoleArnOk() (*string, bool)`

GetRoleArnOk returns a tuple with the RoleArn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleArn

`func (o *AwsMonitoringIntegration) SetRoleArn(v string)`

SetRoleArn sets RoleArn field to given value.


### GetExternalId

`func (o *AwsMonitoringIntegration) GetExternalId() string`

GetExternalId returns the ExternalId field if non-nil, zero value otherwise.

### GetExternalIdOk

`func (o *AwsMonitoringIntegration) GetExternalIdOk() (*string, bool)`

GetExternalIdOk returns a tuple with the ExternalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExternalId

`func (o *AwsMonitoringIntegration) SetExternalId(v string)`

SetExternalId sets ExternalId field to given value.


### GetMonitoringType

`func (o *AwsMonitoringIntegration) GetMonitoringType() string`

GetMonitoringType returns the MonitoringType field if non-nil, zero value otherwise.

### GetMonitoringTypeOk

`func (o *AwsMonitoringIntegration) GetMonitoringTypeOk() (*string, bool)`

GetMonitoringTypeOk returns a tuple with the MonitoringType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMonitoringType

`func (o *AwsMonitoringIntegration) SetMonitoringType(v string)`

SetMonitoringType sets MonitoringType field to given value.


### GetSnsTopicsArns

`func (o *AwsMonitoringIntegration) GetSnsTopicsArns() []string`

GetSnsTopicsArns returns the SnsTopicsArns field if non-nil, zero value otherwise.

### GetSnsTopicsArnsOk

`func (o *AwsMonitoringIntegration) GetSnsTopicsArnsOk() ([]string, bool)`

GetSnsTopicsArnsOk returns a tuple with the SnsTopicsArns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnsTopicsArns

`func (o *AwsMonitoringIntegration) SetSnsTopicsArns(v []string)`

SetSnsTopicsArns sets SnsTopicsArns field to given value.

### HasSnsTopicsArns

`func (o *AwsMonitoringIntegration) HasSnsTopicsArns() bool`

HasSnsTopicsArns returns a boolean if a field has been set.


### GetLinks

`func (o *AwsMonitoringIntegration) GetLinks() SelfLinks`

GetLinks returns the Links field if non-nil, zero value otherwise.

### GetLinksOk

`func (o *AwsMonitoringIntegration) GetLinksOk() (*SelfLinks, bool)`

GetLinksOk returns a tuple with the Links field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLinks

`func (o *AwsMonitoringIntegration) SetLinks(v SelfLinks)`

SetLinks sets Links field to given value.

### HasLinks

`func (o *AwsMonitoringIntegration) HasLinks() bool`

HasLinks returns a boolean if a field has been set.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


