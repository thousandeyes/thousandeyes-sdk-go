# AwsFlowLogsIntegrationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | **string** | The name of the AWS flow logs monitoring integration. | 
**RoleArn** | **string** | The ARN of the AWS role to be monitored. | 
**SnsTopicsArns** | **[]string** | The array of SNS topics ARNs. | 

## Methods

### NewAwsFlowLogsIntegrationRequest

`func NewAwsFlowLogsIntegrationRequest(name string, roleArn string, snsTopicsArns []string) *AwsFlowLogsIntegrationRequest`

NewAwsFlowLogsIntegrationRequest instantiates a new AwsFlowLogsIntegrationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAwsFlowLogsIntegrationRequestWithDefaults

`func NewAwsFlowLogsIntegrationRequestWithDefaults() *AwsFlowLogsIntegrationRequest`

NewAwsFlowLogsIntegrationRequestWithDefaults instantiates a new AwsFlowLogsIntegrationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *AwsFlowLogsIntegrationRequest) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *AwsFlowLogsIntegrationRequest) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *AwsFlowLogsIntegrationRequest) SetName(v string)`

SetName sets Name field to given value.


### GetRoleArn

`func (o *AwsFlowLogsIntegrationRequest) GetRoleArn() string`

GetRoleArn returns the RoleArn field if non-nil, zero value otherwise.

### GetRoleArnOk

`func (o *AwsFlowLogsIntegrationRequest) GetRoleArnOk() (*string, bool)`

GetRoleArnOk returns a tuple with the RoleArn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoleArn

`func (o *AwsFlowLogsIntegrationRequest) SetRoleArn(v string)`

SetRoleArn sets RoleArn field to given value.


### GetSnsTopicsArns

`func (o *AwsFlowLogsIntegrationRequest) GetSnsTopicsArns() []string`

GetSnsTopicsArns returns the SnsTopicsArns field if non-nil, zero value otherwise.

### GetSnsTopicsArnsOk

`func (o *AwsFlowLogsIntegrationRequest) GetSnsTopicsArnsOk() ([]string, bool)`

GetSnsTopicsArnsOk returns a tuple with the SnsTopicsArns field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSnsTopicsArns

`func (o *AwsFlowLogsIntegrationRequest) SetSnsTopicsArns(v []string)`

SetSnsTopicsArns sets SnsTopicsArns field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


